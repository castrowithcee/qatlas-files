package folder_test

import (
	"context"
	"io/fs"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

func mode(t *testing.T, f *memfs.FS, name string, want fs.FileMode) {
	t.Helper()
	if info, err := f.Lstat(context.Background(), name); err != nil || info.Mode != want {
		t.Errorf("%s has %v, want %v, %v", name, info.Mode, want, err)
	}
}

// octal types another octal value into the field with the focus.
func (s screen) octal(value string) {
	s.Press("end")
	for range 4 {
		s.Press("backspace")
	}
	s.Type(value)
}

func TestGoldenAttributes(t *testing.T) {
	f := host(t)
	must(t, f.Remove(t.Context(), "/srv/data/logs"))
	s := start(t, hosts{"": f}, 100, 40, data)
	s.Press("down", "space", "down", "space", "a")
	// app.conf has 0644 and backup.sh 0755.
	s.Has("0??", "mixed, stays: execute")
	s.Golden("attributes-files-100-en")
	s.Press("tab", "tab")
	s.octal("06?0")
	s.Golden("attributes-typed-100-en")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of 2 entries")
	mode(t, f, "/srv/data/app.conf", 0o640)
	mode(t, f, "/srv/data/backup.sh", 0o650)
	s.Command("language")
	s.Press("home", "a")
	s.Golden("attributes-folder-100-de")
}

func TestAttributesByBoxes(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 100, 40, data)
	s.Press("down", "a", "tab", "tab", "tab", "right", "right", "space")
	s.Has("0744")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of app.conf")
	mode(t, f, "/srv/data/app.conf", 0o744)
	s.Press("a", "ctrl+s")
	s.Has("Nothing to change.")
	s.Press("a")
	s.Type("nobody-here")
	s.Press("ctrl+s")
	s.Has("The host does not know this name.")
}

func TestGoldenAttributesOfTheContent(t *testing.T) {
	f := host(t)
	must(t, f.Symlink(t.Context(), "/srv/logs", "/srv/data/archive/out"))
	must(t, f.SetModTime(t.Context(), "/srv/data/archive", when))
	must(t, f.Remove(t.Context(), "/srv/data/logs")) // a link shows the time it was made at
	s := start(t, hosts{"": f}, 100, 40, data)
	s.Press("home", "a", "space")
	s.Press("tab", "tab", "tab")
	s.Has("????")
	s.octal("0700")
	for range 5 {
		s.Press("tab")
	}
	s.octal("0600")
	s.Press("ctrl+s")
	s.Has("Change 2 entries?", "Folders: 1, files: 1.")
	s.Golden("attributes-ask-100-en")
	s.Press("y")
	s.WaitFor("Done: permissions of archive")
	mode(t, f, "/srv/data/archive", fs.ModeDir|0o700)
	mode(t, f, "/srv/data/archive/old.tar", 0o600)
	mode(t, f, "/srv/logs", fs.ModeDir|0o755)
}

func TestLinksHaveNoRights(t *testing.T) {
	f := host(t)
	s := start(t, hosts{"": f}, 100, 40, data)
	s.Press("end", "up", "a")
	s.Has("A link has no permissions of its own.")
}
