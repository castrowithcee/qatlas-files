package fileops

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// readCounter counts what is read from a host.
type readCounter struct {
	fsys.FS
	read atomic.Int64
}

type readFile struct {
	fsys.File
	c *readCounter
}

func (c *readCounter) Open(ctx context.Context, name string) (fsys.File, error) {
	f, err := c.FS.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	return readFile{f, c}, nil
}

func (f readFile) ReadAt(ctx context.Context, p []byte, off int64) (int, error) {
	n, err := f.File.ReadAt(ctx, p, off)
	f.c.read.Add(int64(n))
	return n, err
}

// TestOutOfAnArchive copies a packed tar whose order is not that of the names, with owners and rights that prove nothing.
func TestOutOfAnArchive(t *testing.T) {
	var packed bytes.Buffer
	gz := gzip.NewWriter(&packed)
	w := tar.NewWriter(gz)
	want := map[string]string{}
	add := func(h *tar.Header, text string) {
		h.Size, h.ModTime, h.Uname, h.Gname = int64(len(text)), old, "root", "root"
		check(t, w.WriteHeader(h))
		_, err := w.Write([]byte(text))
		check(t, err)
	}
	for i := range 60 {
		name := fmt.Sprintf("d%d/%d", i%3, (i*37)%60)
		want[name] = strings.Repeat(fmt.Sprintf("%d %x ", i, i*i*7919), 2000)
		if i == 30 {
			want[name] = strings.Repeat(want[name], 100) // too large to keep
		}
		add(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o4755}, want[name])
	}
	want["link"] = "->d0/0"
	add(&tar.Header{Name: "link", Typeflag: tar.TypeSymlink, Linkname: "d0/0"}, "")
	check(t, w.Close())
	check(t, gz.Close())

	for _, to := range []string{"a", "b"} {
		w := newWorld(t)
		if to == "a" {
			w.local()
		}
		at := memfs.HomeDir + "/x.tar.gz"
		check(t, w.a.Create(t.Context(), at, 0o644, bytes.NewReader(packed.Bytes())))
		counted := &readCounter{FS: w.a}
		layer := archive.New(counted)
		w.spec.Connect = func(_ context.Context, host string) (fsys.FS, error) {
			if host == "b" {
				return w.b, nil
			}
			return layer, nil
		}
		w.done(w.start(at+"/d0", at+"/d1", at+"/d2", at+"/link"))
		dst := w.b
		if to == "a" {
			dst = w.a
		}
		same(t, dst, "/dst", want)
		info, err := dst.Lstat(t.Context(), "/dst/d0/0")
		check(t, err)
		if info.UID != memfs.UID || info.Mode&fs.ModeSetuid != 0 || info.Mode.Perm() != 0o755 || !info.ModTime.Equal(old) {
			t.Errorf("the copy is %+v", info)
		}
		// Once for the directory and once for the content.
		if read := counted.read.Load(); read > 5*int64(packed.Len()) {
			t.Errorf("read %d bytes of an archive with %d", read, packed.Len())
		}
	}
}

func TestIntoAnArchive(t *testing.T) {
	w := newWorld(t)
	tree(t, w.a, "/src", map[string]string{"a": "1"})
	var empty bytes.Buffer
	check(t, tar.NewWriter(&empty).Close())
	check(t, w.b.Create(t.Context(), "/dst/x.tar", 0o644, &empty))
	w.spec.Dir = "/dst/x.tar"
	w.spec.Connect = func(_ context.Context, host string) (fsys.FS, error) {
		if host == "b" {
			return archive.New(w.b), nil
		}
		return w.a, nil
	}
	s := w.run(w.start("/src/a"))
	if s.State != jobs.Failed || len(s.Failures) != 1 || !errors.Is(s.Failures[0].Err, archive.ErrReadOnly) {
		t.Errorf("got %+v", s)
	}
}
