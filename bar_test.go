package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	searchtab "github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// barNames fails unless the action bar of view begins with first and ends with the overview and the help.
func barNames(t *testing.T, s *tuitest.Screen, view string, width int, german bool, first ...string) {
	t.Helper()
	bar := strings.TrimSpace(strings.Split(s.Text(), "\n")[3])
	last := "actions • help"
	if german {
		last = "Aktionen • Hilfe"
	}
	if !strings.HasPrefix(bar, strings.Join(first, " • ")) || !strings.HasSuffix(bar, last) {
		t.Errorf("%s at %d: want %q first and %q last: %q", view, width, first, last, bar)
	}
}

// TestActionBarAtEveryWidth opens every view in a repository.
func TestActionBarAtEveryWidth(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("text\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	file, dir = fsys.ParsePath(file), fsys.ParsePath(dir)
	views := []struct {
		at              tui.Target
		english, german []string
	}{
		{tui.Target{Kind: folder.Kind, Path: file}, []string{"open", "new", "edit", "rename"}, []string{"Öffnen", "Neu", "Bearbeiten", "Umbenennen"}},
		{tui.Target{Kind: viewer.Kind, Path: file}, []string{"edit", "search"}, []string{"Bearbeiten", "Suchen"}},
		{tui.Target{Kind: editor.Kind, Path: file}, []string{"save", "save as"}, []string{"Speichern", "Speichern unter"}},
		{tui.Target{Kind: project.Kind, Path: dir}, []string{"choose", "stage"}, []string{"Auswählen", "Vormerken"}},
		{tui.Target{Kind: project.KindHistory, Path: dir}, nil, nil},
		{tui.Target{Kind: searchtab.Kind, Path: dir}, []string{"open"}, []string{"Öffnen"}},
		{tui.Target{Kind: commands.Kind, Path: dir}, nil, nil},
	}
	for _, width := range []int{60, 80, 120, 160} {
		s, shell := startAll(t, width, 24)
		for _, german := range []bool{false, true} {
			if german {
				s.Command("language")
			}
			for _, v := range views {
				s.Run(shell.Open(v.at, tui.InNewTab))
				s.Send(nil)
				s.Drain()
				first := v.english
				if german {
					first = v.german
				}
				barNames(t, s, string(v.at.Kind), width, german, first...)
				s.Press("ctrl+]")
			}
			for _, a := range areasOfNavigation[1:] {
				s.Command(a.command)
				s.Drain()
				barNames(t, s, a.name, width, german)
				s.Press("esc")
			}
		}
	}
}
