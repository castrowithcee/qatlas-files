package search_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// host has a small project in the folder /srv/app.
func host(t *testing.T) *memfs.FS {
	t.Helper()
	f, ctx := memfs.New(), t.Context()
	for _, dir := range []string{"/srv", "/srv/app", "/srv/app/config", "/srv/app/src", "/srv/app/src/very", "/srv/app/src/very/deeply", "/srv/app/src/very/deeply/nested",
		"/srv/app/.ci", "/srv/app/node_modules"} {
		must(t, f.Mkdir(ctx, dir, 0o755))
	}
	for name, text := range map[string]string{"config/main.yaml": "port: 80\n", "src/main.go": "package main\n", "src/config.go": "package main\n",
		"src/very/deeply/nested/configuration reader.go": "package nested\n", "README.md": "# App\n", ".ci/config.yaml": "ci: true\n", "node_modules/config.js": "x\n"} {
		must(t, f.Create(ctx, "/srv/app/"+name, 0o644, strings.NewReader(text)))
	}
	must(t, f.Symlink(ctx, "../config", "/srv/app/src/linked"))
	return f
}

func start(t *testing.T, f *memfs.FS, width int, kind tui.Kind, async bool) *tuitest.Screen {
	t.Helper()
	connect := func(context.Context, string) (fsys.FS, error) { return f, nil }
	files := tuitest.Store(t, t.TempDir())
	run := tuitest.New
	if async {
		run = tuitest.NewAsync
	}
	return run(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Kind: kind, Host: "web1", Path: "/srv/app"}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}}),
		viewer.Area(viewer.Options{Connect: connect}), editor.Area(editor.Options{Connect: connect}),
		search.Area(search.Options{Connect: connect, Folder: folder.Kind, File: editor.Kind}),
	}})
}

func TestGoldenSearch(t *testing.T) {
	s := start(t, host(t), 80, folder.Kind, false)
	s.Press("S")
	s.Golden("empty-80-en")
	s.Type("conf")
	s.Golden("found-80-en")
	s.Press("L")
	s.Has("confL")
	s.Press("backspace", "tab")
	s.Command("language")
	s.Golden("found-80-de")
	s = start(t, host(t), 120, search.Kind, false)
	s.Type("config go")
	s.Golden("preview-120-en")
	s.Type("zzz")
	s.Has("0 of 11")
}

func TestOpeningResults(t *testing.T) {
	s := start(t, host(t), 100, folder.Kind, false)
	s.Press("S")
	s.Type("main go")
	s.Press("enter")
	s.Has("main.go · web1", "package main")
	s.Lacks("find in app")

	s = start(t, host(t), 100, search.Kind, false)
	s.Type("config")
	s.Press("down", "tab", "t")
	s.Has("find in app", "package main")
	s.Press("ctrl+pgup", "O")
	s.Has("> [ ]   config.go", "web1 / srv / app / src")

	s = start(t, host(t), 100, search.Kind, false)
	s.Type("config/")
	s.Press("backspace", "enter")
	s.Has("main.yaml", "web1 / srv / app / config")
	s = start(t, host(t), 100, search.Kind, false)
	s.Type("linked")
	s.Press("enter")
	s.Has("web1 / srv / app / src / linked", "main.yaml")
}

func TestTypingAndMoving(t *testing.T) {
	s := start(t, host(t), 80, search.Kind, false)
	s.Type("reader x")
	s.Has("0 of 11")
	s.Press("backspace", "backspace", "home")
	s.Type("config ")
	s.Has("Find: config reader", "> src/very/deeply/nested/configuration reader.go", "1 of 11")
	for range len("config ") {
		s.Press("backspace")
	}
	s.Press("end")
	for range len("reader") {
		s.Press("backspace")
	}
	s.Has("11 of 11", "> src/")
	s.Press("tab", "end", "home", "/")
	s.Type("md")
	s.Has("> README.md")
	narrow := start(t, host(t), 40, search.Kind, false)
	narrow.Type("reader")
	narrow.Has("> …deeply/nested/configuration reader.go")
	s.Has("> README.md")
	s.Press("esc")
	s.Click("README.md")
	s.Lacks("# App")
	s.DoubleClick("README.md")
	s.Has("# App")
}

func TestQueryHasTheKeysOfATextField(t *testing.T) {
	s := start(t, host(t), 80, search.Kind, false)
	s.Type("reader")
	s.Press("ctrl+c")
	if s.Quit || s.Raw != "" {
		t.Errorf("ctrl+c without a selection: quit %v, copied %q", s.Quit, s.Raw)
	}
	s.Press("ctrl+a", "ctrl+x")
	s.Has("11 of 11")
	if s.Raw == "" {
		t.Error("nothing is cut")
	}
	s.Press("ctrl+v")
	s.Has("Find: reader", "1 of 11")
	s.Press("ctrl+z")
	s.Lacks("Find: reader")
	s.Press("ctrl+y")
	s.Has("Find: reader")
	s.Press("ctrl+a")
	s.Type("md")
	s.Has("Find: md", "1 of 11")
	s.Press("ctrl+z", "ctrl+z")
	s.Has("Find: reader")
}

func TestLeftOut(t *testing.T) {
	s := start(t, host(t), 80, search.Kind, false)
	s.Type("config")
	s.Lacks(".ci/config.yaml", "node_modules")
	s.Press("tab", ".")
	s.Has(".ci/config.yaml", "with hidden ones")
	s.Press("I")
	s.Has("node_modules/config.js", "with ignored ones")
	s.Press(".", "I")
	s.Lacks(".ci/config.yaml", "node_modules")
}

// TestResultsComeWhileReading holds one folder back.
func TestResultsComeWhileReading(t *testing.T) {
	f := host(t)
	hold := make(chan struct{})
	f.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/srv/app/src" {
			select {
			case <-hold:
			case <-ctx.Done():
			}
		}
		return nil
	}
	s := start(t, f, 80, search.Kind, true)
	s.Type("main")
	s.WaitFor("config/main.yaml")
	s.Has("still reading")
	s.Lacks("src/main.go")
	close(hold)
	s.WaitFor("src/main.go")
	for strings.Contains(s.Text(), "still reading") {
		s.Receive()
	}

	f = host(t)
	f.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/srv/app/src" {
			<-ctx.Done()
		}
		return nil
	}
	s = start(t, f, 80, search.Kind, true)
	s.Type("main")
	s.WaitFor("config/main.yaml")
	s.Press("esc")
	s.Has("stopped, not everything was read", "config/main.yaml")
}

func TestUnreachable(t *testing.T) {
	f := host(t)
	f.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList {
			return fsys.ErrPermission
		}
		return nil
	}
	s := start(t, f, 80, search.Kind, false)
	s.Has("You have no permission for this.")
	f.Before = nil
	s.Press("tab", "R")
	s.Has("README.md")
}

func TestManyResults(t *testing.T) {
	f := host(t)
	names := make([]string, 3000)
	for i := range names {
		names[i] = fmt.Sprintf("part-%04d", i)
	}
	must(t, f.Fill("/srv/app/config", names))
	s := start(t, f, 80, search.Kind, false)
	began := time.Now()
	s.Type("part")
	s.Has("3000 of 3011", "the best 1000 show", "config/part-0000")
	if d := time.Since(began); d > 5*time.Second {
		t.Errorf("typing took %v", d)
	}
}

// TestMarkedResultIsGone lets Git say late that the result a person has marked is ignored.
func TestMarkedResultIsGone(t *testing.T) {
	const gone = "The marked result is no longer in the list."
	f := host(t)
	s := start(t, f, 80, search.Kind, false)
	s.Type("config")
	s.Press("down", "tab")
	s.Has("> src/config.go")
	must(t, f.Remove(t.Context(), "/srv/app/src/config.go"))
	s.Press("R")
	s.Has("config/main.yaml")
	s.Lacks("src/config.go", "> ")
	for _, key := range []string{"enter", "O"} {
		s.Press(key)
		s.Has(gone, "find in app")
	}
	must(t, f.Create(t.Context(), "/srv/app/src/config.go", 0o644, strings.NewReader("package main\n")))
	s.Press("R")
	s.Has("> src/config.go")
	must(t, f.Remove(t.Context(), "/srv/app/src/config.go"))
	s.Press("R", "down")
	s.Has("> config/")
	s.Wait(kit.ToastDuration)
	s.Lacks(gone)
	s.Press("R", "O")
	s.Has("> [ ]   config/", "web1 / srv / app")

	// Another query starts over, as does one the person has not moved in.
	s = start(t, f, 80, search.Kind, false)
	s.Type("main")
	s.Press("down")
	s.Type(" yaml")
	s.Has("> config/main.yaml")
}
