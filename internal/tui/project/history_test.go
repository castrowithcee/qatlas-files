package project_test

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui/project"
)

// fixTime gives every later commit the same time.
func fixTime(t *testing.T) {
	t.Helper()
	for _, name := range []string{"GIT_AUTHOR_DATE", "GIT_COMMITTER_DATE"} {
		t.Setenv(name, "2026-01-02T03:04:05Z")
	}
}

// past gives the shop a second commit with a long message, at fixed times.
func past(t *testing.T) string {
	t.Helper()
	root := shop(t)
	fixTime(t)
	run(t, root, "commit", "-q", "--amend", "--no-edit", "--date=2026-01-01T00:00:00Z", "--only")
	run(t, root, "add", "main.go")
	run(t, root, "commit", "-qm", "raise the answer\n\n"+strings.Repeat("It was too low.\n", 12)+"The end.")
	return root
}

func TestGoldenHistory(t *testing.T) {
	root := past(t)
	for _, width := range []int{60, 120} {
		s := start(t, root, width, 24, project.Kind)
		s.Press("h")
		s.Golden(fmt.Sprintf("history-%d-en", width))
		s.Press("enter")
		s.Golden(fmt.Sprintf("historic-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("historic-%d-de", width))
		s.Press("esc")
		s.Golden(fmt.Sprintf("history-%d-de", width))
	}
}

func TestHistory(t *testing.T) {
	root := past(t)
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "todo.txt") // the mark stands in the first repository
	s.Press("h")
	s.Has("raise the answer", "first", "Test")
	s.Press("i")
	s.Has("opens a commit first.")
	s.Press("enter")
	s.Has("M main.go", "-const answer = 41", "+const answer = 42", "The message goes on")
	s.Lacks("The end.")
	s.Press("i")
	s.Press("end")
	s.Has("The end.")
	s.Press("esc", "enter")
	s.Has(": main.go", "+const answer = 42")
	s.Press("s")
	s.Has("This is in the history and cannot be staged.")
	s.Press("ctrl+pgup")
	s.Press("tab", "esc")
	s.Has("M main.go")
	s.Press("esc")
	s.Lacks("M main.go")
	s.Has("raise the answer", "first")
	s.Press("down", "enter", "down")
	s.Has("A main.go", "+package main")
}

// TestHistoryLoadsInParts goes past the end of the first part, also after the branch has moved.
func TestHistoryLoadsInParts(t *testing.T) {
	root := shop(t)
	var in strings.Builder
	for i := range 500 {
		fmt.Fprintf(&in, "commit refs/heads/long\ncommitter T <t@example.com> %d +0000\ndata <<E\nwork %d.\nE\n", 1_500_000_000+i, i)
	}
	cmd := exec.Command("git", "-C", root, "fast-import", "--quiet")
	cmd.Stdin = strings.NewReader(in.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	run(t, root, "symbolic-ref", "HEAD", "refs/heads/long")
	s := start(t, root, 100, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("h")
	s.Has("work 499.")
	run(t, root, "commit", "-q", "--allow-empty", "-m", "moved")
	s.Press("end")
	s.Has("work 300.")
	s.Press("end")
	s.Has("work 100.")
	s.Press("end")
	s.Has("work 0.")
	s.Press("R", "end", "end")
	s.Has("work 0.")
	s.Press("home")
	s.Has("moved")
}

func TestNoHistory(t *testing.T) {
	root := shop(t)
	s := start(t, root, 100, 30, project.Kind)
	mark(t, s, "tool  main")
	s.Press("h")
	s.Has("There is no commit yet.")
	mark(t, s, "todo.txt")
	s.Press("h")
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	s.Press("R")
	s.Has("first")
}
