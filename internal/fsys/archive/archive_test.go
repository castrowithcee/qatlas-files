package archive_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"strings"
	"sync"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

// host is a host in memory with one archive.
type host struct {
	testing.TB
	mem   *memfs.FS
	files *archive.FS
	path  string
	// read counts the bytes read from the host.
	read int
}

func newHost(t testing.TB, name string, data []byte) *host {
	t.Helper()
	h := &host{TB: t, mem: memfs.New(), path: memfs.HomeDir + "/" + name}
	h.files = archive.New(&counting{FS: h.mem, read: &h.read})
	must(t, h.mem.Create(t.Context(), h.path, 0o644, bytes.NewReader(data)))
	return h
}

type counting struct {
	fsys.FS
	read *int
}

type countingFile struct {
	fsys.File
	read *int
}

func (c *counting) Open(ctx context.Context, name string) (fsys.File, error) {
	f, err := c.FS.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	return countingFile{f, c.read}, nil
}

func (c countingFile) ReadAt(ctx context.Context, p []byte, off int64) (int, error) {
	n, err := c.File.ReadAt(ctx, p, off)
	*c.read += n
	return n, err
}

func (h *host) content(name string) (string, error) {
	f, err := h.files.Open(h.Context(), h.path+name)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat(h.Context())
	must(h, err)
	data, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(h.Context(), f), 0, info.Size))
	return string(data), err
}

func (h *host) holds(name, want string) {
	h.Helper()
	if got, err := h.content(name); err != nil || got != want {
		h.Errorf("%s holds %.40q, %v, want %.40q", name, got, err, want)
	}
}

// tree describes everything below dir.
func (h *host) tree(dir string) map[string]string {
	h.Helper()
	out := map[string]string{}
	entries, err := fsys.Entries(h.Context(), h.files, h.path+dir)
	must(h, err)
	for name, info := range entries {
		alone, err := h.files.Lstat(h.Context(), h.path+dir+"/"+name)
		must(h, err)
		if alone != info {
			h.Errorf("the list says %+v, Lstat %+v", info, alone)
		}
		at := dir + "/" + name
		switch {
		case info.Mode.IsDir():
			out[at] = "folder"
			for k, v := range h.tree(at) {
				out[k] = v
			}
		case info.Mode.Type() == fs.ModeSymlink:
			out[at] = "-> " + info.Link
		case info.Mode.Type() == fs.ModeIrregular:
			out[at] = "unsafe"
			_, err := h.files.Open(h.Context(), h.path+at)
			h.is(err, archive.ErrUnsafe)
		default:
			content, err := h.content(at)
			must(h, err)
			out[at] = content
		}
	}
	return out
}

func (h *host) is(err error, want ...error) {
	h.Helper()
	var e *fsys.Error
	for _, w := range want {
		if !errors.Is(err, w) || !errors.As(err, &e) {
			h.Errorf("error %v (%T), want an *fsys.Error that is %q", err, err, w)
		}
	}
}

func (h *host) want(want map[string]string) {
	h.Helper()
	got := h.tree("")
	if fmt.Sprint(got) != fmt.Sprint(want) {
		h.Errorf("the archive holds\n%v, want\n%v", got, want)
	}
}

// TestContract proves that paths outside of archives work as without this package.
func TestContract(t *testing.T) {
	fsystest.Run(t, func(*testing.T) fsystest.Target {
		f := memfs.New()
		f.Lacks = map[fsys.Capability]bool{fsys.CanRun: true}
		return fsystest.Target{FS: archive.New(f), Dir: memfs.HomeDir, Link: f.Link, Inode: f.Inode, SetFree: f.SetFree}
	})
}

func TestFormats(t *testing.T) {
	for ending, pack := range formats {
		// The name of the file must not matter.
		for _, name := range []string{"a" + ending, "data"} {
			t.Run(name+ending, func(t *testing.T) {
				h := newHost(t, name, pack(t,
					entry{name: "./docs/"}, entry{name: "docs/a.txt", content: "first"}, entry{name: "no/folder/entry", content: "deep"},
					entry{name: "docs/a.txt", content: "second"}, entry{name: "link", link: "docs/a.txt"}, entry{name: "up", link: "no/../docs"},
					entry{name: "out", link: "../../x"}, entry{name: "abs", link: "/etc/passwd"}, entry{name: "loop", link: "loop"},
					entry{name: "bad\xff", content: "1"}, entry{name: "bad\xfe", content: "2"},
					entry{name: "last"},
				))
				must(t, h.mem.Create(t.Context(), memfs.HomeDir+"/x", 0o644, strings.NewReader("outside")))
				h.want(map[string]string{
					"/docs": "folder", "/docs/a.txt": "second", "/no": "folder", "/no/folder": "folder", "/no/folder/entry": "deep",
					"/link": "-> docs/a.txt", "/up": "-> no/../docs", "/out": "-> ../../x", "/abs": "-> /etc/passwd", "/loop": "-> loop",
					"/bad\xff": "1", "/bad\xfe": "2", "/last": "",
				})
				h.holds("/link", "second")
				h.holds("/up/a.txt", "second")
				for _, name := range []string{"/out", "/abs", "/loop", "/none", "/docs/a.txt/x", "/../x", "/docs/../../x"} {
					_, err := h.files.Stat(t.Context(), h.path+name)
					h.is(err, fsys.ErrNotExist)
					_, err = h.files.Open(t.Context(), h.path+name)
					h.is(err, fsys.ErrNotExist)
				}
				_, err := h.files.Open(t.Context(), h.path+"/docs")
				h.is(err, fsys.ErrUnsupported)
				_, err = h.files.List(t.Context(), h.path+"/last")
				h.is(err, fsys.ErrNotExist)
			})
		}
	}
}

// TestJumps reads an entry that is too large to be kept in no order.
func TestJumps(t *testing.T) {
	part := make([]byte, 1<<20+7)
	random := rand.New(rand.NewPCG(1, 2))
	for i := range part {
		part[i] = byte(random.IntN(4))
	}
	large := bytes.Repeat(part, 17)
	for _, ending := range []string{".zip", ".tar", ".tar.gz", ".tar.zst"} {
		h := newHost(t, "a"+ending, formats[ending](t, entry{name: "first"}, entry{name: "large", content: string(large)}))
		h.jumps(large)
	}
}

func (h *host) jumps(want []byte) {
	h.Helper()
	f, err := h.files.Open(h.Context(), h.path+"/large")
	must(h, err)
	defer f.Close()
	for _, off := range []int{5 << 20, 5<<20 + 1000, 16 << 20, 3, len(want) - 10} {
		p := make([]byte, 1000)
		n, err := f.ReadAt(h.Context(), p, int64(off))
		if rest := len(want) - off; n != min(len(p), rest) || rest < len(p) && err != io.EOF || rest >= len(p) && err != nil {
			h.Errorf("ReadAt %d = %d, %v", off, n, err)
		}
		if !bytes.Equal(p[:n], want[off:off+n]) {
			h.Errorf("ReadAt %d returned other bytes", off)
		}
	}
}

func TestInfo(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, pack(t, entry{name: "dir/"}, entry{name: "dir/file", content: "12345"}))
			archiveItself, err := h.files.Stat(t.Context(), h.path)
			must(t, err)
			if !archiveItself.Mode.IsRegular() {
				t.Errorf("the archive is %v", archiveItself.Mode)
			}
			top, err := h.files.Stat(t.Context(), h.path+"/")
			must(t, err)
			if !top.Mode.IsDir() || top.Name != "a"+ending {
				t.Errorf("the top folder is %+v", top)
			}
			dir, err := h.files.Stat(t.Context(), h.path+"/dir")
			must(t, err)
			if dir.Mode != fs.ModeDir|0o750 {
				t.Errorf("the folder is %+v", dir)
			}
			info, err := h.files.Stat(t.Context(), h.path+"/dir/file")
			must(t, err)
			want := fsys.Info{Name: "file", Size: 5, Mode: 0o640, ModTime: info.ModTime, UID: 7, GID: 8, User: "ann", Group: "staff"}
			if ending == ".zip" {
				want.UID, want.GID, want.User, want.Group = memfs.UID, memfs.GID, "user", "user"
			}
			if info != want || !info.ModTime.Equal(changed) {
				t.Errorf("the file is %+v, want %+v of %v", info, want, changed)
			}
		})
	}
}

func TestEmpty(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) { newHost(t, "a"+ending, pack(t)).want(map[string]string{}) })
	}
}

// TestNoArchive gives the errors of the host for files that only look a little like an archive.
func TestNoArchive(t *testing.T) {
	for name, data := range map[string][]byte{
		"text": []byte("hello"), "empty": nil, "log.gz": gzipped(t, []byte("a log")), "log.zst": zstded(t, []byte("a log")),
		"zeros": make([]byte, 4096), "cut": {0x1f, 0x8b},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHost(t, name, data)
			_, err := h.files.List(t.Context(), h.path)
			h.is(err, fsys.ErrNotExist)
			_, err = h.files.Stat(t.Context(), h.path+"/x")
			h.is(err, fsys.ErrNotExist)
			h.is(h.files.Mkdir(t.Context(), h.path+"/x", 0o755), fsys.ErrNotExist)
		})
	}
}

func TestUnsafeNames(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, pack(t,
				entry{name: "../up", content: "1"}, entry{name: "/etc/passwd", content: "2"}, entry{name: "a/../../up", content: "3"},
				entry{name: "/etc/passwd", content: "4"}, entry{name: `..\up`, content: "fine"}, entry{name: ".."},
				entry{name: "to", link: "/etc"}, entry{name: "to/passwd", content: "5"}, entry{name: "to", content: "6"},
			))
			h.want(map[string]string{
				`/..\up`: "fine", `/(..\up)`: "unsafe", `/\etc\passwd`: "unsafe", `/a\..\..\up`: "unsafe", `/\etc\passwd (4)`: "unsafe",
				"/(..)": "unsafe", "/to": "folder", "/to/passwd": "5", "/to (6)": "unsafe", "/to (7)": "unsafe",
			})
		})
	}
}

func TestHardLinks(t *testing.T) {
	for _, ending := range []string{".tar", ".tar.gz"} {
		h := newHost(t, "a"+ending, formats[ending](t, entry{name: "one", content: "same"}, entry{name: "two", hard: "one"},
			entry{name: "one", content: "new"}, entry{name: "none", hard: "../one"}, entry{name: "self", hard: "self"}))
		h.want(map[string]string{"/one": "new", "/two": "same", "/none": "unsafe", "/self": "unsafe"})
	}
}

// TestEntries gives folders first, then the rest as it is in the archive.
func TestEntries(t *testing.T) {
	for ending, make := range formats {
		entries := []entry{{name: "z", content: "1"}, {name: "d/", content: ""}, {name: "d/y", content: "2"}, {name: "c/x", content: "3"}, {name: "../up", content: "4"}, {name: "l", link: "z"}, {name: "z", content: "5"}}
		want := "c+ d d/y c/x (..\\up)! l z*"
		if ending != ".zip" {
			entries = append(entries, entry{name: "h", hard: "d/y"})
			want = "c+ d d/y h=d/y c/x (..\\up)! l z*"
		}
		h := newHost(t, "a"+ending, make(t, entries...))
		found, err := h.files.Entries(t.Context(), h.path)
		must(t, err)
		var got []string
		for _, e := range found {
			for sign, is := range map[string]bool{"+": e.Implied, "*": e.Odd, "!": errors.Is(e.Err, archive.ErrUnsafe), "=" + e.Same: e.Same != ""} {
				if is {
					e.Name += sign
				}
			}
			got = append(got, e.Name)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s: %q, want %q", ending, got, want)
		}
	}
}

func TestStem(t *testing.T) {
	for name, want := range map[string]string{"a.zip": "a", "a.b.TAR.GZ": "a.b", "a.tgz": "a", "a.tar.zst": "a", "a.gz": "", ".zip": "", "zip": ""} {
		if got, ok := archive.Stem(name); ok != (want != "") || ok && got != want {
			t.Errorf("%s: %q, %v", name, got, ok)
		}
	}
}

// TestStored has entries without compression, whose content is read from the archive directly or checked.
func TestStored(t *testing.T) {
	data := zipOf(t, zip.Store, entry{name: "a", content: "content"})
	newHost(t, "a.zip", data).holds("/a", "content")
	newHost(t, "a.zip", append([]byte("#!/bin/sh\n"), data...)).holds("/a", "content")
}

func TestSpecialFiles(t *testing.T) {
	var out bytes.Buffer
	w := tar.NewWriter(&out)
	must(t, w.WriteHeader(&tar.Header{Typeflag: tar.TypeXGlobalHeader, PAXRecords: map[string]string{"comment": "a commit"}}))
	must(t, w.WriteHeader(&tar.Header{Name: "fifo", Typeflag: tar.TypeFifo, Mode: 0o4600}))
	must(t, w.Close())
	h := newHost(t, "a.tar", out.Bytes())
	entries, err := fsys.Entries(t.Context(), h.files, h.path)
	must(t, err)
	if len(entries) != 1 || entries["fifo"].Mode != fs.ModeNamedPipe|fs.ModeSetuid|0o600 {
		t.Errorf("entries %+v", entries)
	}
	_, err = h.files.Open(t.Context(), h.path+"/fifo")
	h.is(err, fsys.ErrUnsupported)
}

func TestNoChanges(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, pack(t, entry{name: "dir/file", content: "x"}))
			ctx, in, out := t.Context(), h.path+"/dir/file", memfs.HomeDir+"/new"
			must(t, h.mem.Create(ctx, memfs.HomeDir+"/old", 0o644, strings.NewReader("")))
			_, replace := h.files.Replace(ctx, in, strings.NewReader("y"), fsys.Version{})
			_, space := h.files.Space(ctx, in)
			h.mem.Command = func(_ context.Context, c fsys.Command) (int, error) {
				return 0, &fsys.Error{Op: fsys.OpRun, Path: c.Dir, Kind: fsys.ErrNotExist}
			}
			_, run := h.files.Run(ctx, fsys.Command{Args: []string{"ls"}, Dir: h.path + "/dir"})
			_, top := h.files.Run(ctx, fsys.Command{Args: []string{"ls"}, Dir: h.path})
			for name, err := range map[string]error{
				"Create": h.files.Create(ctx, h.path+"/new", 0o644, strings.NewReader("")), "Replace": replace, "Space": space,
				"Rename": h.files.Rename(ctx, in, out), "Rename into": h.files.Rename(ctx, memfs.HomeDir+"/old", h.path+"/old"),
				"RenameOver": h.files.RenameOver(ctx, in, out), "Remove": h.files.Remove(ctx, in), "Mkdir": h.files.Mkdir(ctx, h.path+"/new", 0o755),
				"Symlink": h.files.Symlink(ctx, "x", h.path+"/new"), "Chmod": h.files.Chmod(ctx, in, 0o600), "Chown": h.files.Chown(ctx, in, 1, 1),
				"SetModTime": h.files.SetModTime(ctx, in, changed), "Run": run, "Run at the top": top,
			} {
				if !errors.Is(err, fsys.ErrUnsupported) {
					t.Errorf("%s: error %v", name, err)
				}
			}
			h.want(map[string]string{"/dir": "folder", "/dir/file": "x"})
		})
	}
}

// TestReplaced reads the archive again only after a change, and an open entry stays as it was.
func TestReplaced(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, pack(t, entry{name: "old", content: "1"}))
			h.want(map[string]string{"/old": "1"})
			must(t, h.mem.Remove(t.Context(), h.path))
			_, err := h.files.Stat(t.Context(), h.path+"/old")
			h.is(err, fsys.ErrNotExist)
			must(t, h.mem.Create(t.Context(), h.path, 0o644, bytes.NewReader(pack(t, entry{name: "new", content: "2"}))))
			h.want(map[string]string{"/new": "2"})
			must(t, h.mem.Remove(t.Context(), h.path))
			must(t, h.mem.Mkdir(t.Context(), h.path, 0o755))
			must(t, h.mem.Mkdir(t.Context(), h.path+"/real", 0o755))
			h.want(map[string]string{"/real": "folder"})
		})
	}
}

// TestRights asks the host for the archive at every call, also when its directory is known.
func TestRights(t *testing.T) {
	h := newHost(t, "a.tar.gz", formats[".tar.gz"](t, entry{name: "a", content: "1"}))
	h.want(map[string]string{"/a": "1"})
	must(t, h.mem.Chmod(t.Context(), h.path, 0))
	_, err := h.files.List(t.Context(), h.path)
	h.is(err, fsys.ErrPermission)
	_, err = h.files.Open(t.Context(), h.path+"/a")
	h.is(err, fsys.ErrPermission)
}

// TestTraffic counts what goes over the connection.
func TestTraffic(t *testing.T) {
	var entries []entry
	random := rand.New(rand.NewPCG(1, 2))
	for i := range 20 {
		data := make([]byte, 1<<20)
		for j := range data {
			data[j] = byte(random.Uint32())
		}
		entries = append(entries, entry{name: fmt.Sprintf("%02d", i), content: string(data)})
	}
	for ending, limit := range map[string]int{".zip": 3 << 20, ".tar": 3 << 20, ".tar.gz": 43 << 20, ".tar.zst": 43 << 20} {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, formats[ending](t, entries...))
			h.holds("/07", entries[7].content)
			if h.read > limit {
				t.Errorf("read %d bytes for one entry", h.read)
			}
			// Reading all entries in order goes through the archive once more, not once for each of them.
			h.read = 0
			for _, e := range entries {
				h.holds("/"+e.name, e.content)
			}
			if h.read > 45<<20 {
				t.Errorf("read %d bytes for all entries", h.read)
			}
		})
	}
}

func TestProgressAndCancel(t *testing.T) {
	random := make([]byte, 8<<20)
	for i := range random {
		random[i] = byte(rand.Uint32())
	}
	for _, ending := range []string{".tar.gz", ".tar.zst"} {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, formats[ending](t, entry{name: "a", content: string(random)}, entry{name: "b"}))
			ctx, cancel := context.WithCancel(t.Context())
			steps := 0
			_, err := h.files.List(archive.WithProgress(ctx, func(done, total int64) {
				if steps++; done > total/2 {
					cancel()
				}
			}), h.path)
			h.is(err, context.Canceled)
			if steps < 2 {
				t.Errorf("%d reports of progress", steps)
			}
			h.want(map[string]string{"/a": string(random), "/b": ""})

			f, err := h.files.Open(t.Context(), h.path+"/b")
			must(t, err)
			defer f.Close()
			ctx, cancel = context.WithCancel(t.Context())
			cancel()
			_, err = f.ReadAt(ctx, make([]byte, 1), 0)
			h.is(err, context.Canceled)
		})
	}
}

func TestLostConnection(t *testing.T) {
	for ending, pack := range formats {
		t.Run(ending, func(t *testing.T) {
			h := newHost(t, "a"+ending, pack(t, entry{name: "a", content: "1"}))
			h.mem.Before = func(_ context.Context, op fsys.Op, _ string) error {
				if op == fsys.OpRead {
					return fsys.ErrDisconnected
				}
				return nil
			}
			_, err := h.files.List(t.Context(), h.path)
			h.is(err, fsys.ErrDisconnected)
			if errors.Is(err, archive.ErrDamaged) {
				t.Errorf("error %v blames the archive", err)
			}
		})
	}
}

// TestTogether reads entries of one archive at the same time, which share its directory and its stream.
func TestTogether(t *testing.T) {
	var entries []entry
	for i := range 12 {
		entries = append(entries, entry{name: fmt.Sprintf("dir/%d", i), content: strings.Repeat(fmt.Sprint(i), 1000*i)}, entry{name: fmt.Sprintf("link%d", i), link: "dir/1"})
	}
	for _, ending := range []string{".zip", ".tar", ".tar.gz", ".tar.zst"} {
		h := newHost(t, "a"+ending, formats[ending](t, entries...))
		h.files = archive.New(h.mem) // the count of bytes is for one reader
		var readers sync.WaitGroup
		for i := range 4 {
			readers.Go(func() {
				for j := range 12 {
					k := (j*(2*i+1) + i) % 12
					if got, err := h.content(fmt.Sprintf("/dir/%d", k)); err != nil || got != entries[2*k].content {
						t.Errorf("%s: entry %d holds %.20q, %v", ending, k, got, err)
					}
				}
				if infos, err := fsys.Entries(t.Context(), h.files, h.path); err != nil || infos["link3"].Link != "dir/1" {
					t.Errorf("%s: %v, %v", ending, infos["link3"], err)
				}
			})
		}
		readers.Wait()
	}
}

// TestLinksNotReadAhead opens a zip archive without reading the targets of all its links, each a jump for a distant host.
func TestLinksNotReadAhead(t *testing.T) {
	random := rand.New(rand.NewPCG(3, 4))
	data := make([]byte, 256<<10)
	for i := range data {
		data[i] = byte(random.Uint32())
	}
	var entries []entry
	for i := range 20 {
		entries = append(entries, entry{name: fmt.Sprintf("%02d", i), content: string(data)}, entry{name: fmt.Sprintf("link%02d", i), link: "00"})
	}
	h := newHost(t, "a.zip", formats[".zip"](t, entries...))
	_, err := h.files.Stat(t.Context(), h.path+"/00")
	must(t, err)
	if h.read > 256<<10 {
		t.Errorf("read %d bytes", h.read)
	}
}
