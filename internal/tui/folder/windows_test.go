package folder_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// windowsHost has the drives C: and D: with a few files.
func windowsHost(t *testing.T) *memfs.FS {
	t.Helper()
	f := memfs.New()
	f.Windows = true
	for _, dir := range []string{"/C:", "/C:/Users", "/C:/Users/me", "/D:"} {
		must(t, f.Mkdir(t.Context(), dir, 0o755))
	}
	must(t, f.Create(t.Context(), "/C:/Users/me/notes.txt", 0o644, strings.NewReader("text")))
	must(t, f.Create(t.Context(), "/C:/Users/me/closed.txt", 0o444, strings.NewReader("text")))
	return f
}

func TestDrivesAreFolders(t *testing.T) {
	s := start(t, hosts{"": windowsHost(t)}, 120, 30, tui.Target{Path: "/C:/Users"})
	s.Has("this device / C: / Users", "me/")
	s.Press("u", "u")
	s.Has("> [ ]   C:/", "D:/")
	s.Press("down", "enter")
	s.Has("this device / D:", "This folder is empty.")
}

func TestWhatWindowsLacksSaysSo(t *testing.T) {
	s := start(t, hosts{"": windowsHost(t)}, 120, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.Lacks("rw-", "user")
	s.Has("r closed.txt")
	for _, key := range []string{"a", "@"} {
		s.Press(key)
		s.Has("qfiles cannot do this on Windows yet.")
	}
}

func TestOtherSystemsHaveNoRecycleBin(t *testing.T) {
	testwait.NotOnWindows(t, "the test would reach the Recycle Bin of this device")
	s := start(t, hosts{"": windowsHost(t)}, 120, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.Press("d")
	s.WaitFor("Recycle Bin of Windows yet.")
	s.Press("esc")
}

func TestNamesForWindows(t *testing.T) {
	s := start(t, hosts{"": windowsHost(t)}, 120, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.Press("n")
	for typed, want := range map[string]string{"con": "Windows keeps this name for a device.", "a:b": "On Windows a name must not hold", "a/b.": "must not end with a dot"} {
		s.Type(typed)
		s.Has(want)
		for range typed {
			s.Press("backspace")
		}
	}
	s.Type("fine.txt")
	s.Press("enter")
	s.Has("> [ ]   fine.txt")
}

// TestCapitalReplacesTheName types a letter as the console of Windows sends it: the shift comes first, as a zero.
func TestCapitalReplacesTheName(t *testing.T) {
	term := tuitest.Plain
	term.Windows = true
	s := startAt(t, term, hosts{"": windowsHost(t)}, tuitest.Store(t, t.TempDir()), 120, 30, tui.Target{Path: "/C:/Users/me/notes.txt"})
	s.Press("r")
	s.Send(tea.KeyPressMsg{Code: tea.KeySpace, Mod: tea.ModCtrl})
	s.Type("New")
	s.Press("enter")
	s.Has("> [ ]   New.txt")
}
