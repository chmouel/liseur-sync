// Package epub validates untrusted EPUB archives without extracting them.
package epub

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"path"
	"sort"
	"strings"

	"golang.org/x/net/html/charset"
)

// Code is a stable EPUB validation error code.
type Code string

const (
	CodeInvalidEPUB    Code = "invalid_epub"
	CodeUnsafeArchive  Code = "unsafe_archive"
	CodeArchiveLimits  Code = "archive_limits"
	CodeUnsupportedDRM Code = "unsupported_drm"
)

// ErrInvalidValidationInput indicates an invalid caller-supplied reader,
// size, context, or limit set rather than invalid publication content.
var ErrInvalidValidationInput = errors.New("epub: invalid validation input")

// ValidationError classifies content failures without exposing parser details
// to API clients.
type ValidationError struct {
	Code Code
	Err  error
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("epub validation %s: %v", e.Code, e.Err)
}

func (e *ValidationError) Unwrap() error { return e.Err }

// ErrorCode returns a stable code for a validation failure.
func ErrorCode(err error) (Code, bool) {
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		return "", false
	}
	return validationErr.Code, true
}

// Limits bounds all archive and XML work.
type Limits struct {
	MaxEntries           int
	MaxDirectoryBytes    int64
	MaxUncompressedBytes int64
	MaxEntryBytes        int64
	MaxCompressionRatio  uint64
	MaxMetadataBytes     int64
	MaxXMLDepth          int
}

// DefaultLimits returns conservative EPUB-first server limits.
func DefaultLimits() Limits {
	return Limits{
		MaxEntries:           10_000,
		MaxDirectoryBytes:    64 << 20,
		MaxUncompressedBytes: 2 << 30,
		MaxEntryBytes:        512 << 20,
		MaxCompressionRatio:  1_000,
		MaxMetadataBytes:     4 << 20,
		MaxXMLDepth:          128,
	}
}

// Validate checks that a limit set is safe for bounded arithmetic.
func (l Limits) Validate() error {
	if !l.valid() {
		return ErrInvalidValidationInput
	}
	return nil
}

// Result identifies the validated package document and bounded XML assets.
type Result struct {
	PackagePath    string
	NavigationPath string
	Encrypted      bool
	Metadata       Metadata
}

// Validate verifies an EPUB ZIP and its bounded control documents.
func Validate(
	ctx context.Context,
	reader io.ReaderAt,
	size int64,
	limits Limits,
) (Result, error) {
	if ctx == nil || reader == nil || size < 0 || limits.Validate() != nil {
		return Result{}, ErrInvalidValidationInput
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	layout, err := preflightZIP(
		ctx, reader, size, limits.MaxEntries, limits.MaxDirectoryBytes)
	if err != nil {
		return Result{}, err
	}
	archive, err := zip.NewReader(reader, size)
	if err != nil {
		if errors.Is(err, zip.ErrInsecurePath) {
			return Result{}, validationError(CodeUnsafeArchive, err)
		}
		return Result{}, validationError(CodeInvalidEPUB, err)
	}
	if len(archive.File) == 0 || len(archive.File) > limits.MaxEntries {
		return Result{}, validationError(
			CodeArchiveLimits, errors.New("ZIP entry count exceeds limit"))
	}
	if len(archive.File) != len(layout.entries) {
		return Result{}, validationError(
			CodeInvalidEPUB, errors.New("ZIP entry layout is inconsistent"))
	}
	entries := make(map[string]*zip.File, len(archive.File))
	var total int64
	for index, file := range archive.File {
		offset, err := file.DataOffset()
		if err != nil || offset != layout.entries[index].dataOffset ||
			file.CompressedSize64 != layout.entries[index].compressedSize {
			return Result{}, validationError(
				CodeInvalidEPUB, errors.New("ZIP local entry is inconsistent"))
		}
		name, err := safeArchivePath(file.Name)
		if err != nil {
			return Result{}, validationError(CodeUnsafeArchive, err)
		}
		if _, duplicate := entries[name]; duplicate {
			return Result{}, validationError(
				CodeUnsafeArchive, fmt.Errorf("duplicate ZIP path %q", name))
		}
		entries[name] = file
		mode := file.Mode()
		if !mode.IsRegular() && !mode.IsDir() {
			return Result{}, validationError(
				CodeUnsafeArchive, fmt.Errorf("unsafe ZIP entry type %q", name))
		}
		if mode.IsDir() {
			// A directory must carry no content, which is a statement
			// about its uncompressed size. Its compressed size is not
			// zero in practice: deflating nothing still costs a couple
			// of bytes, and common EPUB writers deflate directory
			// entries, so testing that byte count rejects legitimate
			// books.
			if file.UncompressedSize64 != 0 {
				return Result{}, validationError(
					CodeUnsafeArchive,
					fmt.Errorf("ZIP directory %q contains data", name))
			}
			continue
		}
		if file.UncompressedSize64 > uint64(limits.MaxEntryBytes) ||
			ratioExceeds(
				file.UncompressedSize64,
				layout.entries[index].compressedSize,
				limits.MaxCompressionRatio) {
			return Result{}, validationError(
				CodeArchiveLimits, fmt.Errorf("ZIP entry %q exceeds limits", name))
		}
		remaining := limits.MaxUncompressedBytes - total
		entryLimit := limits.MaxEntryBytes
		if remaining < entryLimit {
			entryLimit = remaining
		}
		actual, err := drainEntry(ctx, file, entryLimit)
		if err != nil {
			return Result{}, err
		}
		if ratioExceeds(
			actual,
			layout.entries[index].compressedSize,
			limits.MaxCompressionRatio) {
			return Result{}, validationError(
				CodeArchiveLimits, fmt.Errorf("ZIP entry %q exceeds limits", name))
		}
		if actual > uint64(limits.MaxUncompressedBytes-total) {
			return Result{}, validationError(
				CodeArchiveLimits, errors.New("expanded ZIP exceeds limit"))
		}
		total += int64(actual)
	}
	mimetype, ok := entries["mimetype"]
	if !ok {
		return Result{}, validationError(
			CodeInvalidEPUB, errors.New("mimetype entry is missing"))
	}
	if err := validateMimetype(
		ctx, mimetype, limits.MaxMetadataBytes); err != nil {
		return Result{}, err
	}

	container, ok := entries["META-INF/container.xml"]
	if !ok || !container.Mode().IsRegular() {
		return Result{}, validationError(
			CodeInvalidEPUB, errors.New("container.xml is missing"))
	}
	containerXML, err := readXMLMetadata(
		ctx, container, limits.MaxMetadataBytes)
	if err != nil {
		return Result{}, err
	}
	packagePath, err := parseContainer(containerXML, limits.MaxXMLDepth)
	if err != nil {
		return Result{}, err
	}
	packageFile, ok := entries[packagePath]
	if !ok || !packageFile.Mode().IsRegular() {
		return Result{}, validationError(
			CodeInvalidEPUB, errors.New("package document is missing"))
	}
	packageXML, err := readXMLMetadata(
		ctx, packageFile, limits.MaxMetadataBytes)
	if err != nil {
		return Result{}, err
	}
	packageInfo, err := parsePackage(
		ctx, packageXML, packagePath, entries, limits)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		PackagePath: packagePath, NavigationPath: packageInfo.navigationPath,
	}
	result.Metadata, err = extractPackageMetadata(
		ctx, packageXML, entries, packageInfo, limits)
	if err != nil {
		return Result{}, err
	}
	if encryption, ok := entries["META-INF/encryption.xml"]; ok {
		encryptionXML, err := readXMLMetadata(
			ctx, encryption, limits.MaxMetadataBytes)
		if err != nil {
			return Result{}, err
		}
		obfuscated, err := validateEncryption(
			encryptionXML, entries, packageInfo.manifest, limits.MaxXMLDepth)
		if err != nil {
			return Result{}, err
		}
		result.Encrypted = len(obfuscated) > 0
	}
	return result, nil
}

func (l Limits) valid() bool {
	return l.MaxEntries > 0 &&
		l.MaxDirectoryBytes > 0 &&
		l.MaxUncompressedBytes > 0 &&
		l.MaxEntryBytes > 0 &&
		l.MaxEntryBytes < math.MaxInt64 &&
		l.MaxCompressionRatio > 0 &&
		l.MaxMetadataBytes > 0 &&
		l.MaxMetadataBytes < math.MaxInt64 &&
		l.MaxXMLDepth > 0
}

func validationError(code Code, err error) error {
	return &ValidationError{Code: code, Err: err}
}

type zipEntryLayout struct {
	localOffset    int64
	dataOffset     int64
	compressedSize uint64
	flags          uint16
	method         uint16
	name           string
}

type zipLayout struct {
	entries []zipEntryLayout
}

func preflightZIP(
	ctx context.Context,
	reader io.ReaderAt,
	size int64,
	maxEntries int,
	maxDirectoryBytes int64,
) (zipLayout, error) {
	const (
		endHeaderSize      = 22
		localHeaderSize    = 30
		maxCommentSize     = 1<<16 - 1
		endSignature       = 0x06054b50
		localSignature     = 0x04034b50
		directorySignature = 0x02014b50
	)
	var layout zipLayout
	if size < endHeaderSize {
		return layout, validationError(
			CodeInvalidEPUB, errors.New("ZIP is truncated"))
	}
	tailSize := int64(endHeaderSize + maxCommentSize)
	if tailSize > size {
		tailSize = size
	}
	tail := make([]byte, tailSize)
	if _, err := reader.ReadAt(tail, size-tailSize); err != nil {
		return layout, validationError(CodeInvalidEPUB, err)
	}
	endIndex := -1
	for index := len(tail) - endHeaderSize; index >= 0; index-- {
		if binary.LittleEndian.Uint32(tail[index:index+4]) != endSignature {
			continue
		}
		commentLength := int(binary.LittleEndian.Uint16(
			tail[index+20 : index+22]))
		if index+endHeaderSize+commentLength == len(tail) {
			endIndex = index
			break
		}
	}
	if endIndex < 0 {
		return layout, validationError(
			CodeInvalidEPUB, errors.New("ZIP end record is missing"))
	}
	end := tail[endIndex : endIndex+endHeaderSize]
	if binary.LittleEndian.Uint16(end[4:6]) != 0 ||
		binary.LittleEndian.Uint16(end[6:8]) != 0 {
		return layout, validationError(
			CodeInvalidEPUB, errors.New("multi-disk ZIP is unsupported"))
	}
	entriesOnDisk := binary.LittleEndian.Uint16(end[8:10])
	totalEntries := binary.LittleEndian.Uint16(end[10:12])
	directorySize := binary.LittleEndian.Uint32(end[12:16])
	directoryOffset := binary.LittleEndian.Uint32(end[16:20])
	if entriesOnDisk == math.MaxUint16 || totalEntries == math.MaxUint16 ||
		directorySize == math.MaxUint32 || directoryOffset == math.MaxUint32 {
		return layout, validationError(
			CodeArchiveLimits, errors.New("ZIP64 EPUBs are unsupported"))
	}
	if entriesOnDisk != totalEntries || int(totalEntries) > maxEntries {
		return layout, validationError(
			CodeArchiveLimits, errors.New("ZIP entry count exceeds limit"))
	}
	if int64(directorySize) > maxDirectoryBytes {
		return layout, validationError(
			CodeArchiveLimits,
			errors.New("ZIP central directory exceeds limit"))
	}
	directoryEnd := int64(directoryOffset) + int64(directorySize)
	endOffset := size - tailSize + int64(endIndex)
	if directoryEnd != endOffset || directoryEnd < int64(directoryOffset) {
		return layout, validationError(
			CodeInvalidEPUB, errors.New("invalid ZIP central directory bounds"))
	}
	layout.entries = make([]zipEntryLayout, 0, totalEntries)
	var header [46]byte
	offset := int64(directoryOffset)
	count := 0
	for offset < directoryEnd {
		if err := ctx.Err(); err != nil {
			return zipLayout{}, err
		}
		if directoryEnd-offset < int64(len(header)) {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("truncated ZIP directory entry"))
		}
		if _, err := reader.ReadAt(header[:], offset); err != nil {
			return zipLayout{}, validationError(CodeInvalidEPUB, err)
		}
		if binary.LittleEndian.Uint32(header[0:4]) != directorySignature {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("invalid ZIP directory entry"))
		}
		compressedSize := binary.LittleEndian.Uint32(header[20:24])
		uncompressedSize := binary.LittleEndian.Uint32(header[24:28])
		localOffset := binary.LittleEndian.Uint32(header[42:46])
		if compressedSize == math.MaxUint32 ||
			uncompressedSize == math.MaxUint32 ||
			localOffset == math.MaxUint32 ||
			binary.LittleEndian.Uint16(header[34:36]) != 0 {
			return zipLayout{}, validationError(
				CodeArchiveLimits,
				errors.New("ZIP64 or multi-disk entry is unsupported"))
		}
		nameLength := int64(binary.LittleEndian.Uint16(header[28:30]))
		extraLength := int64(binary.LittleEndian.Uint16(header[30:32]))
		commentLength := int64(binary.LittleEndian.Uint16(header[32:34]))
		flags := binary.LittleEndian.Uint16(header[8:10])
		method := binary.LittleEndian.Uint16(header[10:12])
		if flags&1 != 0 {
			return zipLayout{}, validationError(
				CodeUnsupportedDRM,
				errors.New("ZIP-level encryption is unsupported"))
		}
		name := make([]byte, nameLength)
		if _, err := reader.ReadAt(name, offset+int64(len(header))); err != nil {
			return zipLayout{}, validationError(CodeInvalidEPUB, err)
		}
		offset += int64(len(header)) + nameLength + extraLength + commentLength
		if offset > directoryEnd {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("truncated ZIP directory entry"))
		}
		count++
		if count > maxEntries {
			return zipLayout{}, validationError(
				CodeArchiveLimits, errors.New("ZIP entry count exceeds limit"))
		}
		layout.entries = append(layout.entries, zipEntryLayout{
			localOffset: int64(localOffset), compressedSize: uint64(compressedSize),
			flags: flags, method: method, name: string(name),
		})
	}
	if count != int(totalEntries) {
		return zipLayout{}, validationError(
			CodeInvalidEPUB, errors.New("ZIP entry count is inconsistent"))
	}
	var localHeader [localHeaderSize]byte
	for index := range layout.entries {
		entry := &layout.entries[index]
		if entry.localOffset < 0 ||
			entry.localOffset+localHeaderSize > int64(directoryOffset) {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("invalid ZIP local header bounds"))
		}
		if _, err := reader.ReadAt(localHeader[:], entry.localOffset); err != nil {
			return zipLayout{}, validationError(CodeInvalidEPUB, err)
		}
		if binary.LittleEndian.Uint32(localHeader[0:4]) != localSignature {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("invalid ZIP local header"))
		}
		nameLength := int64(binary.LittleEndian.Uint16(localHeader[26:28]))
		extraLength := int64(binary.LittleEndian.Uint16(localHeader[28:30]))
		if binary.LittleEndian.Uint16(localHeader[6:8]) != entry.flags ||
			binary.LittleEndian.Uint16(localHeader[8:10]) != entry.method {
			return zipLayout{}, validationError(
				CodeInvalidEPUB,
				errors.New("ZIP local and central headers disagree"))
		}
		localName := make([]byte, nameLength)
		if _, err := reader.ReadAt(
			localName, entry.localOffset+localHeaderSize); err != nil {
			return zipLayout{}, validationError(CodeInvalidEPUB, err)
		}
		if string(localName) != entry.name {
			return zipLayout{}, validationError(
				CodeInvalidEPUB,
				errors.New("ZIP local and central names disagree"))
		}
		entry.dataOffset = entry.localOffset +
			localHeaderSize + nameLength + extraLength
		dataEnd := entry.dataOffset + int64(entry.compressedSize)
		if entry.dataOffset < entry.localOffset || dataEnd < entry.dataOffset ||
			dataEnd > int64(directoryOffset) {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("invalid ZIP entry data bounds"))
		}
	}
	// Sorted by where the bytes actually live, so the scan below can
	// look at neighbours. The order entries are *listed* in says
	// nothing about whether the file is readable: OCF asks for
	// mimetype first, and no reader in the wild insists on it, so
	// neither does this. What must not happen is two entries claiming
	// the same bytes.
	ordered := append([]zipEntryLayout(nil), layout.entries...)
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].localOffset < ordered[j].localOffset
	})
	for index := 1; index < len(ordered); index++ {
		previousEnd := ordered[index-1].dataOffset +
			int64(ordered[index-1].compressedSize)
		if previousEnd > ordered[index].localOffset ||
			ordered[index-1].localOffset == ordered[index].localOffset {
			return zipLayout{}, validationError(
				CodeInvalidEPUB, errors.New("overlapping ZIP entries"))
		}
	}
	return layout, nil
}

func safeArchivePath(name string) (string, error) {
	if name == "" || strings.ContainsRune(name, 0) ||
		strings.Contains(name, "\\") || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("unsafe ZIP path %q", name)
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") ||
		clean != strings.TrimSuffix(name, "/") {
		return "", fmt.Errorf("unsafe ZIP path %q", name)
	}
	return clean, nil
}

func ratioExceeds(uncompressed, compressed, limit uint64) bool {
	if uncompressed == 0 {
		return false
	}
	if compressed == 0 {
		return true
	}
	quotient := uncompressed / compressed
	return quotient > limit ||
		(quotient == limit && uncompressed%compressed != 0)
}

type contextReader struct {
	ctx context.Context
	src io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(buffer)
}

func drainEntry(
	ctx context.Context,
	file *zip.File,
	maxBytes int64,
) (uint64, error) {
	reader, err := file.Open()
	if err != nil {
		return 0, validationError(CodeInvalidEPUB, err)
	}
	defer reader.Close()
	written, err := io.Copy(
		io.Discard, io.LimitReader(contextReader{ctx: ctx, src: reader}, maxBytes+1))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return 0, ctxErr
		}
		return 0, validationError(CodeInvalidEPUB, err)
	}
	if written > maxBytes {
		return 0, validationError(
			CodeArchiveLimits, fmt.Errorf("ZIP entry %q exceeds limit", file.Name))
	}
	return uint64(written), nil
}

func validateMimetype(ctx context.Context, file *zip.File, maxBytes int64) error {
	value, err := readMetadata(ctx, file, maxBytes)
	if err != nil {
		return err
	}
	if !bytes.Equal(bytes.TrimRight(value, "\r\n"), []byte("application/epub+zip")) {
		return validationError(
			CodeInvalidEPUB, errors.New("invalid EPUB mimetype"))
	}
	return nil
}

func readMetadata(
	ctx context.Context,
	file *zip.File,
	maxBytes int64,
) ([]byte, error) {
	if file.UncompressedSize64 > uint64(maxBytes) {
		return nil, validationError(
			CodeArchiveLimits, fmt.Errorf("metadata %q exceeds limit", file.Name))
	}
	reader, err := file.Open()
	if err != nil {
		return nil, validationError(CodeInvalidEPUB, err)
	}
	defer reader.Close()
	value, err := io.ReadAll(
		io.LimitReader(contextReader{ctx: ctx, src: reader}, maxBytes+1))
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, validationError(CodeInvalidEPUB, err)
	}
	if int64(len(value)) > maxBytes {
		return nil, validationError(
			CodeArchiveLimits, fmt.Errorf("metadata %q exceeds limit", file.Name))
	}
	return value, nil
}

func readXMLMetadata(ctx context.Context, file *zip.File, maxBytes int64) ([]byte, error) {
	data, err := readMetadata(ctx, file, maxBytes)
	if err != nil {
		return nil, err
	}
	return DecodeXMLMetadata(data, maxBytes)
}

// DecodeXMLMetadata converts size-checked XML to UTF-8, limiting the decoded
// body to maxBytes and dropping the old encoding declaration on conversion.
func DecodeXMLMetadata(data []byte, maxBytes int64) ([]byte, error) {
	doc := bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if !bytes.HasPrefix(doc, []byte("<?xml")) {
		return data, nil
	}
	dec := xml.NewDecoder(bytes.NewReader(doc))
	var body io.Reader
	dec.CharsetReader = func(label string, input io.Reader) (io.Reader, error) {
		var err error
		body, err = charset.NewReaderLabel(label, input)
		return body, err
	}
	if _, err := dec.Token(); err != nil {
		return nil, validationError(CodeInvalidEPUB, err)
	}
	if body == nil {
		return data, nil
	}
	decoded, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, validationError(CodeInvalidEPUB, err)
	}
	if int64(len(decoded)) > maxBytes {
		return nil, validationError(CodeArchiveLimits, errors.New("decoded XML exceeds metadata limit"))
	}
	return decoded, nil
}

func parseContainer(value []byte, maxDepth int) (string, error) {
	return parseContainerLanguage(value, maxDepth, "")
}

func parseContainerLanguage(value []byte, maxDepth int, lang string) (string, error) {
	const containerNamespace = "urn:oasis:names:tc:opendocument:xmlns:container"
	decoder := xml.NewDecoder(bytes.NewReader(value))
	depth := 0
	roots := 0
	var packagePath string
	var stack []xml.Name
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if packagePath == "" {
				return "", validationError(
					CodeInvalidEPUB,
					errors.New("container has no package document"))
			}
			if roots != 1 {
				return "", validationError(
					CodeInvalidEPUB,
					errors.New("container must have one document root"))
			}
			return packagePath, nil
		}
		if err != nil {
			return "", validationError(CodeInvalidEPUB, err)
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots != 1 || typed.Name.Local != "container" ||
					typed.Name.Space != containerNamespace {
					return "", validationError(
						CodeInvalidEPUB,
						errors.New("invalid container document root"))
				}
			}
			depth++
			parent := xml.Name{}
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			stack = append(stack, typed.Name)
			if depth > maxDepth {
				return "", validationError(
					CodeArchiveLimits, errors.New("container XML is too deep"))
			}
			if typed.Name == (xml.Name{
				Space: containerNamespace, Local: "rootfile",
			}) && parent == (xml.Name{
				Space: containerNamespace, Local: "rootfiles",
			}) {
				fullPath := unqualifiedAttribute(typed.Attr, "full-path")
				mediaType := unqualifiedAttribute(typed.Attr, "media-type")
				if mediaType == "application/oebps-package+xml" {
					clean, err := safeArchivePath(fullPath)
					if err != nil {
						return "", validationError(CodeUnsafeArchive, err)
					}
					if lang != "" {
						const rendition = "http://www.idpf.org/2013/rendition"
						for _, attr := range typed.Attr {
							if attr.Name.Space == rendition && attr.Name.Local == "language" && attr.Value == lang {
								packagePath = clean
							}
						}
					} else if packagePath == "" {
						packagePath = clean
					}
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != typed.Name {
				return "", validationError(
					CodeInvalidEPUB,
					errors.New("invalid container XML structure"))
			}
			stack = stack[:len(stack)-1]
			depth--
		case xml.Directive:
			if err := checkDirective(typed); err != nil {
				return "", err
			}
		}
	}
}

type packageDetails struct {
	navigationPath string
	ncxPath        string
	manifest       map[string]string
	manifestByID   map[string]manifestItem
	cover          *manifestItem
	// namedCover is the first manifest image that is a cover in every
	// way except the one that counts. See coverByName.
	namedCover *manifestItem
}

type manifestItem struct {
	path      string
	mediaType string
}

type navigationDocument struct {
	path      string
	root      string
	namespace string
}

func parsePackage(
	ctx context.Context,
	value []byte,
	packagePath string,
	entries map[string]*zip.File,
	limits Limits,
) (packageDetails, error) {
	const packageNamespace = "http://www.idpf.org/2007/opf"
	decoder := xml.NewDecoder(bytes.NewReader(value))
	depth := 0
	roots := 0
	manifestItems := 0
	details := packageDetails{
		manifest: make(map[string]string), manifestByID: make(map[string]manifestItem),
	}
	navigationSeen := make(map[string]bool)
	var navigation []navigationDocument
	var stack []xml.Name
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if roots != 1 {
				return packageDetails{}, validationError(
					CodeInvalidEPUB,
					errors.New("package must have one document root"))
			}
			for _, document := range navigation {
				file, ok := entries[document.path]
				if !ok || !file.Mode().IsRegular() {
					return packageDetails{}, validationError(
						CodeInvalidEPUB,
						errors.New("navigation document is missing"))
				}
				navigationXML, err := readXMLMetadata(
					ctx, file, limits.MaxMetadataBytes)
				if err != nil {
					return packageDetails{}, err
				}
				if err := validateXMLDocument(
					navigationXML,
					limits.MaxXMLDepth,
					"navigation",
					document.root,
					document.namespace,
				); err != nil {
					return packageDetails{}, err
				}
			}
			if len(navigation) > 0 {
				details.navigationPath = navigation[0].path
			}
			return details, nil
		}
		if err != nil {
			return packageDetails{}, validationError(CodeInvalidEPUB, err)
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots != 1 || typed.Name.Local != "package" ||
					typed.Name.Space != packageNamespace {
					return packageDetails{}, validationError(
						CodeInvalidEPUB,
						errors.New("invalid package document root"))
				}
			}
			parent := xml.Name{}
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			depth++
			stack = append(stack, typed.Name)
			if depth > limits.MaxXMLDepth {
				return packageDetails{}, validationError(
					CodeArchiveLimits, errors.New("package XML is too deep"))
			}
			if typed.Name != (xml.Name{
				Space: packageNamespace, Local: "item",
			}) || parent != (xml.Name{
				Space: packageNamespace, Local: "manifest",
			}) {
				continue
			}
			manifestItems++
			if manifestItems > limits.MaxEntries {
				return packageDetails{}, validationError(
					CodeArchiveLimits,
					errors.New("package manifest exceeds entry limit"))
			}
			href := unqualifiedAttribute(typed.Attr, "href")
			id := unqualifiedAttribute(typed.Attr, "id")
			mediaType := unqualifiedAttribute(typed.Attr, "media-type")
			properties := unqualifiedAttribute(typed.Attr, "properties")
			if href == "" || mediaType == "" {
				return packageDetails{}, validationError(
					CodeInvalidEPUB,
					errors.New("manifest item lacks href or media type"))
			}
			resolved, err := resolveArchiveReference(packagePath, href)
			if err != nil {
				return packageDetails{}, err
			}
			if existing, duplicate := details.manifest[resolved]; duplicate && existing != mediaType {
				return packageDetails{}, validationError(
					CodeInvalidEPUB,
					fmt.Errorf("conflicting manifest path %q", resolved))
			}
			details.manifest[resolved] = mediaType
			item := manifestItem{path: resolved, mediaType: mediaType}
			if id != "" {
				if _, duplicate := details.manifestByID[id]; duplicate {
					return packageDetails{}, validationError(
						CodeInvalidEPUB,
						fmt.Errorf("duplicate manifest id %q", id))
				}
				details.manifestByID[id] = item
			}
			if details.cover == nil && propertyToken(properties, "cover-image") {
				cover := item
				details.cover = &cover
			}
			// Recorded here, in manifest order, rather than searched for
			// later: manifestByID is a map, and picking a cover by
			// ranging over one would hand a publication with two
			// candidates a different cover on every process.
			if details.namedCover == nil && coverByName(id, resolved) &&
				strings.HasPrefix(strings.ToLower(mediaType), "image/") {
				named := item
				details.namedCover = &named
			}
			isNavigation := mediaType == "application/x-dtbncx+xml" ||
				propertyToken(properties, "nav")
			if !isNavigation || navigationSeen[resolved] {
				continue
			}
			navigationSeen[resolved] = true
			document := navigationDocument{
				path: resolved, root: "html",
				namespace: "http://www.w3.org/1999/xhtml",
			}
			if mediaType == "application/x-dtbncx+xml" {
				document.root = "ncx"
				document.namespace = "http://www.daisy.org/z3986/2005/ncx/"
				if details.ncxPath == "" {
					details.ncxPath = resolved
				}
			}
			navigation = append(navigation, document)
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != typed.Name {
				return packageDetails{}, validationError(
					CodeInvalidEPUB,
					errors.New("invalid package XML structure"))
			}
			stack = stack[:len(stack)-1]
			depth--
		case xml.Directive:
			if err := checkDirective(typed); err != nil {
				return packageDetails{}, err
			}
		}
	}
}

func propertyToken(properties, token string) bool {
	for _, property := range strings.Fields(properties) {
		if property == token {
			return true
		}
	}
	return false
}

// coverByName reports whether a manifest item is the publication's cover
// in every way except the one that counts.
//
// A cover is normally declared: EPUB 3 marks the manifest item
// cover-image, EPUB 2 points at it with <meta name="cover">. Plenty of
// real books do neither and simply call the file cover.jpg, leaving the
// image reachable only as an ordinary page of the book. A reader opening
// such a book sees the cover, because the cover page is page one; a
// server extracting metadata sees nothing and reports no cover at all.
//
// So the name is taken as the declaration when there is no other. It is
// the last thing consulted, it only ever selects an image the manifest
// already lists, and it changes no bounds: an item found this way is
// read exactly like a declared one.
func coverByName(id, archivePath string) bool {
	return coverStem(id) ||
		coverStem(archivePath[strings.LastIndex(archivePath, "/")+1:])
}

// coverStem reports whether a name is "cover" once any extension is
// dropped, so that both an id of "cover" and one of "cover.jpg" count.
func coverStem(name string) bool {
	if dot := strings.LastIndex(name, "."); dot > 0 {
		name = name[:dot]
	}
	return strings.EqualFold(name, "cover")
}

func resolveArchiveReference(basePath, reference string) (string, error) {
	parsed, err := url.Parse(reference)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", validationError(
			CodeUnsafeArchive, errors.New("unsafe publication reference"))
	}
	unescaped, err := url.PathUnescape(parsed.Path)
	if err != nil {
		return "", validationError(CodeInvalidEPUB, err)
	}
	resolved := path.Join(path.Dir(basePath), unescaped)
	clean, err := safeArchivePath(resolved)
	if err != nil {
		return "", validationError(CodeUnsafeArchive, err)
	}
	return clean, nil
}

func unqualifiedAttribute(attributes []xml.Attr, name string) string {
	for _, attribute := range attributes {
		if attribute.Name.Space == "" && attribute.Name.Local == name {
			return attribute.Value
		}
	}
	return ""
}

// Some NCX producers omit the specification path in the DAISY namespace.
const shortenedNCXNamespace = "http://www.daisy.org//ncx/"

func validateXMLDocument(
	value []byte,
	maxDepth int,
	name, root, namespace string,
) error {
	decoder := xml.NewDecoder(bytes.NewReader(value))
	depth := 0
	roots := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if roots != 1 {
				return validationError(
					CodeInvalidEPUB,
					fmt.Errorf("%s must have one document root", name))
			}
			return nil
		}
		if err != nil {
			return validationError(CodeInvalidEPUB, err)
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				shortNCX := root == "ncx" && typed.Name.Space == shortenedNCXNamespace
				if roots != 1 || typed.Name.Local != root || (typed.Name.Space != namespace && !shortNCX) {
					return validationError(
						CodeInvalidEPUB,
						fmt.Errorf("invalid %s document root", name))
				}
			}
			depth++
			if depth > maxDepth {
				return validationError(
					CodeArchiveLimits, fmt.Errorf("%s XML is too deep", name))
			}
		case xml.EndElement:
			depth--
		case xml.Directive:
			if err := checkDirective(typed); err != nil {
				return err
			}
		}
	}
}

// validateEncryption validates META-INF/encryption.xml and returns the
// archive path of every entry it declares obfuscated, mapped to the
// obfuscation algorithm URI. Only the two font-obfuscation schemes EPUB
// permits (IDPF and Adobe's variant) are accepted; anything else is
// rejected as unsupported DRM before a Publication is ever built. The
// returned map is what OpenIndexedResource and Publication.OpenResource
// use to know which entries need XOR deobfuscation before their bytes
// reach a caller.
func validateEncryption(
	value []byte,
	entries map[string]*zip.File,
	manifest map[string]string,
	maxDepth int,
) (map[string]string, error) {
	const (
		idpfObfuscation  = "http://www.idpf.org/2008/embedding"
		adobeObfuscation = "http://ns.adobe.com/pdf/enc#RC"
		containerNS      = "urn:oasis:names:tc:opendocument:xmlns:container"
		xmlEncryptionNS  = "http://www.w3.org/2001/04/xmlenc#"
	)
	decoder := xml.NewDecoder(bytes.NewReader(value))
	depth := 0
	roots := 0
	obfuscated := map[string]string{}
	var currentAlgorithm, currentReference string
	methods, cipherData, references := 0, 0, 0
	insideEncryptedData := false
	var stack []xml.Name
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			if roots != 1 || insideEncryptedData {
				return nil, validationError(
					CodeInvalidEPUB,
					errors.New("invalid encryption document structure"))
			}
			return obfuscated, nil
		}
		if err != nil {
			return nil, validationError(CodeInvalidEPUB, err)
		}
		switch typed := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots != 1 || typed.Name.Local != "encryption" ||
					typed.Name.Space != containerNS {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("invalid encryption document root"))
				}
			}
			parent := xml.Name{}
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			depth++
			stack = append(stack, typed.Name)
			if depth > maxDepth {
				return nil, validationError(
					CodeArchiveLimits, errors.New("encryption XML is too deep"))
			}
			switch typed.Name {
			case xml.Name{Space: xmlEncryptionNS, Local: "EncryptedData"}:
				if insideEncryptedData || parent != (xml.Name{
					Space: containerNS, Local: "encryption",
				}) {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("invalid EncryptedData structure"))
				}
				insideEncryptedData = true
				currentAlgorithm = ""
				currentReference = ""
				methods = 0
				cipherData = 0
				references = 0
			case xml.Name{Space: xmlEncryptionNS, Local: "EncryptionMethod"}:
				if !insideEncryptedData || parent != (xml.Name{
					Space: xmlEncryptionNS, Local: "EncryptedData",
				}) {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("EncryptionMethod is outside EncryptedData"))
				}
				methods++
				if methods != 1 {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("duplicate EncryptionMethod"))
				}
				currentAlgorithm = unqualifiedAttribute(
					typed.Attr, "Algorithm")
			case xml.Name{Space: xmlEncryptionNS, Local: "CipherData"}:
				if !insideEncryptedData || parent != (xml.Name{
					Space: xmlEncryptionNS, Local: "EncryptedData",
				}) {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("CipherData is outside EncryptedData"))
				}
				cipherData++
				if cipherData != 1 {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("duplicate CipherData"))
				}
			case xml.Name{Space: xmlEncryptionNS, Local: "CipherReference"}:
				if !insideEncryptedData || cipherData != 1 ||
					parent != (xml.Name{
						Space: xmlEncryptionNS, Local: "CipherData",
					}) {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("CipherReference is outside EncryptedData"))
				}
				references++
				if references != 1 {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("duplicate CipherReference"))
				}
				currentReference = unqualifiedAttribute(typed.Attr, "URI")
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != typed.Name {
				return nil, validationError(
					CodeInvalidEPUB,
					errors.New("invalid encryption XML structure"))
			}
			stack = stack[:len(stack)-1]
			if typed.Name == (xml.Name{
				Space: xmlEncryptionNS, Local: "EncryptedData",
			}) {
				if !insideEncryptedData {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New("unexpected EncryptedData close"))
				}
				if methods != 1 || cipherData != 1 || references != 1 {
					return nil, validationError(
						CodeInvalidEPUB,
						errors.New(
							"EncryptedData requires one method and reference"))
				}
				if currentAlgorithm != idpfObfuscation &&
					currentAlgorithm != adobeObfuscation {
					return nil, validationError(
						CodeUnsupportedDRM,
						fmt.Errorf(
							"unsupported encryption algorithm %q",
							currentAlgorithm))
				}
				reference, err := resolveEncryptedReference(currentReference)
				if err != nil {
					return nil, err
				}
				file, ok := entries[reference]
				mediaType := manifest[reference]
				if !ok || !file.Mode().IsRegular() ||
					!isFontPath(reference) || !isFontMediaType(mediaType) {
					return nil, validationError(
						CodeUnsupportedDRM,
						fmt.Errorf(
							"font obfuscation targets non-font %q",
							reference))
				}
				obfuscated[reference] = currentAlgorithm
				insideEncryptedData = false
			}
			depth--
		case xml.Directive:
			if err := checkDirective(typed); err != nil {
				return nil, err
			}
		}
	}
}

func resolveEncryptedReference(reference string) (string, error) {
	parsed, err := url.Parse(reference)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" ||
		parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", validationError(
			CodeUnsafeArchive, errors.New("unsafe encrypted resource reference"))
	}
	unescaped, err := url.PathUnescape(parsed.Path)
	if err != nil {
		return "", validationError(CodeInvalidEPUB, err)
	}
	clean, err := safeArchivePath(unescaped)
	if err != nil {
		return "", validationError(CodeUnsafeArchive, err)
	}
	return clean, nil
}

func isFontPath(name string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".otf", ".ttf", ".woff", ".woff2":
		return true
	default:
		return false
	}
}

func isFontMediaType(mediaType string) bool {
	switch strings.ToLower(mediaType) {
	// The registered types are font/*; everything else here is a legacy
	// spelling that real EPUB writers still emit. They name the same
	// bytes, and refusing them rejects the book over a label.
	case "application/font-sfnt",
		"application/font-woff",
		"application/vnd.ms-opentype",
		"application/x-font-opentype",
		"application/x-font-truetype",
		"application/x-font-ttf",
		"application/x-truetype-font",
		"application/x-font-otf",
		"font/opentype",
		"font/truetype",
		"font/otf",
		"font/ttf",
		"font/woff",
		"font/woff2":
		return true
	default:
		return false
	}
}

// checkDirective decides whether an XML directive is safe to ignore.
//
// A bare doctype is not a threat and is everywhere in real books: EPUB 3
// navigation documents are XHTML5 and carry <!DOCTYPE html>, and EPUB 2
// packages routinely carry a public doctype. Refusing all directives
// rejected those books outright.
//
// What must still be refused is a document type definition that declares
// entities. Entity declarations are how a parser is talked into expanding
// a small document into a huge one, or into reading a file it was never
// meant to see. Go's parser does not expand them, so this is a second
// line of defence rather than the only one, but a book that tries has no
// business in a library.
func checkDirective(directive xml.Directive) error {
	if !containsEntityDeclaration(directive) {
		return nil
	}
	return validationError(
		CodeInvalidEPUB, errors.New("XML entity declarations are not allowed"))
}

// containsEntityDeclaration reports whether a directive declares an
// entity. The match is on the "<!ENTITY" that opens a declaration, case
// insensitively, which is the only form XML allows.
func containsEntityDeclaration(directive xml.Directive) bool {
	const marker = "<!ENTITY"
	body := directive
	for i := 0; i+len(marker) <= len(body); i++ {
		if body[i] != '<' {
			continue
		}
		if asciiEqualFold(body[i:i+len(marker)], marker) {
			return true
		}
	}
	return false
}

func asciiEqualFold(got []byte, want string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		c := got[i]
		if 'a' <= c && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c != want[i] {
			return false
		}
	}
	return true
}
