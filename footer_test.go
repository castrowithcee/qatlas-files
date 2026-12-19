package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	searchtab "github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// names fails unless the footer of view names every key.
func names(t *testing.T, s *tuitest.Screen, view string, width int, keys []string) {
	t.Helper()
	lines := strings.Split(s.Text(), "\n")
	footer := " " + strings.Join(lines[len(lines)-2:], "  ") + " "
	for _, key := range keys {
		if !strings.Contains(footer, key) {
			t.Errorf("%s at %d: the footer lacks %q: %q", view, width, key, footer)
		}
	}
}

// TestFooterAtEveryWidth opens every view in a repository: the footer begins with its main actions and always names
// the fixed keys.
func TestFooterAtEveryWidth(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("text\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	file, dir = fsys.ParsePath(file), fsys.ParsePath(dir)
	fixed, typing := []string{" m ", " k ", " ? ", " q "}, []string{" F4 ", " F9 ", " ctrl+c "}
	type view struct {
		at    tui.Target
		main  []string
		fixed []string
	}
	views := []view{
		{tui.Target{Kind: folder.Kind, Path: file}, []string{" n ", " e ", " r ", " c ", " d "}, fixed},
		{tui.Target{Kind: viewer.Kind, Path: file}, []string{" e ", " / "}, fixed},
		{tui.Target{Kind: editor.Kind, Path: file}, []string{" F2 ", " F6 "}, typing},
		{tui.Target{Kind: project.Kind, Path: dir}, []string{" s "}, fixed},
		{tui.Target{Kind: project.KindHistory, Path: dir}, nil, fixed},
		{tui.Target{Kind: searchtab.Kind, Path: dir}, []string{" enter "}, typing},
		{tui.Target{Kind: commands.Kind, Path: dir}, nil, fixed},
	}
	if !local.New().Can(fsys.CanRun) { // nor does git run
		views = slices.DeleteFunc(views, func(v view) bool { return v.at.Kind == project.Kind || v.at.Kind == project.KindHistory })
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
				want := v.fixed
				if width >= 80 {
					want = append(append([]string(nil), v.main...), v.fixed...)
				}
				names(t, s, string(v.at.Kind), width, want)
				s.Press("ctrl+]")
			}
			for _, a := range areasOfNavigation[1:] {
				s.Command(a.command)
				s.Drain()
				names(t, s, a.name, width, fixed)
				s.Press("esc")
			}
		}
	}
}
