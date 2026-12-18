package archive_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

// walk reads everything h has and returns the first error.
func (h *host) walk(dir string) error {
	entries, err := fsys.Entries(h.Context(), h.files, h.path+dir)
	if err != nil {
		return err
	}
	var first error
	for name, info := range entries {
		switch {
		case info.Mode.IsDir():
			err = h.walk(dir + "/" + name)
		case info.Mode.IsRegular():
			_, err = h.content(dir + "/" + name)
		}
		if first == nil {
			first = err
		}
	}
	return first
}

func TestTruncated(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			data := pack(t, entry{name: "a", content: strings.Repeat("0123456789", 100)}, entry{name: "b", content: "b"})
			for _, n := range []int{1, 100, len(data) / 4, len(data) / 2} {
				h := newHost(t, "a"+ending, data[:n])
				h.is(h.walk(""), archive.ErrDamaged)
			}
		})
	}
}

// TestChangedBytes has no archive that ends the program or gives wrong content without an error where the format has a
// checksum.
func TestChangedBytes(t *testing.T) {
	content := strings.Repeat("0123456789", 20)
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			data := pack(t, entry{name: "a", content: content}, entry{name: "l", link: "a"})
			for i := 0; i < len(data); i += 1 + len(data)/400 {
				bad := bytes.Clone(data)
				bad[i] ^= 0x55
				h := newHost(t, "a"+ending, bad)
				var e *fsys.Error
				if err := h.walk(""); err != nil && !errors.As(err, &e) {
					t.Errorf("byte %d: error %v (%T)", i, err, err)
				}
				if got, err := h.content("/a"); ending != ".tar" && err == nil && got != content {
					t.Errorf("byte %d: wrong content without an error", i)
				}
			}
		})
	}
}

// TestChecksumAtTheEnd finds a wrong byte also when the last read asks for no more than there is.
func TestChecksumAtTheEnd(t *testing.T) {
	large := strings.Repeat("x", 17<<20)
	data := zipOf(t, zip.Store, entry{name: "a", content: large})
	data[1000] = 'y'
	h := newHost(t, "a.zip", data)
	f, err := h.files.Open(t.Context(), h.path+"/a")
	must(t, err)
	defer f.Close()
	_, err = f.ReadAt(t.Context(), make([]byte, len(large)), 0)
	h.is(err, archive.ErrDamaged)
}

func TestPassword(t *testing.T) {
	data := zipOf(t, zip.Deflate, entry{name: "a", content: "secret"}, entry{name: "l", link: "a"})
	for _, magic := range []string{"PK\x03\x04", "PK\x01\x02"} {
		for at := 0; ; {
			i := bytes.Index(data[at:], []byte(magic))
			if i < 0 {
				break
			}
			at += i + 4
			data[at+2+2*(int(magic[2])&1)] |= 1 // the flags lie behind one version or two
		}
	}
	h := newHost(t, "a.zip", data)
	entries, err := fsys.Entries(t.Context(), h.files, h.path)
	must(t, err)
	if len(entries) != 2 || entries["l"].Link != "" {
		t.Errorf("entries %+v", entries)
	}
	_, err = h.files.Open(t.Context(), h.path+"/a")
	h.is(err, fsys.ErrUnsupported, archive.ErrEncrypted)
}

// TestManyEntries refuses directories that would take the memory of the device.
func TestManyEntries(t *testing.T) {
	deep := strings.Repeat("a/", 100_000)
	var entries []entry
	for i := range 20 {
		entries = append(entries, entry{name: fmt.Sprintf("%d/%sx", i, deep)})
	}
	h := newHost(t, "a.tar.gz", formats[".tar.gz"](t, entries...))
	_, err := h.files.List(t.Context(), h.path)
	h.is(err, fsys.ErrUnsupported, archive.ErrTooLarge)
}

// hollow is a huge file that holds only its end.
type hollow struct {
	fsys.FS
	size int64
	end  []byte
}

func (h *hollow) Open(context.Context, string) (fsys.File, error) { return h, nil }
func (h *hollow) Close() error                                    { return nil }
func (h *hollow) Stat(context.Context) (fsys.Info, error) {
	return fsys.Info{Name: "a.zip", Size: h.size}, nil
}

func (h *hollow) ReadAt(_ context.Context, p []byte, off int64) (int, error) {
	clear(p)
	if at := h.size - int64(len(h.end)); off+int64(len(p)) > at {
		copy(p[max(0, at-off):], h.end[max(0, off-at):])
	}
	if off+int64(len(p)) > h.size {
		return int(h.size - off), io.EOF
	}
	return len(p), nil
}

type hollowFS struct {
	fsys.FS
	file *hollow
}

func (h hollowFS) Open(context.Context, string) (fsys.File, error) { return h.file, nil }

// TestClaimedEntries has a zip file that claims more entries than memory can hold.
func TestClaimedEntries(t *testing.T) {
	const size = 1 << 44
	le := binary.LittleEndian
	end := []byte("PK\x06\x06")
	end = le.AppendUint64(end, 44)
	end = append(end, make([]byte, 12)...)
	end = le.AppendUint64(end, size/40)
	end = le.AppendUint64(end, size/40)
	end = le.AppendUint64(end, 46) // size and place of the directory
	end = le.AppendUint64(end, 0)
	end = append(end, "PK\x06\x07\x00\x00\x00\x00"...)
	end = le.AppendUint64(end, size-98)
	end = le.AppendUint32(end, 1)
	end = append(end, "PK\x05\x06\x00\x00\x00\x00"...)
	end = append(end, bytes.Repeat([]byte{0xff}, 12)...)
	end = append(end, 0, 0)
	mem := memfs.New()
	name := memfs.HomeDir + "/a.zip"
	must(t, mem.Create(t.Context(), name, 0o644, strings.NewReader("")))
	_, err := archive.New(hollowFS{mem, &hollow{size: size, end: end}}).List(t.Context(), name)
	if !errors.Is(err, archive.ErrTooLarge) {
		t.Fatalf("error %v", err)
	}
}

// TestBomb ends soon after the context, though a few bytes unpack to far more than anybody waits for.
func TestBomb(t *testing.T) {
	zeros := make([]byte, 64<<20)
	content := string(zeros)
	for _, ending := range []string{".tar.gz", ".tar.zst"} {
		h := newHost(t, "a"+ending, formats[ending](t, entry{name: "a", content: content}, entry{name: "b", content: content}))
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Millisecond)
		_, err := h.files.List(ctx, h.path)
		cancel()
		h.is(err, context.DeadlineExceeded)
		h.read = 0
		f, err := h.files.Open(t.Context(), h.path+"/b")
		must(t, err)
		p := make([]byte, 10)
		_, err = f.ReadAt(t.Context(), p, 60<<20)
		must(t, err)
		must(t, f.Close())
	}
}

// FuzzNames puts any names into a directory. Nothing may lead out of it, and everything has to have a place.
func FuzzNames(f *testing.F) {
	f.Add("a/b\na\n../x\n/y\n\n.\n..", true)
	f.Add("a\na/\na/b/../c\n./a//b/", false)
	f.Add("x\nx (1)\n/x\n\\x\n\\x (3)", true)
	f.Fuzz(func(t *testing.T, names string, stored bool) {
		method := zip.Deflate
		if stored {
			method = zip.Store
		}
		var entries []entry
		for _, name := range strings.Split(names, "\n") {
			if len(name) > 200 || len(entries) > 100 {
				return
			}
			entries = append(entries, entry{name: name})
		}
		h := newHost(t, "a.zip", zipOf(t, method, entries...))
		var check func(dir string)
		check = func(dir string) {
			found, err := fsys.Entries(t.Context(), h.files, dir) // refuses names that are a path
			must(t, err)
			for name, info := range found {
				again, err := h.files.Lstat(t.Context(), dir+"/"+name)
				if err != nil || again != info {
					t.Errorf("%q is %+v alone, %v, and %+v in the list", name, again, err, info)
				}
				if info.Mode.IsDir() {
					check(dir + "/" + name)
				}
			}
		}
		check(h.path)
	})
}
