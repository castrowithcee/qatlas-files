package local

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
)

func TestContract(t *testing.T) {
	// Commands start in the home directory, which must not be the real one.
	t.Setenv("HOME", t.TempDir())
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		f := New()
		return fsystest.Target{
			FS: f, Dir: t.TempDir(), Root: os.Geteuid() == 0, UTF8Only: runtime.GOOS == "darwin",
			Link: os.Link, Inode: inode, Fill: fill, SetFree: f.setFree,
		}
	})
}

func inode(path string) (uint64, error) {
	st, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return st.Sys().(*syscall.Stat_t).Ino, nil
}

func fill(dir string, n int) error {
	for i := range n {
		f, err := os.Create(fmt.Sprintf("%s/file-%06d", dir, i))
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	return nil
}

// setFree makes writes fail like a disk with room for n more bytes, the last one after a part of its bytes.
func (f *FS) setFree(n int64) {
	var left atomic.Int64
	left.Store(n)
	f.write = func(h *os.File, p []byte, off int64) (int, error) {
		if room := left.Add(-int64(len(p))) + int64(len(p)); room < int64(len(p)) {
			m, _ := h.WriteAt(p[:max(0, room)], off)
			return m, &os.PathError{Op: "write", Path: h.Name(), Err: syscall.ENOSPC}
		}
		return h.WriteAt(p, off)
	}
}

func TestErrorKinds(t *testing.T) {
	for no, want := range map[syscall.Errno]error{
		syscall.EPERM: fsys.ErrPermission, syscall.EACCES: fsys.ErrPermission, syscall.ENOENT: fsys.ErrNotExist,
		syscall.ELOOP: fsys.ErrNotExist, syscall.EEXIST: fsys.ErrExist, syscall.ENOTEMPTY: fsys.ErrNotEmpty,
		syscall.ENOSPC: fsys.ErrNoSpace, syscall.EDQUOT: fsys.ErrNoSpace, syscall.ENOTCONN: fsys.ErrDisconnected,
		syscall.ENOTSUP: fsys.ErrUnsupported, syscall.EXDEV: fsys.ErrUnsupported, syscall.EIO: nil,
	} {
		err := fail(fsys.OpOpen, "/x", &os.PathError{Op: "open", Path: "/x", Err: no})
		var e *fsys.Error
		if !errors.As(err, &e) || e.Kind != want || e.Err != no {
			t.Errorf("%v became %#v, want kind %v", no, err, want)
		}
	}
}

// TestFullDevice gets the error from the system itself.
func TestFullDevice(t *testing.T) {
	h, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skip("no /dev/full on this system")
	}
	defer h.Close()
	err = New().fill(t.Context(), h, strings.NewReader("x"))
	if err := fail(fsys.OpCreate, "/dev/full", err); !errors.Is(err, fsys.ErrNoSpace) {
		t.Fatalf("error %v, want no space", err)
	}
}

// TestPipeDoesNotBlock opens a pipe without a writer, which would wait for one.
func TestPipeDoesNotBlock(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	f := New()
	_, openErr := f.Open(t.Context(), pipe)
	_, replaceErr := f.Replace(t.Context(), pipe, strings.NewReader(""), fsys.Version{})
	for _, err := range []error{openErr, replaceErr} {
		if !errors.Is(err, fsys.ErrUnsupported) {
			t.Errorf("error %v, want not supported", err)
		}
	}
	if _, err := f.List(t.Context(), pipe); !errors.Is(err, fsys.ErrNotExist) {
		t.Errorf("error %v, want no directory", err)
	}
}

// TestRenameCase changes only the case of a name; on a file system that ignores case both names are one entry.
func TestRenameCase(t *testing.T) {
	dir := t.TempDir()
	f := New()
	if err := f.Create(t.Context(), dir+"/name", 0o644, strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	if err := f.Rename(t.Context(), dir+"/name", dir+"/NAME"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "NAME" {
		t.Fatalf("entries %v, %v", entries, err)
	}
}
