package project_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const code = "package main\n\n// answer is known.\nconst answer = 41\n\nfunc main() {\n\tprintln(answer)\n}\n"

// shop makes a project of two repositories in a home of its own.
func shop(t *testing.T) string {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := filepath.Join(home, "shop")
	for _, dir := range []string{root, filepath.Join(root, "tool")} {
		run(t, home, "init", "-q", "-b", "main", dir)
		run(t, dir, "config", "user.name", "Test")
		run(t, dir, "config", "user.email", "test@example.com")
	}
	write(t, root, map[string]string{".gitignore": "tool/\n", "main.go": code, "old name.txt": "a text that is\nlong enough\n", "notes.md": "# Notes\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, root, "mv", "old name.txt", "new name.txt")
	write(t, root, map[string]string{"main.go": strings.Replace(code, "41", "42", 1), "todo.txt": "milk\n"})
	if err := os.Remove(filepath.Join(root, "notes.md")); err != nil {
		t.Fatal(err)
	}
	return root
}

func start(t *testing.T, root string, width, height int, kind tui.Kind) *tuitest.Screen {
	t.Helper()
	s := tuitest.New(t, tuitest.Plain, width, height, options(t, root, kind))
	s.HidePlace = true
	return s
}

func options(t *testing.T, root string, kind tui.Kind) tui.Options {
	t.Helper()
	return optionsOn(t, root, kind, local.New())
}

// optionsOn is options for a host whose access is on.
func optionsOn(t *testing.T, root string, kind tui.Kind, on fsys.FS) tui.Options {
	t.Helper()
	connect := func(context.Context, string) (fsys.FS, error) { return on, nil }
	files := tuitest.Store(t, t.TempDir())
	pins := projects.Pins{Files: files}
	background := &jobs.Queue{}
	t.Cleanup(func() { background.Close(testwait.Scaled(5 * time.Second)) })
	return tui.Options{Store: files, Start: tui.Target{Kind: kind, Path: root}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Projects: pins, Journal: &fileops.Journal{}, Jobs: background, Project: project.ActOpen}),
		project.Area(project.Options{Connect: connect, Jobs: background, Projects: pins, File: viewer.Kind, Shell: commands.ActShell}),
		viewer.Area(viewer.Options{Connect: connect}),
		editor.Area(editor.Options{Connect: connect}), // it reads the same keys of the kit as a commit message
		commands.Area(commands.Options{Connect: connect, Shell: func(context.Context, string, string) (tea.ExecCommand, error) { return nil, nil },
			Exec: func(tea.ExecCommand, tea.ExecCallback) tea.Cmd { return tea.Raw("shell started") }}),
	}}
}

func TestGoldenProject(t *testing.T) {
	root := shop(t)
	for _, width := range []int{60, 100, 200} {
		s := start(t, root, width, 24, project.Kind)
		mark(t, s, "main.go")
		s.Golden(fmt.Sprintf("list-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("list-%d-de", width))
	}
	for _, width := range []int{80, 120} {
		s := start(t, root, width, 24, project.Kind)
		mark(t, s, "main.go")
		s.Press("enter")
		s.Golden(fmt.Sprintf("diff-%d-en", width))
	}
	s := start(t, root, 80, 24, project.Kind)
	mark(t, s, "new name.txt")
	s.Press("K")
	s.Type("A better name")
	s.Golden("commit-80-en")
	s.Press("f4")
	s.Has("ctrl+z/alt+z", "undo")
	s.Lacks("esc/k")
	s.Press("esc", "esc")
	s.Command("language")
	s.Press("K")
	s.Golden("commit-80-de")
}

// mark goes down until the mark stands on the row with name.
func mark(t *testing.T, s *tuitest.Screen, name string) {
	t.Helper()
	s.Press("home")
	for range 30 {
		for _, line := range strings.Split(s.Text(), "\n") {
			if strings.HasPrefix(line, ">") && strings.Contains(line, name) {
				return
			}
		}
		s.Press("down")
	}
	t.Fatalf("no row shows %q:\n%s", name, s.Text())
}

func staged(t *testing.T, root string) []string {
	t.Helper()
	return strings.Fields(run(t, root, "diff", "--cached", "--name-only", "--no-renames", "--", ":!*name.txt"))
}

func TestOpensFromAFolder(t *testing.T) {
	root := shop(t)
	s := start(t, filepath.Join(root, "tool"), 120, 24, folder.Kind)
	s.Press("G")
	s.Has("tool  main  no commit yet")
	s.Lacks("todo.txt")
	s = start(t, root, 120, 24, folder.Kind)
	s.Click("git: main")
	s.Has("shop  main", "todo.txt", "tool  main")

	// A file leads there as well, and so does the second of two folders.
	s = start(t, filepath.Join(root, "main.go"), 120, 24, viewer.Kind)
	s.Click("git: main")
	s.Has("shop  main", "todo.txt", "tool  main")
	s = start(t, root, 160, 24, folder.Kind)
	s.Press("D")
	if n := strings.Count(s.Text(), "git: main"); n != 2 {
		t.Errorf("%d branches show beside two folders:\n%s", n, s.Text())
	}
	s.Click("git: main")
	s.Has("shop  main", "todo.txt", "tool  main")
}

func TestStaging(t *testing.T) {
	root := shop(t)
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "main.go")
	s.Has("-const answer = 41", "+const answer = 42")
	s.Press("s")
	if got := staged(t, root); !slices.Equal(got, []string{"main.go"}) {
		t.Errorf("staged is %q", got)
	}
	s.Has("staged: 2")
	mark(t, s, "main.go")
	s.Has("• unstage •")
	s.Press("s")
	if got := staged(t, root); len(got) > 0 {
		t.Errorf("staged is %q", got)
	}
	mark(t, s, "todo.txt")
	s.Press("space")
	mark(t, s, "notes.md")
	s.Press("space", "s")
	if got := staged(t, root); !slices.Equal(got, []string{"notes.md", "todo.txt"}) {
		t.Errorf("staged is %q", got)
	}
	s.Lacks("[x]")
	// The heading stands for all below it.
	mark(t, s, "staged: 3")
	s.Press("s")
	if got := run(t, root, "diff", "--cached", "--name-only"); got != "" {
		t.Errorf("staged is %q", got)
	}
	// As long as one of them is not staged, all of them are.
	mark(t, s, "todo.txt")
	s.Press("s")
	mark(t, s, "todo.txt")
	s.Press("space")
	mark(t, s, "notes.md")
	s.Press("space")
	s.Has("• stage •")
	s.Press("s")
	if got := staged(t, root); !slices.Equal(got, []string{"notes.md", "todo.txt"}) {
		t.Errorf("staged is %q", got)
	}
}

func TestNameWithControlCharacter(t *testing.T) {
	root := shop(t)
	const name = "a\nb"
	write(t, root, map[string]string{name: "odd name\n"})
	index := func() string { return run(t, root, "diff", "--cached", "--name-only", "-z", "--", name) }
	s := start(t, root, 120, 30, project.Kind)
	s.Has("todo.txt", "new: 2")
	mark(t, s, "+ a")
	s.Has("+odd name")
	s.Press("s")
	if got := index(); got != name+"\x00" {
		t.Errorf("staged is %q", got)
	}
	mark(t, s, "A a")
	s.Press("s")
	if got := index(); got != "" {
		t.Errorf("staged is %q", got)
	}
	mark(t, s, "new: 2")
	s.Press("s")
	if got := index(); got != name+"\x00" {
		t.Errorf("staged is %q", got)
	}
	mark(t, s, "staged: 3")
	s.Press("s")
	mark(t, s, "+ a")
	s.Press("d", "y")
	s.Lacks("+ a")
	if got := trashed(t, name); got != "odd name\n" {
		t.Errorf("the trash holds %q", got)
	}
}

func TestCommitting(t *testing.T) {
	root := shop(t)
	s := start(t, root, 100, 30, project.Kind)
	s.Press("K")
	s.Has("Commit in shop on main")
	s.Press("ctrl+s")
	s.Has("A commit needs a message.")
	s.Type("Better name")
	s.Press("enter", "enter")
	s.Type("It is new.")
	s.Press("esc")
	s.Has("staged: 1")
	s.Press("K")
	s.Has("It is new.")
	s.Press("ctrl+s")
	s.WaitFor("Committed: [main ")
	if got := run(t, root, "log", "-1", "--format=%B"); got != "Better name\n\nIt is new.\n\n" {
		t.Errorf("the message is %q", got)
	}
	s.Press("K")
	s.Has("Nothing is staged.")
	s.Press("A")
	s.Has("Change the last commit in shop on main", "It is new.")
	s.Type("Really. ")
	s.Wait(kit.ToastDuration) // the first commit says the same
	s.Press("ctrl+s")
	s.WaitFor("Committed: [main ")
	if got := run(t, root, "log", "--format=%s"); got != "Really. Better name\nfirst\n" {
		t.Errorf("the commits are %q", got)
	}
}

// trashed reads a file in the trash of the test.
func trashed(t *testing.T, name string) string {
	t.Helper()
	for _, dir := range []string{".local/share/Trash/files", ".Trash"} {
		if text, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), dir, name)); err == nil {
			return string(text)
		}
	}
	t.Errorf("%s is not in the trash", name)
	return ""
}

func TestDiscarding(t *testing.T) {
	root := shop(t)
	write(t, root, map[string]string{"locked/one": "1", "locked/two": "1"})
	lock := func(mode os.FileMode) {
		if err := os.Chmod(filepath.Join(root, "locked"), mode); err != nil {
			t.Fatal(err)
		}
	}
	lock(0o555)
	defer lock(0o755)
	s := start(t, root, 120, 30, project.Kind)
	mark(t, s, "staged: 1")
	s.Press("d")
	s.Has("Nothing here can be discarded.")
	mark(t, s, "main.go")
	s.Press("d")
	s.Has("Discard the changes that are not staged? Files: 1")
	s.Press("esc")
	s.Has("M main.go")
	s.Press("d", "y")
	s.Lacks("M main.go")
	if got, err := os.ReadFile(filepath.Join(root, "main.go")); err != nil || string(got) != code {
		t.Errorf("the file holds %q, %v", got, err)
	}
	if got := trashed(t, "main.go"); got != strings.Replace(code, "41", "42", 1) {
		t.Errorf("the trash holds %q", got)
	}
	if os.Geteuid() == 0 {
		return // nothing is locked for root
	}
	mark(t, s, "new: 3")
	s.Press("d", "y")
	s.Has("Files with an error: 2", "locked/one: ")
	s.Press("esc")
	s.Has("new: 2")
	s.Lacks("todo.txt")
}

func TestAmendWarns(t *testing.T) {
	root := shop(t)
	far := filepath.Join(filepath.Dir(root), "far")
	run(t, filepath.Dir(root), "clone", "-q", "--bare", root, far)
	run(t, root, "remote", "add", "origin", far)
	run(t, root, "fetch", "-q")
	s := start(t, root, 100, 30, project.Kind)
	s.Press("A")
	s.Has("The last commit is already on the remote.")
	s.Press("esc")
	s.Lacks("Change the last commit")
}

func hook(t *testing.T, root, script string) {
	t.Helper()
	write(t, root, map[string]string{".git/hooks/pre-commit": "#!/bin/sh\n" + script + "\n"})
	if err := os.Chmod(filepath.Join(root, ".git/hooks/pre-commit"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestHooks(t *testing.T) {
	root := shop(t)
	hook(t, root, "echo 'the code is ugly'; exit 1")
	s := start(t, root, 100, 30, project.Kind)
	s.Press("K")
	s.Type("Try")
	s.Press("ctrl+s")
	s.WaitFor("Git did not commit in shop.")
	s.Has("the code is ugly")
	s.Press("esc")
	s.Has("Commit in shop on main", "Try", "the code is ugly")
	s.Press("ctrl+s")
	s.WaitFor("Git did not commit in shop.")
	s.Press("y")
	if !strings.Contains(s.Raw, "shell started") {
		t.Error("no shell opens")
	}
	hook(t, root, "echo 'well done'")
	s.Press("ctrl+s")
	s.WaitFor("well done")
	s.Press("esc")
	s.Has("changed: 2")
	s.Lacks("staged: 1", "well done")
}

func TestStoppingACommit(t *testing.T) {
	root := shop(t)
	hook(t, root, "echo 'takes long'; exec sleep 60")
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 30, options(t, root, project.Kind))
	s.WaitFor("staged: 1")
	s.Press("K")
	s.Type("Try")
	s.Press("ctrl+s")
	s.WaitFor("takes long")
	s.Has("Committing…")
	s.Press("q")
	s.Has("commit in shop")
	s.Press("esc", "esc")
	s.WaitFor("The commit was stopped.")
	s.Press("esc")
	s.Has("staged: 1")
	if got := run(t, root, "log", "--format=%s"); got != "first\n" {
		t.Errorf("the commits are %q", got)
	}
}

func TestConflict(t *testing.T) {
	root := shop(t)
	run(t, root, "reset", "-q", "--hard")
	run(t, root, "checkout", "-qb", "other")
	write(t, root, map[string]string{"notes.md": "# Theirs\n"})
	run(t, root, "commit", "-qam", "theirs")
	run(t, root, "checkout", "-q", "main")
	write(t, root, map[string]string{"notes.md": "# Mine\n"})
	run(t, root, "commit", "-qam", "mine")
	if exec.Command("git", "-C", root, "merge", "-q", "other").Run() == nil {
		t.Fatal("the merge has no conflict")
	}
	s := start(t, root, 120, 30, project.Kind)
	s.Has("shop  main  merging", "in conflict: 1")
	s.Press("K")
	s.Has("First resolve the conflicts")
	mark(t, s, "notes.md")
	s.Has("+# Theirs")
	write(t, root, map[string]string{"notes.md": "# Both\n"})
	s.Press("s")
	s.Press("K")
	s.Has("Merge branch 'other'")
	s.Press("ctrl+s")
	s.WaitFor("Committed: [main ")
	s.Lacks("merging")
}

func TestNoRepository(t *testing.T) {
	root := shop(t)
	s := start(t, filepath.Dir(root), 100, 24, project.Kind)
	s.Has("shop", "tool")
	plain := filepath.Join(filepath.Dir(root), "plain")
	write(t, plain, map[string]string{"a": "1"})
	s = start(t, plain, 100, 24, project.Kind)
	s.Has("There is no Git repository in this folder.")
	s = start(t, filepath.Join(plain, "gone"), 100, 24, project.Kind)
	s.Has("Could not read this project")
}
