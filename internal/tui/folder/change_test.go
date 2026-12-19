package folder_test

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

func TestCreating(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"web1": f}, 100, 30, tui.Target{Host: "web1", Path: "/srv/data"})
	s.Press("n")
	s.Lacks("A name is needed.")
	s.Type("app.conf")
	s.Has("This name is taken.")
	s.Press("enter")
	s.Type("/x")
	s.Has("A file with this name stands in the way.")
	for range len("app.conf/x") {
		s.Press("backspace")
	}
	s.Press("enter")
	s.Has("A name is needed.")
	s.Type("notes für.txt")
	s.Press("enter")
	s.Has("> [ ]   notes für.txt")

	s.Press("N")
	s.Type("new/inner")
	s.Press("enter")
	s.Has("web1 / srv / data / new", "> [ ]   inner/")
	s.Press("b")
	s.Has("> [ ]   notes für.txt", "new/")

	s.Press("n")
	s.Type(".rc")
	s.Press("enter")
	s.Has("> [ ]   .rc", "[x] hidden entries")

	s.Press("end", "l")
	s.Type("short")
	s.Press("tab")
	s.Has("report 2026.csv")
	s.Press("enter")
	s.Has("> [ ]   short -> report 2026.csv")
	if r, _ := s.journal.Last(); r.Kind != fileops.Create || r.Host != "web1" || r.Entries[0].State.Link != "report 2026.csv" {
		t.Errorf("got %+v", r)
	}
}

func TestRenaming(t *testing.T) {
	f := host(t)
	must(t, f.Mkdir(t.Context(), "/srv/line\nbreak", 0o755))
	s := start(t, hosts{"": f}, 100, 30, tui.Target{Path: "/srv/data/report 2026.csv"})
	s.Press("r")
	s.Send(tea.KeyPressMsg{Code: tea.KeyLeftShift, Mod: tea.ModShift}) // held for a capital
	s.Send(tea.KeyPressMsg{Code: 's', Text: "s", Mod: tea.ModNumLock})
	s.Type("um")
	s.Press("enter")
	s.Has("> [ ]   sum.csv")
	s.Press("r", "left", "right")
	s.Type("2")
	s.Press("enter")
	s.Has("> [ ]   sum2.csv")
	s.Press("r")
	s.Type("app.conf")
	s.Press("delete", "delete", "delete", "delete")
	s.Has("This name is taken.")
	s.Press("enter")
	s.Has("app.conf_")
	s.Press("esc")
	s.Has("> [ ]   sum2.csv")
	s.Press("r", "enter")
	s.Has("> [ ]   sum2.csv")
	if r, _ := s.journal.Last(); r.From != "/srv/data/sum.csv" || r.Entries[0].Path != "/srv/data/sum2.csv" {
		t.Errorf("got %+v", r)
	}

	s.Press("home", "r")
	s.Type("old")
	s.Press("enter")
	s.Has("> [ ]   old/")

	s = start(t, hosts{"": f}, 100, 30, tui.Target{Path: "/srv"})
	s.Press("down", "r")
	s.Has("line_break")
	s.Type("fixed")
	s.Press("enter")
	s.Has("> [ ]   fixed/")
}

// TestNameTakenMeanwhile lets another program take the name after the prompt looked.
func TestNameTakenMeanwhile(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 100, 30, data)
	s.Press("n")
	s.Type("late")
	must(t, f.Create(t.Context(), "/srv/data/late", 0o644, strings.NewReader("theirs")))
	s.Press("enter")
	s.Has("Nothing changed: the name is taken.", "late ", "6 B")

	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpRename {
			return fsys.ErrPermission
		}
		return nil
	}
	s.Press("r")
	s.Type("x")
	s.Press("enter")
	s.Has("You have no permission for this.")
}

func TestChangeShowsInBothFolders(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 120, 30, data)
	s.Press("down", "space", "D", "n")
	s.Type("both")
	s.Press("enter")
	if n := strings.Count(s.Text(), "both "); n != 2 {
		t.Errorf("%d folders show the new file:\n%s", n, s.Text())
	}
	s.Has("> [ ]   both", "[x]   app.conf", "1 selected")
}

func TestGoldenChange(t *testing.T) {
	device := host(t)
	must(t, device.Remove(t.Context(), "/srv/data/logs"))
	s := start(t, hosts{"": device}, 80, 30, data)
	s.Press("end", "r")
	s.Golden("rename-80-en")
	s.Press("esc")
	s.Command("language")
	s.Press("l")
	s.Type("app.conf")
	s.Golden("link-80-de")
}
