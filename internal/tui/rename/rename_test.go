package rename_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/rename"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func host(t *testing.T, names ...string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/srv", 0o755))
	for _, name := range names {
		if dir, ok := strings.CutSuffix(name, "/"); ok {
			must(t, f.Mkdir(t.Context(), "/srv/"+dir, 0o755))
			continue
		}
		must(t, f.Create(t.Context(), "/srv/"+name, 0o644, strings.NewReader(name)))
		must(t, f.SetModTime(t.Context(), "/srv/"+name, time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)))
	}
	return f
}

type screen struct {
	*tuitest.Screen
	jobs *jobs.Queue
}

// settle waits for the end of every job and what follows on the screen.
func (s screen) settle(t *testing.T) {
	t.Helper()
	testwait.Until(t, 10*time.Second, "the end of the jobs", func() bool {
		return !slices.ContainsFunc(s.jobs.List(), jobs.Status.Active)
	})
	s.Drain()
}

// start opens the folder /srv of web1.
func start(t *testing.T, f *memfs.FS, width int) screen {
	t.Helper()
	connect := func(context.Context, string) (fsys.FS, error) { return f, nil }
	files, journal, queue := tuitest.Store(t, t.TempDir()), &fileops.Journal{}, &jobs.Queue{}
	names := rename.New(rename.Options{Connect: connect, Journal: journal, Jobs: queue})
	return screen{tuitest.New(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Host: "web1", Path: "/srv"}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: journal, Jobs: queue, Rename: names.Open}), names.Area, jobstab.Area(queue)}}), queue}
}

// content is what the file name below /srv holds, "" without one.
func content(t *testing.T, f *memfs.FS, name string) string {
	t.Helper()
	file, err := f.Open(t.Context(), "/srv/"+name)
	if err != nil {
		return ""
	}
	info, err := file.Stat(t.Context())
	must(t, err)
	out := make([]byte, info.Size)
	_, err = file.ReadAt(t.Context(), out, 0)
	must(t, err)
	return string(out)
}

func TestSwapInAList(t *testing.T) {
	f := host(t, "a", "b", "c")
	s := start(t, f, 100)
	s.Press("home", "space", "down", "space", "r")
	s.Has("was a", "1 |a", "2 b")
	s.Press("ctrl+s")
	s.Has("No name is different.")
	s.Press("delete")
	s.Type("b")
	s.Press("ctrl+s")
	s.Has("Line 2: Line 1 has this name as well.")
	s.Press("down", "backspace")
	s.Type("a")
	s.Has("was b")
	s.Press("ctrl+s")
	s.Has("Entries: 2", "a -> b", "b -> a")
	s.Press("esc")
	if content(t, f, "a") != "a" {
		t.Error("a no renamed something")
	}
	s.Press("ctrl+s", "y")
	s.settle(t)
	s.Has("web1 / srv")
	s.Has("0 selected")
	if content(t, f, "a") != "b" || content(t, f, "b") != "a" {
		t.Error("nothing is swapped")
	}
	s.Press("alt+z")
	s.Has("All of them get their old names back.")
	s.Press("y")
	s.settle(t)
	if content(t, f, "a") != "a" || content(t, f, "b") != "b" {
		t.Error("the undo left something")
	}
}

func TestNothingHappensWhileNamesAreWrong(t *testing.T) {
	f := host(t, "a", "b", "line\nbreak", "other")
	s := start(t, f, 100)
	s.Press("home", "space", "down", "space", "down", "space", "r")
	s.Has("3 line_break")
	s.Press("end", "enter", "ctrl+s")
	s.Has("Lines: 4, entries: 3.")
	s.Press("backspace", "backspace", "down", "end", "backspace")
	s.Type("other")
	s.Press("ctrl+s")
	s.Has("Line 1: A name is needed.", "Line 2: This name is taken.")
	s.Press("up")
	s.Type("x")
	s.Press("tab", "ctrl+s")
	s.Has("Line 1: A tab or another control character cannot stand here.")
	s.Press("backspace", "down", "end")
	s.Type("s")
	s.Press("ctrl+s")
	s.Has("Entries: 2", "a -> x", "b -> others")
	s.Press("y")
	s.settle(t)
	s.Has("web1 / srv")
	for name, want := range map[string]string{"x": "a", "others": "b", "line\nbreak": "line\nbreak", "other": "other"} {
		if got := content(t, f, name); got != want {
			t.Errorf("%q holds %q, want %q", name, got, want)
		}
	}
}

// TestSeriesWithAnExpression numbers files with the search of the editor.
func TestSeriesWithAnExpression(t *testing.T) {
	f := host(t, "img 1.jpg", "img 2.jpg")
	s := start(t, f, 100)
	s.Press("home", "space", "down", "space", "r")
	alt := func(key rune) { s.Send(tea.KeyPressMsg{Code: key, Mod: tea.ModAlt}) }
	alt('s')
	alt('e')
	s.Type(`img (\d)`)
	s.Press("tab")
	s.Type("trip-$1")
	alt('y')
	s.Press("esc", "ctrl+s", "y")
	s.settle(t)
	s.Has("web1 / srv")
	if content(t, f, "trip-1.jpg") != "img 1.jpg" || content(t, f, "trip-2.jpg") != "img 2.jpg" {
		t.Errorf("nothing is replaced:\n%s", s.Text())
	}
}

func TestFailureIsTold(t *testing.T) {
	f := host(t, "a", "b", "c")
	s := start(t, f, 100)
	s.Press("home", "space", "down", "space", "down", "space", "r")
	s.Type("1")
	s.Press("down", "home")
	s.Type("2")
	s.Press("down", "home")
	s.Type("3")
	must(t, f.Remove(t.Context(), "/srv/a"))
	must(t, f.Create(t.Context(), "/srv/a", 0o644, strings.NewReader("another one")))
	f.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpRename && name == "/srv/b" {
			return fsys.ErrPermission
		}
		return nil
	}
	s.Press("ctrl+s", "y")
	s.WaitFor("Not everything is renamed")
	s.Has("/srv/a: Something else changed it meanwhile.", "/srv/b: You have no permission for this.", "Renamed: 1", "c -> 3c")
	s.Wait(time.Second)
	s.Press("esc")
	s.WaitFor("]   3c") // the list of the folder, without the dialog
}

func TestGoldenRename(t *testing.T) {
	f := host(t, "x/", "y/", "x/1.log", "x/2.log", "y/1.log")
	for i, name := range []string{"60-en", "120-en", "60-de", "120-de"} {
		s := start(t, f, []int{60, 120}[i%2])
		if i > 1 {
			s.Command("language")
		}
		s.Press("home", "enter", "home", "space", "down", "space", "backspace", "down", "enter", "home", "space", "r")
		s.Press("down", "home")
		s.Type("old-")
		s.Golden("list-" + name)
		s.Press("ctrl+s")
		s.Golden("preview-" + name)
		s.Press("esc", "up", "home")
		s.Type("2.log")
		s.Press("delete", "delete", "delete", "delete", "delete", "down", "home", "delete", "delete", "delete", "delete", "ctrl+s")
		s.Golden("wrong-" + name)
	}
}
