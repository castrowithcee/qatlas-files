package folder_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// menuNames are the actions of the open context menu in their order, nil without one.
func (s screen) menuNames() []string {
	var out []string
	at := -1
	for line := range strings.SplitSeq(s.Text(), "\n") {
		if at < 0 {
			if before, _, ok := strings.Cut(line, "╔"); ok {
				at = ansi.StringWidth(before)
			}
			continue
		}
		row, _, _ := strings.Cut(ansi.TruncateLeft(line, at+4, ""), "║")
		if fields := strings.Fields(row); len(fields) > 1 && !strings.HasPrefix(row, "═") {
			out = append(out, strings.Join(fields[1:], " "))
		} else {
			break
		}
	}
	return out
}

func gone(t *testing.T, f *memfs.FS, name string) bool {
	t.Helper()
	_, err := f.Lstat(t.Context(), name)
	return err != nil
}

func TestContextMenuOfAnEntry(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 120, 40, data)
	s.Has("> [ ]   archive/")
	s.RightClick("r locked.txt")
	s.Has("> [ ] r locked.txt")
	want := []string{"open", "edit", "rename", "copy", "delete", "cut", "duplicate", "attributes", "view", "make archive"}
	got := s.menuNames()
	for _, name := range want {
		if !slices.Contains(got, name) {
			t.Errorf("the menu lacks %q: %q", name, got)
		}
	}
	if len(got) == 0 || got[0] != "open" {
		t.Errorf("open is not the first action: %q", got)
	}
	for _, name := range []string{"quit", "help", "new tab", "new", "up", "paste", "extract", "sort", "dual"} {
		if slices.Contains(got, name) {
			t.Errorf("the menu holds %q", name)
		}
	}
	s.Press("d")
	s.WaitFor("Done: delete locked.txt")
	if !gone(t, f, "/srv/data/locked.txt") || gone(t, f, "/srv/data/archive") {
		t.Error("the menu deleted something else")
	}
}

// told starts qfiles with what tells it that folders changed.
func told(t *testing.T, h hosts, width int, at tui.Target) (screen, func()) {
	t.Helper()
	files, journal := tuitest.Store(t, t.TempDir()), &fileops.Journal{}
	opts, shell := optionsFor(h, files, at), (*tui.Shell)(nil)
	first := opts.Areas[0]
	opts.Areas[0] = func(s *tui.Shell) tui.Area { shell = s; return first(s) }
	s := screen{tuitest.New(t, tuitest.Plain, width, 40, opts), files, journal}
	return s, func() {
		s.Run(shell.Tell(tui.FoldersChanged{Below: &fsys.Location{Host: at.Host, Path: at.Path}}))
	}
}

func TestContextMenuOfASelection(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 120, 40, data)
	s.Press("down", "space", "down", "space", "end")
	s.RightClick("app.conf")
	s.Has("> [x]   app.conf", "2 selected")
	got := s.menuNames()
	for _, name := range []string{"open", "edit", "view", "open with"} {
		if slices.Contains(got, name) {
			t.Errorf("the menu of two entries holds %q, which is about one", name)
		}
	}
	s.Press("d")
	s.WaitFor("Done: delete 2 entries")
	if !gone(t, f, "/srv/data/app.conf") || !gone(t, f, "/srv/data/backup.sh") || gone(t, f, "/srv/data/locked.txt") {
		t.Error("the menu deleted something else than the selection")
	}
}

func TestContextMenuBesideASelection(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 120, 40, data)
	s.Press("down", "space", "down", "space")
	s.RightClick("r locked.txt")
	s.Has("> [ ] r locked.txt", "[ ]   app.conf", "0 selected")
	s.Press("d")
	s.WaitFor("Done: delete locked.txt")
	if gone(t, f, "/srv/data/app.conf") || gone(t, f, "/srv/data/backup.sh") {
		t.Error("the menu deleted what was selected before")
	}
}

func TestContextMenuOfTwoFolders(t *testing.T) {
	device, web := host(t), host(t)
	s := sideBySide(t, hosts{"": device, "web1": web}, 120)
	s.RightClick("syslog")
	if got := s.menuNames(); slices.Contains(got, "compare") || !slices.Contains(got, "copy over") {
		t.Errorf("without a selection the folders are compared, not the entry: %q", got)
	}
	s.Press(">")
	s.WaitFor("Done: copy syslog to /srv/data")
	if read(t, device, "/srv/data/syslog") != read(t, web, "/srv/logs/syslog") {
		t.Error("the copy differs")
	}
}

func TestContextMenuInAnArchive(t *testing.T) {
	f := host(t)
	packed(t, f, "/srv/data/a.zip", "readme")
	s := start(t, hosts{"": f}, 120, 40, tui.Target{Path: "/srv/data/a.zip/"})
	s.RightClick("]   readme")
	got := s.menuNames()
	for _, name := range []string{"open", "view", "copy"} {
		if !slices.Contains(got, name) {
			t.Errorf("the menu lacks %q: %q", name, got)
		}
	}
	for _, name := range []string{"edit", "rename", "cut", "delete", "duplicate", "attributes", "make archive", "open with"} {
		if slices.Contains(got, name) {
			t.Errorf("the menu holds %q", name)
		}
	}
	s.Click("c     copy")
	s.Has("copies it into another folder")
}

func TestContextMenuOfAListThatChanges(t *testing.T) {
	add := func(t *testing.T, f *memfs.FS, name string) {
		must(t, f.Create(t.Context(), name, 0o644, strings.NewReader("new")))
	}
	for name, c := range map[string]struct {
		keys   []string
		change func(*testing.T, *memfs.FS)
		// deletes says that the action still runs.
		deletes bool
	}{
		"moved": {change: func(t *testing.T, f *memfs.FS) { add(t, f, "/srv/data/aaa"); add(t, f, "/srv/data/bbb") }, deletes: true},
		"gone":  {change: func(t *testing.T, f *memfs.FS) { must(t, f.Remove(t.Context(), "/srv/data/locked.txt")) }},
		"less selected": {keys: []string{"down", "space", "end", "up", "up", "space"},
			change: func(t *testing.T, f *memfs.FS) { must(t, f.Remove(t.Context(), "/srv/data/app.conf")) }},
	} {
		t.Run(name, func(t *testing.T) {
			f := host(t)
			s, tell := told(t, hosts{"": f}, 120, data)
			s.Press(c.keys...)
			s.RightClick("r locked.txt")
			c.change(t, f)
			tell()
			before, err := fsys.Entries(t.Context(), f, "/srv/data")
			must(t, err)
			s.Press("d")
			if c.deletes {
				s.WaitFor("Done: delete locked.txt")
				delete(before, "locked.txt")
			} else {
				s.Has("has changed. Nothing was done.")
			}
			if s.menuNames() != nil {
				t.Error("the menu stays open")
			}
			after, err := fsys.Entries(t.Context(), f, "/srv/data")
			must(t, err)
			if len(after) != len(before) || after["aaa"].Name != before["aaa"].Name || after["report 2026.csv"].Name == "" {
				t.Errorf("the folder holds %d entries, want %d:\n%s", len(after), len(before), s.Text())
			}
		})
	}
}

func TestWaysToTheContextMenu(t *testing.T) {
	for _, off := range []bool{false, true} {
		files := tuitest.Store(t, t.TempDir())
		if off {
			must(t, files.Appearance.Update(func(a *store.Appearance) error { on := false; a.RightClick = &on; return nil }))
		}
		s := startIn(t, hosts{"": host(t)}, files, 120, 40, data)
		for name, way := range map[string]struct {
			button tea.MouseButton
			mod    tea.KeyMod
			after  time.Duration
			opens  bool
		}{
			"right": {tea.MouseRight, 0, 0, !off}, "shift": {tea.MouseRight, tea.ModShift, 0, false}, "alt": {tea.MouseLeft, tea.ModAlt, 0, true},
			"long": {tea.MouseLeft, 0, kit.HoldTime, true}, "short": {tea.MouseLeft, 0, 0, false},
		} {
			s.Hold("r locked.txt", way.button, way.mod, way.after)
			if got := s.menuNames() != nil; got != way.opens {
				t.Errorf("%s, right click off %v: the menu opens: %v", name, off, got)
			}
			if way.opens {
				s.Has("> [ ] r locked.txt")
				s.Press("esc")
			}
			s.Press("home")
		}
		// What is no entry has no menu.
		for _, text := range []string{"MODIFIED", "this device", "Files", "old.tar", "0 selected"} {
			s.RightClick(text)
			if got := s.menuNames(); got != nil {
				t.Errorf("%q opens a menu: %q", text, got)
			}
		}
		s.HoldAt(6, 25, tea.MouseRight, 0, 0)
		if got := s.menuNames(); got != nil {
			t.Errorf("the free space below the entries opens a menu: %q", got)
		}
		s.Has("> [ ]   archive/")
	}
}

func TestGoldenContextMenu(t *testing.T) {
	f := host(t)
	must(t, f.Remove(t.Context(), "/srv/data/logs")) // a link shows the time it was made at
	s := start(t, hosts{"": f}, 80, 24, data)
	s.Command("language")
	s.Wait(time.Minute)
	s.RightClick("app.conf")
	s.Golden("contextmenu-80-de")
	s.RightClick("Ungesichert")
	if got := s.menuNames(); got != nil {
		t.Errorf("a click beside the menu leaves it open: %q", got)
	}
	s.Has("> [ ]   app.conf")
}
