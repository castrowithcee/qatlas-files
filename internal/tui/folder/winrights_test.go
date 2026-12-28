package folder_test

import (
	"context"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

func TestWindowsShowsOwnerAndRights(t *testing.T) {
	s := start(t, hosts{"": windowsHost(t)}, 140, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.WaitFor(`HOST\user`)
	s.Has("--- full", "R-- ")
}

func TestWindowsDetailsListTheAccess(t *testing.T) {
	s := start(t, hosts{"": windowsHost(t)}, 160, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.WaitFor(`HOST\user`)
	s.Has("Inherits", "allow NT AUTHORITY\\SYSTEM: full, inherited", "Attributes")
}

func TestUndoNamesTheChangeOfRights(t *testing.T) {
	f := windowsHost(t)
	s := start(t, hosts{"": f}, 140, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	change := fileops.NewSecurityChange(fileops.SecuritySpec{Paths: []string{"/C:/Users/me/notes.txt"}, Journal: s.journal,
		Connect: func(context.Context, string) (fsys.FS, error) { return f, nil }, Change: winacl.Change{Set: fsys.HiddenEntry}})
	must(t, change.Run(t.Context(), &jobs.Progress{}))
	s.Command("undo")
	s.Has("Undo the last operation: change rights of", "The rights, owner and attributes go back as they were.")
	s.Press("esc")
	s.Command("language")
	s.Command("undo")
	s.Has("Letzte Operation rückgängig machen: Ändern der Rechte von", "Rechte, Besitzer und Attribute kommen zurück")
}

func TestReloadReadsTheRightsAgain(t *testing.T) {
	f := windowsHost(t)
	s := start(t, hosts{"": f}, 140, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.WaitFor("--- full")
	change := fileops.NewSecurityChange(fileops.SecuritySpec{Paths: []string{"/C:/Users/me/notes.txt"}, Journal: &fileops.Journal{},
		Connect: func(context.Context, string) (fsys.FS, error) { return f, nil }, Change: winacl.Change{Set: fsys.SystemEntry}})
	must(t, change.Run(t.Context(), &jobs.Progress{}))
	s.Command("reload folder")
	s.WaitFor("--S full")
}
