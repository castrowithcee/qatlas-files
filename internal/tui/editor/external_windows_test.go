package editor_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/exteditor"

	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// With these this test program stands for an editor, which notes its copy and may change it.
const (
	editsEnv = "QFILES_TEST_EDITS"
	logEnv   = "QFILES_TEST_LOG"
)

// special is a name with what a shell would read.
const special = "a b & 100% [1] ü.txt"

func TestMain(m *testing.M) {
	does := os.Getenv(editsEnv)
	if does == "" {
		os.Exit(m.Run())
	}
	file := os.Args[len(os.Args)-1]
	content, err := os.ReadFile(file)
	if err == nil && does == "change" {
		err = os.WriteFile(file, append(content, "added\n"...), 0o600)
	}
	if err == nil {
		err = os.WriteFile(os.Getenv(logEnv), []byte(file), 0o600)
	}
	if err != nil {
		os.Exit(1)
	}
}

// startWindows opens the folder /srv. The external editor and the program "Editor" are this test program, which does as
// does says. The default program of Windows is never started.
func startWindows(t *testing.T, files fsys.FS, does, config string) *outside {
	t.Helper()
	o := &outside{t: t, copies: &external.Copies{}, dir: t.TempDir()}
	t.Cleanup(o.copies.Close)
	o.log = filepath.Join(o.dir, "log")
	o.copies.Launch = func(path string) error { return os.WriteFile(o.log, []byte(path), 0o600) }
	self, err := os.Executable()
	must(t, err)
	for key, value := range map[string]string{editsEnv: does, logEnv: o.log, "TMP": t.TempDir(), "VISUAL": "", "EDITOR": ""} {
		t.Setenv(key, value)
	}
	connect := func(context.Context, string) (fsys.FS, error) { return files, nil }
	kept := tuitest.Store(t, t.TempDir())
	config = "version: 2\n" + config + "editor: '\"" + self + "\"'\nopen_with:\n  - {name: Editor, command: '\"" + self + "\"'}\n"
	must(t, os.WriteFile(kept.Config.Path(), []byte(config), 0o600))
	unsaved := recovery.New(filepath.Join(t.TempDir(), "unsaved"), newVault(t))
	t.Cleanup(unsaved.Close)
	// The kit has no editor on Windows.
	edit := func(exteditor.Request) (tea.Cmd, error) { return nil, exteditor.ErrUnsupported }
	o.Screen = tuitest.NewAsync(t, tuitest.Plain, 100, 30, tui.Options{Start: tui.Target{Kind: folder.Kind, Path: "/srv"}, Store: kept,
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: kept.FolderView}),
			editor.Area(editor.Options{Connect: connect, Folder: folder.Kind, Unsaved: unsaved, Copies: o.copies, Config: kept.Config, Edit: edit,
				Exec: func(c tea.ExecCommand, done tea.ExecCallback) tea.Cmd { return func() tea.Msg { return done(c.Run()) } }})}})
	o.WaitFor("> [ ]   ")
	return o
}

// copied is the copy the program or the launcher got, under the name of the file.
func (o *outside) copied(name string) string {
	o.t.Helper()
	at := string(o.waitStart())
	if filepath.Base(at) != name {
		o.t.Errorf("the program got %q, want the name %q", at, name)
	}
	return at
}

func TestExternalEditorOnWindows(t *testing.T) {
	f := device(t, map[string]string{"/srv/" + special: "one\n"})
	o := startWindows(t, f, "change", outsideFirst)
	o.Press("enter")
	o.WaitFor("Saved: ")
	if got := content(t, f, "/srv/"+special); got != "one\nadded\n" {
		t.Errorf("the file holds %q", got)
	}
	if _, err := os.Stat(filepath.Dir(o.copied(special))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the copy is left: %v", err)
	}
}

// Both a program and the default program of Windows may return while the person still works on the copy.
func TestProgramThatReturnsAtOnceOnWindows(t *testing.T) {
	for _, program := range []string{"Editor", "Windows default program"} {
		f := device(t, map[string]string{"/srv/" + special: "one\n"})
		o := startWindows(t, f, "look", "")
		o.openWith(program)
		o.WaitFor("take over")
		must(t, os.WriteFile(o.copied(special), []byte("later\n"), 0o600))
		o.Press("y")
		o.WaitFor("Saved: ")
		if got := content(t, f, "/srv/"+special); got != "later\n" {
			t.Errorf("%s: the file holds %q", program, got)
		}
	}
}

func TestDefaultProgramRefusesWhatWouldRun(t *testing.T) {
	f := device(t, map[string]string{"/srv/a.bat": "@echo off\n"})
	o := startWindows(t, f, "look", "")
	o.openWith("Windows default program")
	o.WaitFor("Windows would run a.bat")
	if noted, _ := os.ReadFile(o.log); strings.TrimSpace(string(noted)) != "" {
		t.Errorf("it started %q", noted)
	}
}
