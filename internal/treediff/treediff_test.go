package treediff

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

var noon = time.Date(2026, 5, 17, 12, 0, 0, 0, time.UTC)

const root = "/data"

// tree makes a host with files below root, all of the same time. A name that ends with a slash is a folder, and a text
// that begins with "->" the target of a link.
func tree(t *testing.T, files map[string]string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), root, 0o755))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		at, text := path.Join(root, name), files[name]
		if target, link := strings.CutPrefix(text, "->"); link {
			must(t, f.Symlink(t.Context(), target, at))
			continue
		}
		if strings.HasSuffix(name, "/") {
			must(t, f.Mkdir(t.Context(), at, 0o755))
			continue
		}
		must(t, f.Create(t.Context(), at, 0o644, strings.NewReader(text)))
		must(t, f.SetModTime(t.Context(), at, noon))
	}
	return f
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func compared(t *testing.T, left, right fsys.FS) *Comparison {
	t.Helper()
	c := New(Side{Files: left, Root: root}, Side{Files: right, Root: root, Remote: true})
	must(t, c.Read(t.Context()))
	return c
}

var all = []State{Same, Maybe, Different, OnlyLeft, OnlyRight, Unread}

// want checks the entries, each written as its state and, for a difference, its reason.
func want(t *testing.T, c *Comparison, want map[string]string) {
	t.Helper()
	names := map[State]string{Same: "same", Maybe: "maybe", Different: "different", OnlyLeft: "left", OnlyRight: "right", Unread: "unread"}
	whys := map[Why]string{ByKind: " kind", BySize: " size", ByContent: " content", ByLink: " link"}
	got := map[string]string{}
	entries, total := c.Entries(1000, all...)
	for _, e := range entries {
		got[e.Path] = names[e.State] + whys[e.Why]
	}
	if !maps.Equal(got, want) || total != len(want) {
		t.Errorf("got %d: %v\nwant %v", total, got, want)
	}
	var counts [states]int
	open, checked := 0, 0
	for _, e := range entries {
		counts[e.State]++
		if e.open() {
			open++
		}
		if e.Checked {
			checked++
		}
	}
	if s := c.Status(); s.Counts != counts || s.Open != open || s.Checked != checked {
		t.Errorf("status %+v, want %v, %d open, %d checked", s, counts, open, checked)
	}
}

func TestGroups(t *testing.T) {
	left := tree(t, map[string]string{"same": "a", "later": "b", "hidden": "c", "size": "d", "old": "e", "both/": "", "both/deep": "f", "both/kind": "g",
		"gone/": "", "gone/below": "h", "link": "->same", "moved": "->same", "Name": "i"})
	right := tree(t, map[string]string{"same": "a", "later": "b", "hidden": "C", "size": "dd", "new": "e", "both/": "", "both/deep": "f", "both/kind/": "",
		"link": "->same", "moved": "->size", "name": "i"})
	must(t, right.SetModTime(t.Context(), root+"/later", noon.Add(time.Hour)))
	must(t, right.SetModTime(t.Context(), root+"/same", noon.Add(time.Millisecond))) // the other host knows only seconds
	c := compared(t, left, right)
	quick := map[string]string{"same": "same", "later": "maybe", "hidden": "same", "size": "different size", "old": "left", "new": "right",
		"both/deep": "same", "both/kind": "different kind", "gone": "left", "link": "same", "moved": "different link", "Name": "left", "name": "right"}
	want(t, c, quick)

	must(t, c.Check(t.Context()))
	quick["later"], quick["hidden"] = "same", "different content"
	want(t, c, quick)
	if s := c.Status(); s.Open != 0 || s.Checked != 4 || s.Share != 1 {
		t.Errorf("after the check %+v", s)
	}
	if some, total := c.Entries(2, OnlyLeft); total != 3 || len(some) != 2 || some[0].Path != "Name" || some[1].Path != "gone" {
		t.Errorf("the first two of %d: %v", total, some)
	}
}

func TestUnreadIsNeverTheSame(t *testing.T) {
	files := map[string]string{"closed/": "", "closed/a": "a", "secret": "b", "fine": "c", "listed/": "", "listed/x": "d"}
	left, right := tree(t, files), tree(t, files)
	must(t, left.Chmod(t.Context(), root+"/closed", 0))
	must(t, right.Chmod(t.Context(), root+"/secret", 0))
	must(t, right.Chmod(t.Context(), root+"/listed", 0o444))
	c := compared(t, left, right)
	want(t, c, map[string]string{"closed": "unread", "secret": "same", "fine": "same", "listed/x": "unread"})
	must(t, c.Check(t.Context()))
	want(t, c, map[string]string{"closed": "unread", "secret": "unread", "fine": "same", "listed/x": "unread"})
	entries, _ := c.Entries(10, Unread)
	for i, side := range []int{Left, Right, Right} {
		e := entries[i]
		if !errors.Is(e.Errs[side], fsys.ErrPermission) || e.Errs[1-side] != nil {
			t.Errorf("%s: %v", e.Path, e.Errs)
		}
	}

	// What could not be read is tried again.
	must(t, right.Chmod(t.Context(), root+"/secret", 0o644))
	must(t, c.Check(t.Context()))
	want(t, c, map[string]string{"closed": "unread", "secret": "same", "fine": "same", "listed/x": "unread"})
}

// special is a host whose entry "pipe" is one.
type special struct{ fsys.FS }

func (s special) List(ctx context.Context, name string) (fsys.Listing, error) {
	l, err := s.FS.List(ctx, name)
	return pipes{l}, err
}

type pipes struct{ fsys.Listing }

func (p pipes) Next(ctx context.Context) ([]fsys.Info, error) {
	some, err := p.Listing.Next(ctx)
	for i := range some {
		if some[i].Name == "pipe" {
			some[i].Mode = fs.ModeNamedPipe | 0o644
		}
	}
	return some, err
}

func TestPipesAreNeverRead(t *testing.T) {
	files := map[string]string{"pipe": ""}
	c := compared(t, special{tree(t, files)}, special{tree(t, files)})
	must(t, c.Check(t.Context()))
	want(t, c, map[string]string{"pipe": "unread"})
}

func TestFailures(t *testing.T) {
	files := map[string]string{"a/": "", "a/x": "1", "b": "2"}
	cases := []struct {
		name string
		fail func(*memfs.FS)
		kind error
	}{
		{"no folder", func(f *memfs.FS) { must(t, f.Rename(t.Context(), root, "/other")) }, fsys.ErrNotExist},
		{"closed", func(f *memfs.FS) { must(t, f.Chmod(t.Context(), root, 0)) }, fsys.ErrPermission},
		{"lost", func(f *memfs.FS) {
			f.Before = func(_ context.Context, _ fsys.Op, name string) error {
				if name == root+"/a" {
					return fsys.ErrDisconnected
				}
				return nil
			}
		}, fsys.ErrDisconnected},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			right := tree(t, files)
			test.fail(right)
			err := New(Side{Files: tree(t, files), Root: root}, Side{Files: right, Root: root}).Read(t.Context())
			if at := (*Error)(nil); !errors.As(err, &at) || at.Side != Right || !errors.Is(err, test.kind) {
				t.Errorf("error %v", err)
			}
		})
	}
}

func TestStopping(t *testing.T) {
	files := map[string]string{}
	for i := range 3 * batchFiles {
		files[fmt.Sprintf("f%04d", i)] = "text"
	}
	left, right := tree(t, files), tree(t, files)
	c := compared(t, left, right)
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	var opened atomic.Int64
	right.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpOpen && opened.Add(1) == batchFiles+10 {
			stop()
		}
		return nil
	}
	if err := c.Check(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v", err)
	}
	if s := c.Status(); s.Checked != batchFiles || s.Open != 2*batchFiles || s.Counts[Same] != 3*batchFiles {
		t.Errorf("after the stop %+v", s)
	}
	must(t, c.Check(t.Context()))
	if s := c.Status(); s.Open != 0 {
		t.Errorf("after the rest %+v", s)
	}

	ctx, stopReading := context.WithCancel(t.Context())
	defer stopReading()
	right.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpList {
			stopReading()
		}
		return nil
	}
	if err := New(Side{Files: left, Root: root}, Side{Files: right, Root: root}).Read(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("reading: %v", err)
	}
}

func TestLargeTrees(t *testing.T) {
	const width, depth = 300, 200
	left, right := memfs.New(), memfs.New()
	var names []string
	for i := range width {
		names = append(names, fmt.Sprintf("f%d", i))
	}
	for _, f := range []*memfs.FS{left, right} {
		must(t, f.Mkdir(t.Context(), root, 0o755))
		for i := range depth {
			dir := fmt.Sprintf("%s/d%d", root, i)
			must(t, f.Mkdir(t.Context(), dir, 0o755))
			must(t, f.Fill(dir, names))
		}
	}
	must(t, right.Remove(t.Context(), root+"/d7/f7"))
	c := compared(t, left, right)
	if s := c.Status(); s.Counts[OnlyLeft] != 1 || s.Counts[Same]+s.Counts[Maybe] != width*depth-1 {
		t.Errorf("status %+v", s)
	}

	maxEntries = 1000
	defer func() { maxEntries = 1_000_000 }()
	c = New(Side{Files: left, Root: root}, Side{Files: right, Root: root})
	if err := c.Read(t.Context()); !errors.Is(err, ErrTooMany) {
		t.Errorf("error %v", err)
	}
	if _, total := c.Entries(1, all...); total != 1000 {
		t.Errorf("%d entries stay", total)
	}
}
