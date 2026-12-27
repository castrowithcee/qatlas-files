package folder_test

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// answer is what the git of a test host says to git status. Before runs first and may wait.
type answer struct {
	before func(context.Context) error
	status []string
	refuse string
}

// repository makes /srv/data a repository with another one, ignored, in archive.
func repository(t *testing.T, git answer) *memfs.FS {
	t.Helper()
	f, id := host(t), fmt.Sprintf("%d\n%d\n", memfs.UID, memfs.GID)
	must(t, f.Remove(t.Context(), "/srv/data/logs")) // it shows the time it was made at
	for _, dir := range []string{"/srv/data/.git", "/srv/data/archive/.git"} {
		must(t, f.Mkdir(t.Context(), dir, 0o755))
		must(t, f.Create(t.Context(), dir+"/HEAD", 0o644, strings.NewReader("")))
	}
	must(t, f.SetModTime(t.Context(), "/srv/data/archive", when))
	f.Command = func(ctx context.Context, cmd fsys.Command) (int, error) {
		says := func(text string) (int, error) {
			_, err := io.WriteString(cmd.Stdout, text)
			return 0, err
		}
		switch {
		case !slices.Contains(cmd.Args, "git"):
			return says(id)
		case git.refuse != "":
			_, err := io.WriteString(cmd.Stderr, git.refuse)
			return 128, err
		case slices.Contains(cmd.Args, "rev-parse"):
			return says("true\n\n")
		case slices.Contains(cmd.Args, "config"):
			return says("core.hookspath\x00")
		}
		if git.before != nil {
			if err := git.before(ctx); err != nil {
				return 0, err
			}
		}
		return says(strings.Join(git.status, "\x00") + "\x00")
	}
	return f
}

var states = []string{"# branch.oid 0123456789", "# branch.head main", "1 .M N... 100644 100644 100644 a a app.conf",
	"u UU N... 100644 100644 100644 100644 a a a backup.sh", "? report 2026.csv", "! archive/"}

func startProjects(t *testing.T, h hosts, width int, at tui.Target) screen {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	return screen{Screen: tuitest.New(t, tuitest.Plain, width, 24, projectOptions(files, h, at)), files: files}
}

func projectOptions(files *store.Store, h hosts, at tui.Target) tui.Options {
	return tui.Options{Store: files, Start: at, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: h.connect, View: files.FolderView, Projects: projects.Pins{Files: files}}), settings.Area(files, false)}}
}

func TestGoldenProject(t *testing.T) {
	for _, width := range []int{60, 120} {
		s := startProjects(t, hosts{"": repository(t, answer{status: states})}, width, data)
		s.Golden(fmt.Sprintf("git-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("git-%d-de", width))
		s.Press("+")
		s.Golden(fmt.Sprintf("pin-%d-de", width))
	}
}

func TestGitStates(t *testing.T) {
	s := startProjects(t, hosts{"": repository(t, answer{status: states})}, 120, data)
	s.Has("git: main", "i archive/", "M app.conf", "! backup.sh", "r locked.txt", "+ report 2026.csv", "Git         ignored")
	s.Press("down")
	s.Has("Git: changed")
	s.Command("language")
	s.Has("M app.conf", "Git: geändert")
	s.Press("u")
	s.Lacks("git: main")
}

func TestListIsUsableWhileGitWorks(t *testing.T) {
	asked, done := make(chan struct{}, 8), make(chan struct{})
	git := answer{status: states, before: func(ctx context.Context) error {
		asked <- struct{}{}
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
	files := tuitest.Store(t, t.TempDir())
	s := tuitest.NewAsync(t, tuitest.Plain, 120, 24, projectOptions(files, hosts{"": repository(t, git)}, data))
	s.WaitFor("report 2026.csv")
	<-asked
	s.Press("down", "space")
	s.Has("> [x]   app.conf", "1 selected")
	// Stopping keeps the list, only without the states.
	s.Press("esc")
	s.Has("> [x]   app.conf")
	s.Lacks("so far", "git: main")
	s.Press("R")
	for len(asked) == 0 {
		s.Drain() // the list shows all the time, so nothing on the screen tells
	}
	s.Press("/")
	s.Type("conf")
	s.Press("enter")
	close(done)
	s.WaitFor("git: main")
	s.Has("> [x] M app.conf")
	s.Lacks("backup.sh", "so far")
}

func TestGitRefuses(t *testing.T) {
	f := repository(t, answer{refuse: "fatal: detected dubious ownership\nTo add an exception, call:\n\n\tgit config --add safe.directory /srv/data\n"})
	s := startProjects(t, hosts{"": f}, 120, data)
	s.Has("dubious ownership To add an exception, call: git config --add", "no Git state", "app.conf")
	s.Press("enter", "u")
	s.Lacks("dubious ownership")
}

func TestHostWithoutGit(t *testing.T) {
	f := repository(t, answer{})
	f.Command = nil
	s := startProjects(t, hosts{"web1": f}, 120, tui.Target{Host: "web1", Path: "/srv/data"})
	s.Has("Git is not installed on web1", "app.conf")
	s.Press("down", "space")
	s.Has("1 selected")
}

func TestPinRenameAndUnpin(t *testing.T) {
	s := startProjects(t, hosts{"": repository(t, answer{status: states})}, 100, data)
	s.Has("data looks like a project. + pins it.")
	s.Wait(kit.ToastDuration)
	s.Press("R")
	s.Lacks("looks like a project") // and reading again does not say it again
	s.Press("+")
	s.Has("Pin project", "/srv/data", "archive")
	if n := strings.Count(s.Text(), "Repository"); n != 2 {
		t.Errorf("the prompt names %d repositories:\n%s", n, s.Text())
	}
	s.Press("end")
	s.Type(" ops")
	s.Press("enter")
	pinned := func() []store.Project {
		list, _, err := s.files.Projects.Load()
		must(t, err)
		return list.Projects
	}
	if got := pinned(); len(got) != 1 || got[0] != (store.Project{Location: store.Location{Path: "/srv/data"}, Name: "data ops"}) {
		t.Fatalf("got %+v", got)
	}
	s.Command("rename project")
	s.Has("Rename project", "data ops")
	for range len("data ops") {
		s.Press("end", "backspace")
	}
	s.Type("work")
	s.Press("enter")
	if got := pinned(); len(got) != 1 || got[0].Name != "work" {
		t.Fatalf("got %+v", got)
	}
	s.Press("+")
	s.Has("Remove work from the pinned projects?", "The folder and everything in it stay.")
	s.Press("y")
	if got := pinned(); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
	s.Command("rename project")
	s.Has("in no pinned project")
	s.Press("+")
	s.Has("Pin project")
}

func TestSuggestionCanBeOff(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	must(t, files.Config.Update(func(c *store.Config) error { c.SuggestProjects = false; return nil }))
	s := tuitest.New(t, tuitest.Plain, 120, 24, projectOptions(files, hosts{"": repository(t, answer{status: states})}, data))
	s.Has("git: main")
	s.Lacks("looks like a project")
}
