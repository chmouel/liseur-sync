package epub

import (
	"archive/zip"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
)

// Archive is an opened EPUB for use by exporters.
type Archive struct {
	zr   *zip.ReadCloser
	arch *epubArchive
	// OPF is the archive path of the package document.
	OPF string
}

// OpenArchive opens an EPUB and locates its package document.
func OpenArchive(filePath string) (*Archive, error) {
	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, fmt.Errorf("invalid EPUB archive: %w", err)
	}
	arch := newArchive(&zr.Reader)
	opf, err := arch.findPackage()
	if err != nil {
		_ = zr.Close()
		return nil, err
	}
	return &Archive{zr: zr, arch: arch, OPF: opf}, nil
}

// Close releases the archive.
func (a *Archive) Close() error { return a.zr.Close() }

// Files lists the archive entries in stored order.
func (a *Archive) Files() []*zip.File { return a.zr.File }

// Read returns an entry's bytes under the same size limits as ReadBook.
func (a *Archive) Read(name string) ([]byte, error) { return a.arch.readByName(name) }

// ReadXML returns a UTF-8 document under the same size limits as Read.
func (a *Archive) ReadXML(name string) ([]byte, error) { return a.arch.readXML(name) }

// Resolve maps a path to an archive entry name, tolerating case and
// Unicode normalization differences; "" when absent or ambiguous.
func (a *Archive) Resolve(name string) string { return a.arch.resolve(name) }

// ResolveHref resolves a manifest href relative to the package document.
func (a *Archive) ResolveHref(href string) string {
	base := path.Dir(a.OPF)
	if base == "." {
		base = ""
	}
	p, _, _ := strings.Cut(strings.ReplaceAll(strings.TrimSpace(href), "\\", "/"), "#")
	return a.arch.resolveHref(base, p)
}

// Spine returns the narratable spine documents in reading order, matching
// the Chapter.Href values produced by ReadBook.
func (a *Archive) Spine() ([]string, error) {
	raw, err := a.ReadXML(a.OPF)
	if err != nil {
		return nil, err
	}
	pkg, err := parseOPF(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid EPUB package %q: %w", a.OPF, err)
	}
	return spineDocuments(a.arch, pkg, a.OPF), nil
}

// Write writes mimetype first and stored, then every original entry
// (replaced ones re-compressed, others copied as is), then extra entries.
func (arch *Archive) Write(w io.Writer, replaced map[string][]byte, extra func(*zip.Writer) error) error {
	zw := zip.NewWriter(w)
	if err := WriteEntry(zw, "mimetype", zip.Store, strings.NewReader("application/epub+zip")); err != nil {
		return err
	}
	for _, f := range arch.Files() {
		// Calibre stores directories as deflated entries with a few payload
		// bytes, which zip.Writer refuses to copy. EPUB needs none of them.
		if f.Name == "mimetype" || strings.HasSuffix(f.Name, "/") {
			continue
		}
		if b, ok := replaced[f.Name]; ok {
			if err := WriteEntry(zw, f.Name, zip.Deflate, strings.NewReader(string(b))); err != nil {
				return err
			}
			continue
		}
		if err := zw.Copy(f); err != nil {
			return err
		}
	}
	if extra != nil {
		if err := extra(zw); err != nil {
			return err
		}
	}
	return zw.Close()
}

func WriteEntry(zw *zip.Writer, name string, method uint16, r io.Reader) error {
	fh := &zip.FileHeader{Name: name, Method: method}
	// A modification time adds a ZIP extra field, which EPUB forbids on mimetype.
	if name != "mimetype" {
		fh.Modified = time.Now()
	}
	fw, err := zw.CreateHeader(fh)
	if err != nil {
		return err
	}
	_, err = io.Copy(fw, r)
	return err
}
