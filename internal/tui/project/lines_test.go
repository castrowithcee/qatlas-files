package project_test

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui/project"
)

// pages makes a project with a file that differs in two places.
func pages(t *testing.T) string {
	t.Helper()
	root := shop(t)
	run(t, root, "reset", "-q", "--hard")
	var lines []string
	for _, l := range strings.Split("abcdefghijklmnopqrst", "") {
		lines = append(lines, "line "+l)
	}
	text := strings.Join(lines, "\n") + "\n"
	write(t, root, map[string]string{"notes.md": text})
	run(t, root, "commit", "-qam", "lines")
	text = strings.NewReplacer("line b\n", "line B\nline B2\n", "line r\n", "line R\n").Replace(text)
	write(t, root, map[string]string{"notes.md": text})
	return root
}

func index(t *testing.T, root string) string {
	t.Helper()
	return strings.Join(strings.Split(strings.TrimSpace(run(t, root, "diff", "--cached", "-U0", "--no-color", "--", "notes.md")), "\n")[4:], "|")
}

func TestGoldenLines(t *testing.T) {
	s := start(t, pages(t), 120, 30, project.Kind)
	mark(t, s, "notes.md")
	s.Press("enter", "down", "down", "down", "space")
	s.Golden("lines-120-en")
	s.Press("L")
	s.Golden("lines-120-de")
}

func TestStagingLines(t *testing.T) {
	root := pages(t)
	s := start(t, root, 120, 34, project.Kind)
	mark(t, s, "notes.md")
	s.Press("enter")
	// The mark stands on the first part.
	s.Press("s")
	if got := index(t, root); got != "@@ -2 +2,2 @@ line a|-line b|+line B|+line B2" && got != "@@ -2 +2,2 @@|-line b|+line B|+line B2" {
		t.Errorf("staged is %q", got)
	}
	s.Lacks("+line B2")
	s.Has("+line R")
	s = start(t, root, 80, 34, project.Kind)
	s.Has("staged: 1", "changed: 1")
	mark(t, s, "M notes.md")
	s.Press("enter")
	s.Has("Staged: notes.md", "+line B2")
	s.Click("+line B2")
	s.Has("*+line B2")
	s.Press("s")
	s.Has("Nothing here is left to stage.")
	s.Press("u")
	if got := run(t, root, "show", ":notes.md"); !strings.HasPrefix(got, "line a\nline B\nline c\n") {
		t.Errorf("the index holds %q", got)
	}
	s.Lacks("+line B2")
}

func TestPickingLinesBesideTheList(t *testing.T) {
	root := pages(t)
	s := start(t, root, 120, 34, project.Kind)
	mark(t, s, "notes.md")
	s.Press("tab", "space")
	s.Has("*-line b", "*+line B", "*+line B2")
	s.Press("space")
	s.Lacks("*-", "*+")
	s.Press("down", "down", "down", "down", "space", "s")
	if got := run(t, root, "show", ":notes.md"); !strings.HasPrefix(got, "line a\nline b\nline B2\nline c\n") && !strings.HasPrefix(got, "line a\nline b\nline B\nline c\n") {
		t.Errorf("the index holds %q", got)
	}
	s.Has("staged: 1", "changed: 1")
}

func TestLinesOfAFileThatChangedMeanwhile(t *testing.T) {
	root := pages(t)
	s := start(t, root, 120, 34, project.Kind)
	mark(t, s, "notes.md")
	s.Press("enter")
	write(t, root, map[string]string{"notes.md": "all new\n"})
	s.Press("s")
	s.Has("The file has changed since.", "+all new")
	if got := run(t, root, "diff", "--cached", "--name-only"); got != "" {
		t.Errorf("staged is %q", got)
	}
	s.Press("s")
	s.Has("The content does not differ.")
	if got := run(t, root, "show", ":notes.md"); got != "all new\n" {
		t.Errorf("the index holds %q", got)
	}
}
