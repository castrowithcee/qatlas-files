package folder_test

import (
	"archive/zip"
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/archives"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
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
	s.Press("tab")
	s.Choose(1)
	s.Press("ctrl+s")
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

func TestExtracting(t *testing.T) {
	for _, name := range []string{"", "web1"} {
		f := host(t)
		s := start(t, hosts{name: f}, 120, 30, tui.Target{Host: name, Path: "/srv/data"})
		s.Press("down", "X")
		s.Has("Only archives can be extracted")
		s.Press("M", "enter")
		s.WaitFor("> [ ]   app.conf.zip")
		s.Press("X")
		s.WaitFor("> [ ]   app.conf (2)") // app.conf is there already
		s.Press("home", "down", "down", "down", "X")
		s.WaitFor("> [ ]   app.conf (3)")
		found, err := fsys.Entries(t.Context(), f, "/srv/data/app.conf (2)")
		must(t, err)
		if len(found) != 1 || found["app.conf"].Size != 1300 {
			t.Errorf("the folder holds %+v", found)
		}
		s.Press("alt+z", "y")
		s.WaitFor("Done: undo")
		all, err := fsys.Entries(t.Context(), f, "/srv/data")
		must(t, err)
		if _, there := all["app.conf (3)"]; there || all["app.conf (2)"].Name == "" {
			t.Errorf("the folder holds %v", all)
		}
		for name := range all {
			if strings.HasPrefix(name, ".qfiles") {
				t.Errorf("there is still %s", name)
			}
		}
	}
}

func TestExtractingDamaged(t *testing.T) {
	f := host(t)
	must(t, f.Create(t.Context(), "/srv/data/a.zip", 0o644, strings.NewReader("PK\x03\x04")))
	s := start(t, hosts{"": f}, 120, 30, data)
	s.Press("down", "X")
	s.WaitFor("Not complete: extract a.zip.")
	s.Click("Jobs")
	s.Has("/srv/data/a.zip: The archive is damaged.")
	s.Press("esc", "enter")
	s.WaitFor("Could not read this folder: The archive is damaged.")
}

// TestFormatStays keeps the last format when the list changes its view.
func TestFormatStays(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 120, 30, data)
	s.Press("down", "M", "tab")
	s.Choose(2)
	s.Press("ctrl+s")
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

// archived puts an archive with every format into /srv/data of f.
func archived(t *testing.T, f *memfs.FS) []string {
	t.Helper()
	must(t, f.Mkdir(t.Context(), "/srv/pack", 0o755))
	must(t, f.Mkdir(t.Context(), "/srv/pack/docs", 0o755))
	must(t, f.Create(t.Context(), "/srv/pack/docs/guide.txt", 0o644, strings.NewReader("the guide\n")))
	must(t, f.Create(t.Context(), "/srv/pack/readme", 0o644, strings.NewReader("read me\n")))
	names := []string{}
	for _, format := range archives.Formats {
		name := "x." + string(format)
		names = append(names, name)
		work := archives.NewPack(archives.PackSpec{Paths: []string{"/srv/pack/docs", "/srv/pack/readme"}, Dir: "/srv/data", Name: name, Format: format,
			Connect: func(context.Context, string) (fsys.FS, error) { return f, nil }, Journal: &fileops.Journal{}})
		must(t, work.Run(t.Context(), &jobs.Progress{}))
	}
	return names
}

func TestInsideAnArchive(t *testing.T) {
	for _, host1 := range []string{"", "web1"} {
		f := host(t)
		for _, name := range archived(t, f) {
			s := start(t, hosts{host1: f}, 120, 30, tui.Target{Host: host1, Path: "/srv/data/" + name})
			s.Has("> [ ]   " + name) // a path to the file marks it
			s.Press("enter")
			s.WaitFor("docs/")
			s.Has("archive, read-only", "readme", "srv / data / "+name)
			s.Press("enter")
			s.WaitFor("guide.txt")
			s.WaitFor("the guide")
			s.Press("enter")
			s.WaitFor("the guide")
			s.Has("/srv/data/" + name + "/docs/guide.txt")
			s.Press("e")
			s.Has("This does not work in an archive")
			s.Press("ctrl+]", "/")
			s.Type("gui")
			s.Press("enter")
			s.Has("guide.txt")
			s.Press("esc", "u")
			s.WaitFor("> [ ]   docs/")
			s.Press("u")
			s.WaitFor("> [ ]   " + name)
			s.Lacks("read-only  ", "archive, read-only")
			s.Press("b")
			s.WaitFor("docs/")
			s.Has("archive, read-only")
		}
	}
}

func TestNothingChangesInAnArchive(t *testing.T) {
	f := host(t)
	archived(t, f)
	before, err := f.Stat(t.Context(), "/srv/data/x.zip")
	must(t, err)
	s := start(t, hosts{"": f}, 160, 30, tui.Target{Path: "/srv/data/x.zip/"})
	s.WaitFor("docs/")
	s.Press("down")
	for _, key := range []string{"n", "N", "l", "e", "r", "x", "v", "C", "d", "delete", "a", "@", "X", "M", "+"} {
		s.Press("home", "down", "c") // which says something else
		if s.Press(key); !strings.Contains(s.Text(), "This does not work in an archive") {
			t.Errorf("%q gives no reason", key)
		}
	}
	// A selection stays outside as well.
	s.Press("space", "u")
	s.WaitFor("> [ ]   x.zip")
	s.Press("d")
	s.Has("This does not work in an archive")
	s.Press("esc", "D", "enter")
	s.WaitFor("readme")
	s.Press("tab", "home", "down", ">")
	s.Has("This does not work in an archive")
	if now, err := f.Stat(t.Context(), "/srv/data/x.zip"); err != nil || now != before {
		t.Errorf("the archive is now %+v, %v", now, err)
	}
}

func TestCopyingOutOfAnArchive(t *testing.T) {
	f, device := host(t), host(t)
	archived(t, f)
	must(t, device.Create(t.Context(), "/srv/logs/readme", 0o644, strings.NewReader("mine\n")))
	s := start(t, hosts{"web1": f, "": device}, 120, 30, tui.Target{Host: "web1", Path: "/srv/data/x.tar.gz/"})
	s.WaitFor("docs/")
	s.Press("space", "down", "space", "c", "g", "end")
	for range len("web1:/srv/data/x.tar.gz/") {
		s.Press("backspace")
	}
	s.Type("/srv/logs")
	s.Press("enter")
	s.WaitFor("syslog")
	s.Press("v")
	s.WaitFor("readme is there already")
	s.Press("o")
	s.WaitFor("docs/")
	s.WaitFor("Done: copy")
	guide, err := device.Stat(t.Context(), "/srv/logs/docs/guide.txt")
	must(t, err)
	if readme, err := device.Stat(t.Context(), "/srv/logs/readme"); err != nil || readme.Size != 8 || guide.Size != 10 {
		t.Errorf("there is %+v and %+v, %v", guide, readme, err)
	}
	s.Press("alt+z", "y")
	s.WaitFor("Done: undo")
	if _, err := device.Stat(t.Context(), "/srv/logs/docs"); err == nil {
		t.Error("the copy is still there")
	}
}

// packed puts an archive with files of these names at the path at.
func packed(t *testing.T, f *memfs.FS, at string, names ...string) {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, name := range names {
		to, err := w.Create(name)
		must(t, err)
		_, err = to.Write([]byte("x"))
		must(t, err)
	}
	must(t, w.Close())
	must(t, f.Create(t.Context(), at, 0o644, &out))
}

func TestUnsafeEntry(t *testing.T) {
	f := host(t)
	packed(t, f, "/srv/data/a.zip", "../up", "good")
	s := start(t, hosts{"": f}, 120, 30, tui.Target{Path: "/srv/data/a.zip/"})
	s.WaitFor("[ ] ! (..⧵up)")
	s.Has("The archive puts it at a place that is not allowed.")
	s.Press("c")
	s.Has("The archive puts it at a place that is not allowed.")
	s.Press("space", "down", "space", "c", "u", "v")
	s.WaitFor("Not complete: copy")
	if _, err := f.Stat(t.Context(), "/srv/data/good"); err != nil {
		t.Error(err)
	}
}

func TestGoldenInsideAnArchive(t *testing.T) {
	for _, width := range []string{"80-en", "80-de"} {
		f := host(t)
		archived(t, f)
		must(t, f.SetModTime(t.Context(), "/srv/pack/docs", when))
		must(t, f.SetModTime(t.Context(), "/srv/pack/readme", when))
		must(t, f.Remove(t.Context(), "/srv/data/x.zip"))
		work := archives.NewPack(archives.PackSpec{Paths: []string{"/srv/pack/docs", "/srv/pack/readme"}, Dir: "/srv/data", Name: "x.zip", Format: archives.Zip,
			Connect: func(context.Context, string) (fsys.FS, error) { return f, nil }, Journal: &fileops.Journal{}})
		must(t, work.Run(t.Context(), &jobs.Progress{}))
		s := start(t, hosts{"": f}, 80, 24, tui.Target{Path: "/srv/data/x.zip/"})
		if width == "80-de" {
			s.Command("language")
		}
		s.WaitFor("readme")
		s.Golden("inside-" + width)
	}
}
