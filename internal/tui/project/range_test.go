package project_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui/project"
)

func TestCompareCommits(t *testing.T) {
	root := past(t)
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("h", "space", "down", "space", "=")
	s.Has("Old side: ", "New side: ", "The full difference of the two commits.", "M main.go", "-const answer = 41", "+const answer = 42")
	s.Press("~")
	s.Has("-const answer = 42", "+const answer = 41")
	s.Press("R")
	s.Has("-const answer = 42")
	s.Command("merge base")
	s.Has("Only a comparison of branches has a")
}

func TestCompareOneCommitWithTheCurrentState(t *testing.T) {
	root := past(t)
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("h", "down", "=")
	s.Has("Old side: ", "New side: HEAD", "+const answer = 42")
}

func TestCompareRefusesThreeCommits(t *testing.T) {
	root := past(t)
	run(t, root, "commit", "-q", "--allow-empty", "-m", "third")
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("h", "space", "down", "space", "down", "space", "=")
	s.Has("Tick two commits at most.")
}

// branched adds feature, which changes a file and adds a binary one, and an unrelated branch.
func branched(t *testing.T) string {
	t.Helper()
	root := past(t)
	run(t, root, "checkout", "-qb", "feature", "HEAD~1")
	write(t, root, map[string]string{"blob.bin": "a\x00b", "feature.txt": "one\n"})
	run(t, root, "add", "blob.bin", "feature.txt")
	run(t, root, "commit", "-qm", "feature work", "--", "blob.bin", "feature.txt")
	run(t, root, "update-ref", "refs/heads/-odd", "refs/heads/feature")
	run(t, root, "checkout", "-q", "main")
	// A commit of an empty tree has no ancestor in common with the others.
	alone := strings.TrimSpace(run(t, root, "commit-tree", "-m", "alone", "4b825dc642cb6eb9a060e54bf8d69288fbee4904"))
	run(t, root, "update-ref", "refs/heads/alone", alone)
	return root
}

// branchRow presses down until the mark of the list of branches stands on name.
func branchRow(t *testing.T, s interface {
	Press(...string)
	Text() string
}, name string) {
	t.Helper()
	s.Press("home")
	for range 12 {
		s.Press("down")
		if hasMarkedRow(s.Text(), name) {
			return
		}
	}
	t.Fatalf("no row of the branches is marked as %q:\n%s", name, s.Text())
}

func TestCompareBranches(t *testing.T) {
	root := branched(t)
	s := start(t, root, 140, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("B")
	branchRow(t, s, "feature")
	s.Press("ctrl+r")
	s.Has("Old side: main", "New side: feature", "since the common base", "A blob.bin", "A feature.txt", "+1 -0", "no text")
	s.Press("down")
	s.Has("+one")
	s.Lacks("todo.txt", "M main.go")
	s.Command("merge base")
	s.Has("The full difference of both branches.", "M main.go")
	s.Press("~")
	s.Has("Old side: feature", "New side: main")
	s.Command("merge base")
	s.Has("since the common base", "M main.go")
}

func TestCompareBranchWithADashAndWithoutBase(t *testing.T) {
	root := branched(t)
	s := start(t, root, 140, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("B")
	branchRow(t, s, "-odd")
	s.Press("ctrl+r")
	s.Has("New side: -odd", "A feature.txt")
	s.Press("ctrl+]", "B")
	branchRow(t, s, "alone")
	s.Press("ctrl+r")
	s.Has("have no common ancestor", "D main.go")
	s.Press("ctrl+]", "B")
	branchRow(t, s, "main")
	s.Press("ctrl+r")
	s.Has("This branch is checked out.")
}

func TestCompareDeletedBranch(t *testing.T) {
	root := branched(t)
	run(t, root, "update-ref", "-d", "refs/heads/-odd")
	s := start(t, root, 100, 30, project.Kind)
	mark(t, s, "todo.txt")
	s.Press("B")
	s.Type("feature")
	s.Press("ctrl+r")
	s.Has("New side: feature", "since the common base", "A feature.txt")
	s.Command("merge base")
	s.Has("M main.go")
	run(t, root, "branch", "-D", "feature", "-q")
	s.Press("R")
	s.Has("no commit is named", "refs/heads/feature")
}

func TestGoldenCompare(t *testing.T) {
	root := branched(t)
	for _, width := range []int{60, 140} {
		s := start(t, root, width, 24, project.Kind)
		mark(t, s, "todo.txt")
		s.Press("B")
		branchRow(t, s, "feature")
		s.Press("ctrl+r")
		s.Golden(fmt.Sprintf("range-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("range-%d-de", width))
	}
}

// hasMarkedRow reports whether the marked row of a list names the branch.
func hasMarkedRow(text, name string) bool {
	for _, line := range strings.Split(text, "\n") {
		// The list behind the window may show its own mark further left.
		if i := strings.LastIndex(line, "> "); i >= 0 {
			if f := strings.Fields(strings.TrimPrefix(strings.TrimSpace(line[i+2:]), "* ")); len(f) > 0 && f[0] == name {
				return true
			}
		}
	}
	return false
}
