package commands_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/commands"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fakeShell stands for a program at the terminal.
type fakeShell struct {
	run func() error
}

func (f fakeShell) Run() error        { return f.run() }
func (fakeShell) SetStdin(io.Reader)  {}
func (fakeShell) SetStdout(io.Writer) {}
func (fakeShell) SetStderr(io.Writer) {}

// exec runs a program as the runtime would, without a terminal.
func exec(c tea.ExecCommand, done tea.ExecCallback) tea.Cmd {
	return func() tea.Msg { return done(c.Run()) }
}

// screenWith is a screen with the store behind it and the place of its snippets.
type screenWith struct {
	*tuitest.Screen
	keep *store.Store
	file string
}

func start(t *testing.T, files fsys.FS, dir string, shell func(host, dir string) (tea.ExecCommand, error), async bool) *tuitest.Screen {
	t.Helper()
	s, _ := startKeeping(t, files, dir, shell, async)
	return s
}

func startKeeping(t *testing.T, files fsys.FS, dir string, shell func(host, dir string) (tea.ExecCommand, error), async bool,
	prepare ...func(*store.Store)) (*tuitest.Screen, *store.Store) {
	t.Helper()
	return startOn(t, tuitest.Plain, files, dir, shell, async, prepare...)
}

// startOn is startKeeping at the terminal term.
func startOn(t *testing.T, term tui.Terminal, files fsys.FS, dir string, shell func(host, dir string) (tea.ExecCommand, error), async bool,
	prepare ...func(*store.Store)) (*tuitest.Screen, *store.Store) {
	t.Helper()
	connect := func(context.Context, string) (fsys.FS, error) { return files, nil }
	keep := tuitest.Store(t, t.TempDir())
	for _, p := range prepare {
		p(keep)
	}
	opts := tui.Options{Store: keep, Leave: func(string) {}, Start: tui.Target{Path: dir}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: keep.FolderView}),
		commands.Area(commands.Options{Connect: connect, Exec: exec,
			Snippets: keep.Snippets, Draft: keep.SnippetDraft, Forget: keep.Forget,
			Shell: func(_ context.Context, host, dir string) (tea.ExecCommand, error) { return shell(host, dir) }})}}
	if async {
		return tuitest.NewAsync(t, term, 80, 24, opts), keep
	}
	return tuitest.New(t, term, 80, 24, opts), keep
}

func host(t *testing.T) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/srv", 0o755))
	for _, name := range []string{"/srv/a b.txt", "/srv/-rf"} {
		must(t, f.Create(t.Context(), name, 0o644, strings.NewReader("")))
	}
	return f
}

func TestShellComesBackToAFreshFolder(t *testing.T) {
	f := host(t)
	var opened string
	s := start(t, f, "/srv", func(host, dir string) (tea.ExecCommand, error) {
		opened = host + ":" + dir
		return fakeShell{func() error { return f.Mkdir(t.Context(), "/srv/made in the shell", 0o755) }}, nil
	}, false)
	s.Press("$")
	if opened != ":/srv" {
		t.Errorf("the shell opened at %q", opened)
	}
	s.Has("made in the shell", "a b.txt")
}

func TestShellThatDoesNotStart(t *testing.T) {
	for _, shell := range []func(string, string) (tea.ExecCommand, error){
		func(string, string) (tea.ExecCommand, error) { return nil, errors.New("no way there") },
		func(string, string) (tea.ExecCommand, error) {
			return fakeShell{func() error { return errors.New("no way there") }}, nil
		},
	} {
		s := start(t, host(t), "/srv", shell, false)
		s.Press("$")
		s.Has("The shell did not start: no way there", "a b.txt")
	}
}

func TestCommandOnTheSelection(t *testing.T) {
	f := host(t)
	var ran fsys.Command
	f.Command = func(_ context.Context, c fsys.Command) (int, error) {
		if c.Args[0] != "sh" || len(c.Args) < 4 {
			return 1, nil
		}
		ran = c
		_, err := io.WriteString(c.Stdout, "\x1b[31mfirst\x1b[0m\nsecond \x07line\n")
		return 2, err
	}
	s := start(t, f, "/srv", nil, false)
	s.Press("space", "down", "space", "!")
	s.Has("Command in /srv", "(2)", "/srv/a b.txt", "/srv/-rf")
	s.Type("wc -l {}")
	s.Press("enter")
	s.Has("$ wc -l {}", "first", "second line", "Ended with code 2.")
	if want := []string{"sh", "-c", `wc -l "$@"`, "sh", "/srv/-rf", "/srv/a b.txt"}; !slices.Equal(ran.Args, want) || ran.Dir != "/srv" {
		t.Errorf("ran %q in %s", ran.Args, ran.Dir)
	}
	stamp := regexp.MustCompile(`\d\d:\d\d:\d\d first`)
	for i, way := range []func(){func() {}, func() { s.Press("T") }, func() { s.Click("T timestamps") }} {
		if way(); stamp.MatchString(s.Text()) != (i == 1) {
			t.Errorf("step %d: the times are wrong:\n%s", i, s.Text())
		}
	}
	s.Has("following  lines 1-2 of 2")
	s.Press("L")
	s.Has("paused  lines 1-2 of 2")
	s.Press("/", "s")
	s.Has("/ s", "2 matches")
	s.Press("esc")
	ran = fsys.Command{}
	s.Press("ctrl+r")
	if len(ran.Args) != 6 {
		t.Errorf("once more ran %q", ran.Args)
	}
	s.Press("t")
	s.Has("a b.txt")
}

func TestCommandOnWindows(t *testing.T) {
	f := host(t)
	f.Windows = true
	var ran []string
	f.Command = func(_ context.Context, c fsys.Command) (int, error) { ran = c.Args; return 0, nil }
	s := start(t, f, "/srv", nil, false)
	s.Press("!")
	s.Type(`Write-Output "{}"`)
	s.Press("enter")
	s.Has("Write {} without quotes")
	s.Press("!")
	s.Type("Write-Output {}")
	s.Press("enter")
	s.Has("$ Write-Output {}", "Ended with code 0.")
	if !slices.Contains(ran, fsys.PowerShell) || slices.Contains(ran, "sh") || strings.Contains(strings.Join(ran, " "), "-rf") {
		t.Errorf("ran %q", ran)
	}
}

func TestQuotedPlaceholderIsRefused(t *testing.T) {
	s := start(t, host(t), "/srv", nil, false)
	s.Press("!")
	s.Type(`cat "{}"`)
	s.Press("enter")
	s.Has("Write {} without quotes", "a b.txt")
}

// TestStop runs a real command that does not end by itself.
func TestStop(t *testing.T) {
	dir := t.TempDir()
	must(t, os.WriteFile(filepath.Join(dir, "entry.txt"), nil, 0o600))
	s := start(t, local.New(), fsys.ParsePath(dir), nil, true)
	s.WaitFor("entry.txt")
	s.Press("!")
	// PowerShell knows both words as well.
	s.Type("echo begun; sleep 600")
	s.Press("enter")
	s.WaitFor("begun")
	s.Has("Running…")
	s.Press("esc")
	s.Has("Running…")
	s.WaitFor("Stopped.")
}

func TestGoldenOutput(t *testing.T) {
	f := host(t)
	f.Command = func(_ context.Context, c fsys.Command) (int, error) {
		if len(c.Args) < 4 {
			return 1, nil
		}
		for i := range 30 {
			fmt.Fprintf(c.Stdout, "line %d\n", i)
		}
		return 0, nil
	}
	s := start(t, f, "/srv", nil, false)
	s.Press("!")
	s.Golden("ask-80-en")
	s.Type("seq 30")
	s.Press("enter")
	s.Golden("output-80-en")
	s.Command("language")
	s.Golden("output-80-de")
}

func TestLastFolder(t *testing.T) {
	f := host(t)
	must(t, f.Mkdir(t.Context(), "/srv/sub", 0o755))
	s := start(t, f, "/srv", nil, false)
	s.Press("enter", "q")
	if got := s.LastFolder(); !s.Quit || got != "/srv/sub" {
		t.Errorf("the shell goes to %q", got)
	}
	s = start(t, f, "/srv", nil, false)
	s.Press("g", "end")
	for range len("/srv/") {
		s.Press("backspace")
	}
	s.Type("web1:/srv/sub")
	s.Press("enter")
	s.Has("web1 / srv / sub")
	s.Press("q")
	if got := s.LastFolder(); got != "/srv" {
		t.Errorf("with a remote folder open the shell goes to %q", got)
	}
	s = start(t, f, "/srv", nil, false)
	s.Press("enter", "Q")
	if got := s.LastFolder(); !s.Quit || got != "" {
		t.Errorf("the shell goes to %q", got)
	}
}
