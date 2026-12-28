package project_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// shared gives the shop a remote, and returns a second clone in which someone else works.
func shared(t *testing.T) (root, other string) {
	t.Helper()
	root = shop(t)
	home := filepath.Dir(root)
	run(t, home, "config", "--global", "user.name", "Test")
	run(t, home, "config", "--global", "user.email", "test@example.com")
	run(t, root, "reset", "-q", "--hard")
	if err := os.Remove(filepath.Join(root, "todo.txt")); err != nil {
		t.Fatal(err)
	}
	run(t, home, "clone", "-q", "--bare", root, "far")
	run(t, root, "remote", "add", "origin", filepath.Join(home, "far"))
	run(t, root, "fetch", "-q")
	run(t, root, "branch", "-q", "--set-upstream-to=origin/main")
	run(t, home, "clone", "-q", "far", "other")
	return root, filepath.Join(home, "other")
}

func commit(t *testing.T, root, name, text string) {
	t.Helper()
	write(t, root, map[string]string{name: text})
	run(t, root, "add", name)
	run(t, root, "commit", "-qm", text)
}

// onShop starts with the mark on the shop, whose repository is the first one.
func onShop(t *testing.T, root string) *tuitest.Screen {
	t.Helper()
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "shop  main")
	return s
}

func TestPullAndPush(t *testing.T) {
	root, other := shared(t)
	commit(t, other, "theirs.txt", "theirs")
	run(t, other, "push", "-q")
	s := onShop(t, root)
	s.Press("F")
	s.WaitFor("main ↓1")
	s.Press("p")
	s.WaitFor("shop  main  nothing to commit")
	if got := run(t, root, "log", "-1", "--format=%s"); got != "theirs\n" {
		t.Errorf("the last commit is %q", got)
	}
	commit(t, root, "mine.txt", "mine")
	s.Press("R")
	s.Has("main ↑1")
	s.Press("P")
	s.WaitFor("shop  main  nothing to commit")
	if got := run(t, filepath.Join(filepath.Dir(root), "far"), "log", "-1", "--format=%s", "main"); got != "mine\n" {
		t.Errorf("the remote has %q", got)
	}
}

// TestFoldersFollowAPull shows the folder of the repository in a tab beside.
func TestFoldersFollowAPull(t *testing.T) {
	root, other := shared(t)
	commit(t, other, "deep/theirs.txt", "theirs")
	run(t, other, "push", "-q")
	s := start(t, root, 120, 30, folder.Kind)
	s.Press("G")
	mark(t, s, "shop  main")
	s.Press("p")
	s.Press("ctrl+pgup")
	s.WaitFor("deep")
}

func TestRejectedPushOffersFetch(t *testing.T) {
	root, other := shared(t)
	commit(t, other, "theirs.txt", "theirs")
	run(t, other, "push", "-q")
	commit(t, root, "mine.txt", "mine")
	s := onShop(t, root)
	s.Press("P")
	s.WaitFor("Git did not push in shop.")
	s.Has("The remote has commits that are missing here.", "[rejected]")
	s.Press("y")
	s.WaitFor("main ↑1 ↓1")
	s.Press("p")
	s.WaitFor("Git did not pull in shop.")
	s.Has("setting of Git says how to join them")
	s.Press("y")
	s.Receive()
	if !strings.Contains(s.Raw, "shell started") {
		t.Error("no shell opens")
	}
	if got := run(t, root, "log", "--format=%s"); got != "mine\nfirst\n" {
		t.Errorf("the commits are %q", got)
	}
}

func TestPullNamesTheFiles(t *testing.T) {
	root, other := shared(t)
	commit(t, other, "main.go", "package theirs")
	run(t, other, "push", "-q")
	write(t, root, map[string]string{"main.go": "package mine"})
	s := onShop(t, root)
	s.Press("p")
	s.WaitFor("Git did not pull in shop.")
	s.Has("main.go", "Git cannot ask for anything here.")
}

func TestWhatHasNoRemote(t *testing.T) {
	root := shop(t)
	s := onShop(t, root)
	s.Press("p")
	s.Has("This branch follows none on a remote.")
	s.Press("F")
	s.WaitFor("This repository has no remote.")
	s.Press("esc")
	mark(t, s, "tool  main")
	s.Press("P")
	s.Has("There is no commit yet.")
	run(t, root, "checkout", "-q", "--detach")
	s.Press("R")
	mark(t, s, "shop  ")
	s.Press("P")
	s.Has("No branch is checked out.")
}

func TestGoldenBranches(t *testing.T) {
	fixTime(t)
	root, other := shared(t)
	run(t, other, "checkout", "-qb", "topic")
	commit(t, other, "main.go", "package topic")
	run(t, other, "push", "-q", "origin", "topic")
	run(t, root, "fetch", "-q")
	s := onShop(t, root)
	s.Press("B")
	s.Has("* main", "origin/topic", "package topic")
	s.Golden("branches-120-en")
	s.Type("topic")
	s.Press("enter")
	s.Has("shop  topic", "Now on topic.")
	if got := run(t, root, "rev-parse", "--abbrev-ref", "@{upstream}"); got != "origin/topic\n" {
		t.Errorf("the branch follows %q", got)
	}
	s.Press("B")
	s.Type("origin/topic")
	s.Press("enter")
	s.Has("You are on topic already.")
	write(t, root, map[string]string{"main.go": "package mine"})
	s.Press("B")
	s.Type("origin/main")
	s.Press("enter")
	s.Has("Git did not switch to main.", "main.go")
	s.Press("esc", "n")
	s.Type("two words")
	s.Press("enter")
	s.Has("Git did not switch to two words.")
	s.Press("esc", "n")
	s.Type("mine")
	s.Press("enter")
	s.Has("shop  mine", "M main.go")
	if text, err := os.ReadFile(filepath.Join(root, "main.go")); err != nil || string(text) != "package mine" {
		t.Errorf("the file holds %q, %v", text, err)
	}
}

// TestPushRightAfterASwitch presses the key before the changes of the new branch are read.
func TestPushRightAfterASwitch(t *testing.T) {
	root, _ := shared(t)
	s := tuitest.NewAsync(t, tuitest.Plain, 120, 30, options(t, root, project.Kind))
	s.WaitFor("shop  main")
	mark(t, s, "shop  main")
	s.Press("n")
	s.Type("topic")
	s.Press("enter")
	s.WaitFor("Now on topic.")
	s.Press("P")
	s.Has("Git still works.")
	s.WaitFor("shop  topic  no remote branch")
	s.Press("P")
	s.WaitFor("shop  topic  nothing to commit")
	if got := run(t, filepath.Join(filepath.Dir(root), "far"), "branch", "--list", "topic"); got != "  topic\n" {
		t.Errorf("the remote has %q", got)
	}
}
