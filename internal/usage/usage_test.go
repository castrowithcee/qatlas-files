package usage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// odd are names that a list in lines would break.
var odd = []string{" space ", "line\nbreak", "fake\n5\t.", "-rf", "quote'\"$(x)`", `back\slash`, "tab\tin"}

// sample makes a real folder with everything that makes counting hard.
func sample(t *testing.T) string {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	root := t.TempDir()
	text := strings.Repeat("x", 100_000)
	write := func(name, text string) { must(t, os.WriteFile(filepath.Join(root, name), []byte(text), 0o600)) }
	for _, dir := range []string{"big", "big/below", "empty", "fake\n5\t.", "fake\n5\t./inner"} {
		must(t, os.Mkdir(filepath.Join(root, dir), 0o700))
	}
	write("big/one", text)
	write("big/below/two", text+text)
	write("fake\n5\t./inner/three", text)
	for _, name := range odd {
		if name != "fake\n5\t." {
			write(name, name)
		}
	}
	must(t, os.Link(filepath.Join(root, "big/one"), filepath.Join(root, "big/again")))
	must(t, os.Symlink("big", filepath.Join(root, "link")))
	hole, err := os.Create(filepath.Join(root, "hole"))
	must(t, err)
	must(t, hole.Truncate(50<<20))
	must(t, hole.Close())
	return root
}

func read(t *testing.T, tree Tree) *Usage {
	t.Helper()
	u := New()
	must(t, u.Read(t.Context(), tree))
	return u
}

// all are the entries by path, folders with a slash behind them.
func all(t *testing.T, u *Usage, name string) map[string]Entry {
	t.Helper()
	f, ok := u.Folder(name)
	if !ok {
		t.Fatalf("no folder %q", name)
	}
	out := map[string]Entry{}
	for _, e := range f.Entries {
		at := path.Join(name, e.Name)
		out[at] = e
		if e.Dir {
			maps.Copy(out, all(t, u, at))
		}
	}
	return out
}

// spy notes the programs a host runs.
type spy struct {
	fsys.FS
	ran *[]string
}

func (s spy) Run(ctx context.Context, c fsys.Command) (int, error) {
	*s.ran = append(*s.ran, c.Args[2])
	return s.FS.Run(ctx, c)
}

// plain hides that du can end names with a zero byte.
type plain struct{ fsys.FS }

func (p plain) Run(ctx context.Context, c fsys.Command) (int, error) {
	if slices.Contains(c.Args, "-0") {
		return 64, nil
	}
	return p.FS.Run(ctx, c)
}

func TestBothWaysAgree(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	root := sample(t)
	var ran []string
	own := read(t, Tree{Files: local.New(), Root: root})
	ways := map[string]*Usage{"du": read(t, Tree{Files: spy{local.New(), &ran}, Root: root, Remote: true}), "du in lines": read(t, Tree{Files: plain{local.New()}, Root: root, Remote: true})}
	if !slices.Equal(ran, []string{"du", "du", "find"}) {
		t.Errorf("the host ran %v", ran)
	}
	want, whole := all(t, own, ""), func(u *Usage) int64 { f, _ := u.Folder(""); return f.Used }
	// The way through the folders may meet either name of a file first.
	one := func(name string) string { return strings.Replace(name, "big/again", "big/one", 1) }
	named := func(in map[string]Entry) map[string]Entry {
		out := map[string]Entry{}
		for name, e := range in {
			e.Name = ""
			out[one(name)] = e
		}
		return out
	}
	for way, u := range ways {
		if got := named(all(t, u, "")); !maps.Equal(got, named(want)) {
			t.Errorf("%s: %+v\nwant %+v", way, got, named(want))
		}
		if whole(u) != whole(own) {
			t.Errorf("%s: %d in all, want %d", way, whole(u), whole(own))
		}
		if s := u.Status(); s.Sizes || s.Unreadable != 0 || s.Space.Total == 0 {
			t.Errorf("%s: status %+v", way, s)
		}
	}
	if sum := whole(own); sum < 400_000 || runtime.GOOS == "linux" && sum > 1<<20 {
		t.Errorf("the sum is %d with a hole and a hard link", sum)
	}
	f, _ := own.Folder("")
	if f.Entries[0].Name != "big" || !slices.IsSortedFunc(f.Entries, func(a, b Entry) int { return int(b.Used - a.Used) }) {
		t.Errorf("not the largest first: %+v", f.Entries)
	}
}

func TestUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may read everything")
	}
	t.Setenv("HOME", t.TempDir())
	root := sample(t)
	closed := filepath.Join(root, "big/below")
	must(t, os.Chmod(closed, 0))
	t.Cleanup(func() { _ = os.Chmod(closed, 0o700) })
	for _, remote := range []bool{false, true} {
		u := read(t, Tree{Files: local.New(), Root: root, Remote: remote})
		got := all(t, u, "")
		if e := got["big/below"]; !e.Dir || !e.Unreadable || !e.Partly || !got["big"].Partly || got["big"].Unreadable || got["empty"].Partly {
			t.Errorf("remote %v: %+v and %+v", remote, e, got["big"])
		}
		if f, _ := u.Folder(""); !f.Partly || u.Status().Unreadable != 1 {
			t.Errorf("remote %v: %+v", remote, u.Status())
		}
		err := New().Read(t.Context(), Tree{Files: local.New(), Root: closed, Remote: remote})
		if !errors.Is(err, fsys.ErrPermission) {
			t.Errorf("remote %v: error %v", remote, err)
		}
	}
}

// TestDuLeavesOutWhatItCannotRead is about the du of macOS.
func TestDuLeavesOutWhatItCannotRead(t *testing.T) {
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/data", 0o755))
	f.Command = func(_ context.Context, c fsys.Command) (int, error) {
		switch {
		case slices.Contains(c.Args, "-0"):
			return 64, nil
		case c.Args[2] == "du":
			_, _ = io.WriteString(c.Stderr, "du: ././top: Permission denied\ndu: ././.big/below: Permission denied\n")
			_, _ = io.WriteString(c.Stdout, "4\t././.big/one\n4\t././.big\n4\t./.\n")
			return 1, nil
		}
		_, _ = io.WriteString(c.Stdout, "r./.\x00u././top\x00r././.big\x00u././.big/below\x00")
		return 0, nil
	}
	u := read(t, Tree{Files: f, Root: "/data", Remote: true})
	got := all(t, u, "")
	if len(got) != 4 || !got["top"].Unreadable || !got[".big/below"].Unreadable || !got[".big"].Partly || got[".big"].Used != 4096 || u.Status().Unreadable != 2 {
		t.Errorf("%+v, %+v", got, u.Status())
	}
}

// grid makes many files of 1 KiB to 100 KiB in memory.
func grid(t *testing.T, dirs, files int) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/data", 0o755))
	for d := range dirs {
		dir := fmt.Sprintf("/data/d%03d", d)
		must(t, f.Mkdir(t.Context(), dir, 0o755))
		for i := range files {
			must(t, f.Create(t.Context(), fmt.Sprintf("%s/f%03d", dir, i), 0o644, strings.NewReader(strings.Repeat("x", 1024*(1+(d+i)%100)))))
		}
	}
	return f
}

func TestManyFilesAreAddedUp(t *testing.T) {
	old := maxNodes
	defer func() { maxNodes = old }()
	f := grid(t, 20, 100)
	want, _ := read(t, Tree{Files: f, Root: "/data"}).Folder("")
	maxNodes = 300
	u := read(t, Tree{Files: f, Root: "/data"})
	got, _ := u.Folder("")
	if got.Used != want.Used || u.nodes > maxNodes || u.nodes != u.root.count() {
		t.Errorf("%d bytes in %d nodes, want %d", got.Used, u.nodes, want.Used)
	}
	if s := u.Status(); s.Entries != 2020 {
		t.Errorf("status %+v", s)
	}
	counted := 0
	for _, e := range got.Entries {
		below, _ := u.Folder(e.Name)
		sum := int64(0)
		for _, e := range below.Entries {
			sum += e.Used
			counted += e.Count
		}
		if sum != e.Used {
			t.Errorf("%s holds %d, its entries %d", e.Name, e.Used, sum)
		}
	}
	if counted != 2000 {
		t.Errorf("%d files, want 2000", counted)
	}
}

func TestSizesOnly(t *testing.T) {
	f := memfs.New()
	f.SizesOnly = true
	must(t, f.Mkdir(t.Context(), "/proc", 0o755))
	must(t, f.Create(t.Context(), "/proc/kcore", 0o644, strings.NewReader("xxxx")))
	must(t, f.Create(t.Context(), "/file", 0o644, strings.NewReader("12345")))
	// A host without programs.
	u := read(t, Tree{Files: f, Root: "/", Remote: true})
	if got, _ := u.Folder(""); got.Used != 5 || !u.Status().Sizes {
		t.Errorf("%+v, %+v", got, u.Status())
	}
}

func TestRemoving(t *testing.T) {
	f := grid(t, 3, 3)
	must(t, f.Chmod(t.Context(), "/data/d001", 0))
	u := read(t, Tree{Files: f, Root: "/data"})
	before, _ := u.Folder("")
	gone, _ := u.Folder("d000")
	u.Remove("d000")
	after, _ := u.Folder("")
	if after.Used != before.Used-gone.Used || len(after.Entries) != 2 || !after.Partly {
		t.Errorf("%+v after %+v", after, before)
	}
	u.Remove("d001")
	u.Remove("none/x")
	u.Remove("")
	if after, _ = u.Folder(""); after.Partly || len(after.Entries) != 1 || u.nodes != u.root.count() {
		t.Errorf("%+v", after)
	}
}

func TestStoppingAndLosing(t *testing.T) {
	f := grid(t, 3, 3)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	f.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/data/d001" {
			stop()
		}
		return nil
	}
	if err := New().Read(ctx, Tree{Files: f, Root: "/data"}); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
	f.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/data/d001" {
			return fsys.ErrDisconnected
		}
		return nil
	}
	if err := New().Read(t.Context(), Tree{Files: f, Root: "/data"}); !errors.Is(err, fsys.ErrDisconnected) {
		t.Errorf("error %v", err)
	}
}

// TestLinesOfDu reads what a du without -0 prints, in pieces of every length.
func TestLinesOfDu(t *testing.T) {
	const printed = "4\t././a\nb\n8\t././c\n7\t./d\n2\t././c/e\n20\t./.\n"
	want := []string{"a\nb 4096", "c\n7\t./d 8192", "c/e 2048", ". 20480"}
	for size := 1; size <= len(printed); size++ {
		var got []string
		r := &records{end: begins, unit: 1024, take: func(name string, used int64) { got = append(got, fmt.Sprint(name, " ", used)) }}
		for piece := range slices.Chunk([]byte(printed), size) {
			_, err := r.Write(piece)
			must(t, err)
		}
		r.flush()
		if !slices.Equal(got, want) {
			t.Fatalf("in pieces of %d: %q", size, got)
		}
	}
	r := &records{end: zeroByte, take: func(string, int64) {}}
	var err error
	for i := 0; i < 100 && err == nil; i++ {
		_, err = r.Write(make1(4096))
	}
	if !errors.Is(err, io.ErrShortBuffer) {
		t.Errorf("an endless name gives %v", err)
	}
}

func make1(n int) []byte { return []byte(strings.Repeat("1", n)) }
