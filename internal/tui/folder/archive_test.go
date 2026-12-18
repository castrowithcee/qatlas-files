package folder_test

import (
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

func TestMakingAnArchive(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"web1": f}, 120, 30, tui.Target{Host: "web1", Path: "/srv/data"})
	s.Press("down", "M")
	s.Has("Make an archive", "app.conf", "│ .zip")
	s.Press("enter")
	s.WaitFor("> [ ]   app.conf.zip")
	s.Press("home", "down", "M")
	s.Has("app.conf.zip is there already.")
	s.Type("two")
	s.Lacks("is there already")
	s.Press("tab", "right")
	s.Press("f2")
	s.WaitFor("> [ ]   two.tar.gz")

	// The next form begins with the last format, also in another tab, and with the name of the folder for several entries.
	s.Press("home", "space", "down", "space", "M")
	s.Has("data", "│ .tar.gz")
	s.Press("enter")
	s.WaitFor("> [ ]   data.tar.gz")
	s.Lacks("2 selected")
	found, err := fsys.Entries(t.Context(), archive.New(f), "/srv/data/data.tar.gz")
	must(t, err)
	if len(found) != 2 || found["archive"].Name == "" || found["app.conf"].Size != 1300 {
		t.Errorf("the archive holds %+v", found)
	}

	s.Press("alt+z")
	s.Has("data.tar.gz")
	s.Press("y")
	s.WaitFor("Done: undo")
	if _, err := f.Lstat(t.Context(), "/srv/data/data.tar.gz"); err == nil {
		t.Error("the archive is still there")
	}
}

func TestArchiveOfSomethingUnreadable(t *testing.T) {
	f := host(t)
	must(t, f.Chmod(t.Context(), "/srv/data/app.conf", 0))
	s := start(t, hosts{"": f}, 120, 30, data)
	s.Press("down", "M", "enter")
	s.WaitFor("Not complete: pack app.conf into app.conf.zip.")
	s.Click("Jobs")
	s.Has("pack app.conf into app.conf.zip", "There is no archive, because something could not be read.", "/srv/data/app.conf: ")
}

// TestFormatStays keeps the last format when the list changes its view.
func TestFormatStays(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 120, 30, data)
	s.Press("down", "M", "tab", "right", "right", "f2")
	s.WaitFor("> [ ]   app.conf.tar.zst")
	s.Press(".", "home", "M")
	s.Has("│ .tar.zst")
}

func TestGoldenArchive(t *testing.T) {
	for _, width := range []string{"80-en", "80-de"} {
		device := host(t)
		must(t, device.Remove(t.Context(), "/srv/data/logs"))
		s := start(t, hosts{"": device}, 80, 24, data)
		if width == "80-de" {
			s.Command("language")
		}
		s.Press("down", "M")
		s.Golden("archive-" + width)
	}
}
