package archive_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

// entry is what a test puts into an archive. A name with "/" at its end is a folder, link makes a symlink, hard a hard
// link.
type entry struct {
	name, content, link, hard string
}

var changed = time.Date(2025, 3, 4, 5, 6, 8, 0, time.UTC)

// formats packs entries in each format, by the ending of the file.
var formats = map[string]func(t testing.TB, entries ...entry) []byte{
	".zip": func(t testing.TB, entries ...entry) []byte { return zipOf(t, zip.Deflate, entries...) },
	".tar": tarOf,
	".tar.gz": func(t testing.TB, entries ...entry) []byte {
		return gzipped(t, tarOf(t, entries...))
	},
	".tgz": func(t testing.TB, entries ...entry) []byte {
		return gzipped(t, tarOf(t, entries...))
	},
	".tar.zst": func(t testing.TB, entries ...entry) []byte {
		return zstded(t, tarOf(t, entries...))
	},
	".tzst": func(t testing.TB, entries ...entry) []byte {
		return zstded(t, tarOf(t, entries...))
	},
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func zipOf(t testing.TB, method uint16, entries ...entry) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: method, Modified: changed}
		h.SetMode(0o640)
		content := e.content
		switch {
		case e.link != "":
			h.SetMode(fs.ModeSymlink | 0o777)
			content = e.link
		case e.name != "" && e.name[len(e.name)-1] == '/':
			h.SetMode(fs.ModeDir | 0o750)
			h.Method = zip.Store
		}
		f, err := w.CreateHeader(h)
		must(t, err)
		_, err = io.WriteString(f, content)
		must(t, err)
	}
	must(t, w.Close())
	return out.Bytes()
}

func tarOf(t testing.TB, entries ...entry) []byte {
	t.Helper()
	var out bytes.Buffer
	w := tar.NewWriter(&out)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Typeflag: tar.TypeReg, Mode: 0o640, Size: int64(len(e.content)), ModTime: changed,
			Uid: 7, Gid: 8, Uname: "ann", Gname: "staff"}
		switch {
		case e.link != "":
			h.Typeflag, h.Linkname = tar.TypeSymlink, e.link
		case e.hard != "":
			h.Typeflag, h.Linkname = tar.TypeLink, e.hard
		case e.name != "" && e.name[len(e.name)-1] == '/':
			h.Typeflag, h.Mode = tar.TypeDir, 0o750
		}
		must(t, w.WriteHeader(h))
		_, err := io.WriteString(w, e.content)
		must(t, err)
	}
	must(t, w.Close())
	return out.Bytes()
}

func gzipped(t testing.TB, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	_, err := w.Write(data)
	must(t, err)
	must(t, w.Close())
	return out.Bytes()
}

func zstded(t testing.TB, data []byte) []byte {
	t.Helper()
	w, err := zstd.NewWriter(nil)
	must(t, err)
	return w.EncodeAll(data, nil)
}
