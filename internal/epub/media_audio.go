package epub

import (
	"archive/zip"
	"errors"
	"io"
)

// AudioMediaType allows only declared audio formats that browsers can play.
func (idx *Index) AudioMediaType(name string) string {
	if !idx.HasResource(name) {
		return ""
	}
	for _, link := range idx.Manifest.Resources {
		path, err := publicationPath(link.Href.String())
		if err != nil || path != name || link.MediaType == nil {
			continue
		}
		switch link.MediaType.String() {
		case "audio/mpeg", "audio/mp4", "audio/aac", "audio/ogg", "audio/opus", "audio/wav", "audio/x-wav":
			return link.MediaType.String()
		}
	}
	return ""
}

func OpenIndexedAudio(source io.ReaderAt, size int64, idx *Index, name string) (io.ReadSeekCloser, error) {
	archive, err := OpenIndexedArchive(source, size, idx)
	if err != nil {
		return nil, err
	}
	f := archive.files[name]
	if f == nil {
		return nil, ErrPublicationChanged
	}
	entry := idx.Entries[name]
	reader, length, err := openIndexedFile(f, entry, idx, name)
	if err != nil {
		return nil, err
	}
	if f.Method == zip.Store {
		reader.Close()
		if entry.CompressedSize != entry.UncompressedSize {
			return nil, ErrPublicationChanged
		}
		return storedAudio{io.NewSectionReader(source, entry.Offset, length)}, nil
	}
	return &deflatedAudio{file: f, reader: reader, size: length}, nil
}

type storedAudio struct{ *io.SectionReader }

func (storedAudio) Close() error { return nil }

// Seek records the desired position. ServeContent probes the end for the
// length, so only a real read may advance a deflate stream.
type deflatedAudio struct {
	file   *zip.File
	reader io.ReadCloser
	size   int64
	pos    int64
	read   int64
}

func (a *deflatedAudio) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		offset += a.pos
	case io.SeekEnd:
		offset += a.size
	default:
		return 0, errors.New("invalid seek origin")
	}
	if offset < 0 || offset > a.size {
		return 0, errors.New("audio seek outside entry")
	}
	a.pos = offset
	return offset, nil
}

func (a *deflatedAudio) Read(p []byte) (int, error) {
	if a.pos < a.read {
		reader, err := a.file.Open()
		if err != nil {
			return 0, err
		}
		a.reader.Close()
		a.reader, a.read = reader, 0
	}
	skipped, err := io.CopyN(io.Discard, a.reader, a.pos-a.read)
	a.read += skipped
	if err != nil {
		return 0, err
	}
	n, err := a.reader.Read(p)
	a.pos += int64(n)
	a.read += int64(n)
	return n, err
}

func (a *deflatedAudio) Close() error { return a.reader.Close() }
