package project_test

import (
	"path/filepath"
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
)

func menuHas(t *testing.T, got []string, with, without []string) {
	t.Helper()
	for _, name := range with {
		if !slices.Contains(got, name) {
			t.Errorf("the menu lacks %q: %q", name, got)
		}
	}
	for _, name := range without {
		if slices.Contains(got, name) {
			t.Errorf("the menu holds %q: %q", name, got)
		}
	}
}

func TestContextMenu(t *testing.T) {
	root := shop(t)
	s := start(t, root, 120, 30, project.Kind)
	s.RightClick("staged: 1")
	if got := s.MenuNames(); got != nil {
		t.Errorf("a heading has the menu %q", got)
	}
	s.RightClick("notes.md")
	menuHas(t, s.MenuNames(), []string{"compare", "stage", "discard"}, []string{"open", "unstage"}) // the file is gone
	s.Press("esc")
	s.RightClick("todo.txt")
	menuHas(t, s.MenuNames(), []string{"compare", "stage", "discard", "open", "run"}, []string{"commit", "push", "branches", "history", "reload", "unstage"})
	s.Press("s")
	if got := staged(t, root); !slices.Equal(got, []string{"todo.txt"}) {
		t.Errorf("staged is %q", got)
	}
	s.RightClick("todo.txt")
	menuHas(t, s.MenuNames(), []string{"unstage"}, []string{"stage", "discard"})
	s.Press("s")
	if got := staged(t, root); len(got) > 0 {
		t.Errorf("staged is %q", got)
	}
}

func TestContextMenuOfASelection(t *testing.T) {
	root := shop(t)
	s := start(t, root, 120, 30, project.Kind)
	pick := func() {
		mark(t, s, "todo.txt")
		s.Press("space")
		mark(t, s, "notes.md")
		s.Press("space")
	}
	pick()
	s.RightClick("main.go")
	s.Lacks("[x]")
	s.Press("s")
	if got := staged(t, root); !slices.Equal(got, []string{"main.go"}) {
		t.Errorf("staged is %q", got)
	}
	pick()
	s.RightClick("todo.txt")
	menuHas(t, s.MenuNames(), []string{"stage", "discard"}, []string{"open", "compare", "run"})
	s.Press("s")
	if got := staged(t, root); !slices.Equal(got, []string{"main.go", "notes.md", "todo.txt"}) {
		t.Errorf("staged is %q", got)
	}
}

// TestContextMenuOfChangesThatChange changes the repositories while the menu is open.
func TestContextMenuOfChangesThatChange(t *testing.T) {
	const refused = "has changed. Nothing was done."
	root := shop(t)
	tool := filepath.Join(root, "tool")
	write(t, tool, map[string]string{"same.txt": "tool"})
	s := start(t, root, 120, 40, project.Kind)
	changed := func() { s.Changed(fsys.Location{Path: root}) }

	s.RightClick("main.go")
	run(t, root, "add", "main.go")
	changed()
	s.Press("s")
	s.Has(refused)
	if got := staged(t, root); !slices.Equal(got, []string{"main.go"}) {
		t.Errorf("staging took back what was staged meanwhile: %q", got)
	}

	s.RightClick("todo.txt")
	write(t, root, map[string]string{"another.txt": "more\n"})
	changed()
	s.Press("s")
	if got := staged(t, root); !slices.Equal(got, []string{"main.go", "todo.txt"}) {
		t.Errorf("staged is %q", got)
	}

	// The entry stays the one of its repository when another one comes above it.
	s.RightClick("same.txt")
	before := filepath.Join(root, "a-first")
	run(t, root, "init", "-q", "-b", "main", before)
	write(t, before, map[string]string{"same.txt": "first"})
	changed()
	s.Has("a-first  main")
	s.Press("s")
	for repo, want := range map[string]string{before: "", tool: "same.txt\n"} {
		if got := run(t, repo, "ls-files"); got != want {
			t.Errorf("%s: staged is %q", repo, got)
		}
	}
}

func TestContextMenuInTheHistory(t *testing.T) {
	root := past(t)
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("h")
	s.RightClick("first")
	menuHas(t, s.MenuNames(), []string{"open"}, []string{"message", "reload"})
	s.Press("enter")
	s.Has("A main.go", "A notes.md")
	s.RightClick("notes.md")
	menuHas(t, s.MenuNames(), []string{"compare"}, nil)
	s.Press("enter")
	s.Has(": notes.md", "+# Notes")
}

func TestContextMenuOfABranch(t *testing.T) {
	root, _ := shared(t)
	run(t, root, "branch", "topic")
	run(t, root, "branch", "gone")
	s := onShop(t, root)
	s.Press("B")
	for _, name := range []string{"* main", "origin/main"} {
		s.RightClick(name)
		if got := s.MenuNames(); got != nil {
			t.Errorf("the branch that is checked out has the menu %q", got)
		}
	}
	s.RightClick("  topic")
	if got := s.MenuNames(); !slices.Equal(got, []string{"switch"}) {
		t.Errorf("the menu holds %q", got)
	}
	s.Press("esc")
	s.Has("* main", "origin/main")
	head := func() string { return run(t, root, "symbolic-ref", "--short", "HEAD") }
	if got := head(); got != "main\n" {
		t.Errorf("esc switched to %q", got)
	}
	s.Hold("  topic", tea.MouseLeft, tea.ModAlt, 0)
	s.Press("enter")
	s.Has("shop  topic", "Now on topic.")
	if got := head(); got != "topic\n" {
		t.Errorf("the menu switched to %q", got)
	}

	s.Press("B")
	s.RightClick("  gone")
	run(t, root, "branch", "-D", "gone")
	s.Changed(fsys.Location{Path: root})
	s.Press("enter")
	s.Has("Git did not switch to gone.")
	if got := head(); got != "topic\n" {
		t.Errorf("the menu switched to %q", got)
	}
}
