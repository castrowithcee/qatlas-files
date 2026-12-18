package folder_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// TestViewOptions changes every option once by key and once by click, and finds it again after a restart.
func TestViewOptions(t *testing.T) {
	lines := []struct{ text, before, after string }{
		{"name", "(x)", "(x)"}, {"size", "( )", "(x)"}, {"date", "( )", "(x)"}, {"type", "( )", "(x)"}, {"ascending", "(x)", "(x)"}, {"descending", "( )", "(x)"},
		{"folders first", "[x]", "[ ]"}, {"hidden entries", "[ ]", "[x]"},
		{"Size", "[x]", "[ ]"}, {"Modified", "[x]", "[ ]"}, {"Rights", "[x]", "[ ]"}, {"Owner", "[x]", "[ ]"}, {"Group", "[ ]", "[x]"},
	}
	for _, l := range lines {
		for _, way := range []string{"key", "click"} {
			files, h := tuitest.Store(t, t.TempDir()), hosts{"": host(t)}
			s := startIn(t, h, files, 120, 40, data)
			s.Press("V")
			s.Has(l.before + " " + l.text)
			if way == "click" {
				s.Click(l.before + " " + l.text)
			} else {
				for n := 0; !strings.Contains(s.Text(), ">     "+l.before+" "+l.text) && n < 20; n++ {
					s.Press("down")
				}
				s.Press("enter")
			}
			s.Has("view options", l.after+" "+l.text) // it stays open
			s.Press("esc")
			s.Lacks(") descending")
			again := startIn(t, h, files, 120, 40, data)
			if line(s, 6) != line(again, 6) || line(s, 8) != line(again, 8) {
				t.Errorf("%s by %s is another list after a restart:\n%s\n%s", l.text, way, s.Text(), again.Text())
			}
			again.Press("V")
			again.Has(l.after + " " + l.text)
		}
	}
}

// line leaves the mark out, which the options do not move.
func line(s screen, y int) string {
	return strings.TrimLeft(strings.Split(s.Text(), "\n")[y][:60], "> ")
}

func TestViewOptionsApplyAtOnce(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 120, 40, data)
	s.Press("-", "V")
	s.Click("( ) descending")
	s.Click("( ) size")
	s.Click("[ ] hidden entries")
	s.Click("[x] Owner")
	s.Press("esc")
	s.Has(".env", "sort: size", "descending")
	s.Lacks("OWNER")
	for _, key := range []string{"s", "F", "X"} {
		before := s.Text()
		if s.Press(key); s.Text() != before {
			t.Errorf("%q does something:\n%s", key, s.Text())
		}
	}
	s.Press(".")
	s.Lacks(".env")
}

func TestBackClearsTheFilterThenTheSelection(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 120, 30, data)
	s.Press("/")
	s.Type("app")
	s.Press("enter", "space", "esc")
	s.Has("backup.sh", "1 selected, ")
	s.Press("esc")
	s.Lacks("1 selected, ")
	s.Has("this device / srv / data")
	s.Press("esc")
	s.Has("> [ ]   data/")
}

func TestGoldenViewOptions(t *testing.T) {
	for _, width := range []int{60, 80, 120} {
		s := start(t, hosts{"": host(t)}, width, 30, data)
		s.Press("V")
		s.Golden(fmt.Sprintf("options-%d-en", width))
		s.Press("esc")
		s.Command("language")
		s.Press("V")
		s.Golden(fmt.Sprintf("options-%d-de", width))
	}
}

func TestDuplicating(t *testing.T) {
	for _, where := range []string{"", "web1"} {
		f := host(t)
		s := start(t, hosts{where: f}, 100, 30, tui.Target{Host: where, Path: "/srv/data"})
		again := func(what, marked string) {
			t.Helper()
			s.Press("C")
			s.WaitFor("Done: duplicate " + what)
			s.WaitFor("> [ ]   " + marked)
		}
		s.Press("down")
		again("app.conf", "app (2).conf")
		if read(t, f, "/srv/data/app (2).conf") != read(t, f, "/srv/data/app.conf") {
			t.Error("the copy differs")
		}
		s.Press("home")
		again("archive", "archive (2)/")
		if read(t, f, "/srv/data/archive (2)/old.tar") != read(t, f, "/srv/data/archive/old.tar") {
			t.Error("the copy of the folder differs")
		}
		for !strings.Contains(s.Text(), "> [ ]   logs") {
			s.Press("down")
		}
		again("logs", "logs (2) -> /srv/logs")

		// Several at once are one step back.
		s.Press("home", "space", "down", "down", "down", "space")
		s.Press("C")
		s.WaitFor("Done: duplicate 2 entries")
		s.Lacks("[x]   ")
		last, _ := s.journal.Last()
		if last.Kind != fileops.Copy || last.Host != where || len(last.Entries) < 2 {
			t.Errorf("got %+v", last)
		}
		s.Press("alt+z")
		s.WaitFor("Undo")
		s.Wait(1e9)
		s.Press("y")
		s.WaitFor("Done: ")
		for _, e := range last.Entries {
			for {
				if _, err := f.Lstat(t.Context(), e.Path); err != nil {
					break
				}
				s.Receive()
			}
		}
		if _, err := f.Lstat(t.Context(), "/srv/data/app.conf"); err != nil {
			t.Error(err)
		}
	}
}

// TestDuplicatingInSeveralFolders keeps every copy beside its entry.
func TestDuplicatingInSeveralFolders(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 100, 30, data)
	s.Press("down", "space", "home", "enter", "space", "C")
	s.WaitFor("Done: duplicate 2 entries")
	s.WaitFor("> [ ]   old (2).tar")
	if _, err := f.Lstat(t.Context(), "/srv/data/app (2).conf"); err != nil {
		t.Error(err)
	}
}

func TestEditOpensAFileAndNoFolder(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 100, 30, data)
	s.Press("e")
	s.Has("No file is marked.", "this device / srv / data")
	s.Press("down", "e")
	s.Has("this device /srv/data/app.conf", "line 1, column 1")
}
