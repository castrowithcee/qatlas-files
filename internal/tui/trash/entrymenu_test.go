package trash_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

func TestContextMenu(t *testing.T) {
	f := host(t)
	s := start(t, f, 100, srv)
	s.Command("trash")
	s.RightClick("notes.txt")
	if got := s.MenuNames(); !slices.Equal(got, []string{"restore", "delete"}) {
		t.Errorf("the menu holds %q", got)
	}
	s.Press("b")
	s.WaitFor("Done: restore notes.txt")
	if !there(t, f, "/srv/notes.txt") || !there(t, f, bin+"/files/logs.2") {
		t.Error("the menu restored something else")
	}
}

func TestContextMenuOfASelection(t *testing.T) {
	f := host(t)
	s := start(t, f, 100, srv)
	s.Command("trash")
	s.Press("space", "down", "space", "end")
	s.RightClick("notes.txt")
	s.Press("d")
	s.Has("2 entries")
	s.Press("esc")
	s.RightClick("stray")
	s.Lacks("[x]")
	s.Press("d", "y")
	s.WaitFor("Done: delete stray")
	if there(t, f, bin+"/files/stray") || !there(t, f, bin+"/files/notes.txt") || !there(t, f, bin+"/files/logs.2") {
		t.Error("the menu deleted something else")
	}
}

// TestContextMenuOfANameUsedAgain puts another file in the place of the one the menu was opened for.
func TestContextMenuOfANameUsedAgain(t *testing.T) {
	f := host(t)
	s := start(t, f, 100, srv)
	s.Command("trash")
	s.RightClick("notes.txt")
	for name, text := range map[string]string{"/files/notes.txt": "precious", "/info/notes.txt.trashinfo": "[Trash Info]\nPath=/srv/notes.txt\nDeletionDate=2026-06-03T10:00:00\n"} {
		must(t, f.Remove(t.Context(), bin+name))
		must(t, f.Create(t.Context(), bin+name, 0o600, strings.NewReader(text)))
	}
	s.Changed(fsys.Location{Path: bin})
	s.Press("d")
	s.Has("has changed. Nothing was done.")
	s.Lacks("This cannot be undone.")
	if !there(t, f, bin+"/files/notes.txt") {
		t.Error("the other file is gone")
	}
}
