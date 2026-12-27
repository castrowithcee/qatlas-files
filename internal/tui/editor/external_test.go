package editor_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/exteditor"

	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// outside is a start of qfiles beside programs of the user.
type outside struct {
	*tuitest.Screen
	t      *testing.T
	copies *external.Copies
	// dir holds the programs and the copies, and log names each copy with its content.
	dir, log string
	// edits counts how often the editor of the kit ran.
	edits int
	// during, where not nil, happens while that editor runs.
	during func()
	// refuse, where not nil, is what that editor says in place of running.
	refuse error
}

// startOutside opens the folder /srv. The program "change" appends a line to its copy, "look" does nothing, "fail"
// changes the copy and fails, and every one of them notes what it got.
func startOutside(t *testing.T, files fsys.FS, config string) *outside {
	t.Helper()
	return beginOutside(t, files, config, tuitest.NewAsync)
}

func beginOutside(t *testing.T, files fsys.FS, config string, start func(*testing.T, tui.Terminal, int, int, tui.Options) *tuitest.Screen) *outside {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	o := &outside{t: t, copies: &external.Copies{}, dir: t.TempDir()}
	o.log = filepath.Join(o.dir, "log")
	bin := filepath.Join(o.dir, "bin")
	must(t, os.Mkdir(bin, 0o700))
	must(t, os.Mkdir(filepath.Join(o.dir, "tmp"), 0o700))
	for name, then := range map[string]string{"change": `printf 'added\n' >>"$1"`, "look": ":", "fail": `printf 'added\n' >>"$1"; exit 3`,
		"binary": `printf '\000' >>"$1"`, "wait": `until [ -e ` + o.dir + `/go ]; do sleep 0.02; done; printf '\001' >>"$1"`} {
		script := "#!/bin/sh\necho \"$0 $1\" >>" + o.log + "\ncat \"$1\" >>" + o.log + "\necho >>" + o.log + "\n" + then + "\n"
		must(t, os.WriteFile(filepath.Join(bin, name), []byte(script), 0o700))
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("TMPDIR", filepath.Join(o.dir, "tmp"))
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "change")

	connect := func(context.Context, string) (fsys.FS, error) { return files, nil }
	kept := tuitest.Store(t, t.TempDir())
	must(t, os.WriteFile(kept.Config.Path(), []byte("version: 2\n"+config), 0o600))
	unsaved := recovery.New(filepath.Join(t.TempDir(), "unsaved"), newVault(t))
	t.Cleanup(unsaved.Close)
	// The kit hands the terminal over only in a real program, so this runs its editor in its place.
	edit := func(r exteditor.Request) (tea.Cmd, error) {
		if o.refuse != nil {
			return nil, o.refuse
		}
		if strings.ContainsRune(string(r.Text), 0) {
			return nil, exteditor.ErrBinary
		}
		o.edits++
		file := filepath.Join(r.Dir, "copy")
		must(t, os.WriteFile(file, r.Text, 0o600))
		return func() tea.Msg {
			err := exec.Command(r.Editor.Path, append(r.Editor.Args, file)...).Run()
			text, _ := os.ReadFile(file)
			must(t, os.Remove(file))
			if o.during != nil {
				o.during()
			}
			switch {
			case err != nil:
				return exteditor.FailedMsg{Err: err}
			case string(text) == string(r.Text):
				return exteditor.UnchangedMsg{}
			}
			return exteditor.ChangedMsg{Text: text}
		}, nil
	}
	o.Screen = start(t, tuitest.Plain, 100, 30, tui.Options{Start: tui.Target{Kind: folder.Kind, Path: "/srv"}, Store: kept, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: kept.FolderView}), viewer.Area(viewer.Options{Connect: connect}),
		editor.Area(editor.Options{Connect: connect, Folder: folder.Kind, Unsaved: unsaved, Copies: o.copies, Config: kept.Config, Edit: edit,
			Exec: func(c tea.ExecCommand, done tea.ExecCallback) tea.Cmd { return func() tea.Msg { return done(c.Run()) } }})}})
	o.WaitFor("> [ ]   a")
	return o
}

// started returns what the programs noted: the names of those that ran, and that they left no copy.
func (o *outside) started(want ...string) string {
	o.t.Helper()
	noted, _ := os.ReadFile(o.log)
	var ran []string
	for line := range strings.Lines(string(noted)) {
		name, at, ok := strings.Cut(strings.TrimSpace(line), " /")
		if !ok || !strings.HasPrefix(name, o.dir) {
			continue
		}
		ran = append(ran, filepath.Base(name))
		if _, err := os.Stat(filepath.Dir("/" + at)); !errors.Is(err, os.ErrNotExist) {
			o.t.Errorf("the copy /%s is left: %v", at, err)
		}
	}
	if fmt.Sprint(ran) != fmt.Sprint(want) {
		o.t.Errorf("%v ran, want %v", ran, want)
	}
	return string(noted)
}

const outsideFirst = "standard_editor: external\n"

func TestGoldenOpenWith(t *testing.T) {
	o := beginOutside(t, device(t, map[string]string{"/srv/a.png": "\x89PNG\x00"}), programs+"editor: nano -w\n", tuitest.New)
	for _, lang := range []string{"en", "de"} {
		o.Press("j")
		o.Golden("openwith-100-" + lang)
		o.Press("esc")
		o.Command("language")
	}
}

func TestExternalEditorIsTheStandard(t *testing.T) {
	f := device(t, map[string]string{"/srv/a": "\xef\xbb\xbfone\r\n"})
	o := startOutside(t, f, outsideFirst)
	o.Press("enter")
	o.WaitFor("Saved: a")
	o.Lacks("[✎ a")
	if got := content(t, f, "/srv/a"); got != "\xef\xbb\xbfone\r\nadded\n" {
		t.Errorf("the file holds %q", got)
	}
	// The viewer comes to the same editor, and a new file begins in it too.
	o.WaitFor("14 B")
	o.Press("W")
	o.WaitFor("  2  added")
	o.Press("e")
	o.WaitFor("Saved: a")
	o.WaitFor("  3  added") // the viewer shows what is in the file now
	o.Press("ctrl+]")
	o.Press("f7")
	o.Type("new")
	o.Press("enter")
	o.WaitFor("Saved: new")
	if got := content(t, f, "/srv/new"); got != "added\n" {
		t.Errorf("the new file holds %q", got)
	}
	o.started("change", "change", "change")
	if o.edits != 3 {
		t.Errorf("the kit ran %d editors", o.edits)
	}
}

func TestExternalEditorWithoutAChange(t *testing.T) {
	for command, want := range map[string]string{"look": "Nothing changed: a", "fail": "fail failed, and a stays as it was"} {
		f := device(t, map[string]string{"/srv/a": "one\n"})
		o := startOutside(t, f, outsideFirst+"editor: "+command+"\n")
		o.Press("enter")
		o.WaitFor(want)
		o.started(command)
		if got := content(t, f, "/srv/a"); got != "one\n" {
			t.Errorf("%s: the file holds %q", command, got)
		}
	}
}

// What cannot be saved goes on in the editor of qfiles, so that nothing is lost.
func TestExternalEditorMeetsAConflict(t *testing.T) {
	f := device(t, map[string]string{"/srv/a": "one\n"})
	o := startOutside(t, f, outsideFirst)
	o.during = func() { put(t, f, "/srv/a", "outside\n") }
	o.Press("enter")
	o.WaitFor("a has changed since it was read.")
	o.Has("- 1  outside", "+ 1  one")
	if got := content(t, f, "/srv/a"); got != "outside\n" {
		t.Errorf("the file holds %q", got)
	}
	o.Press("esc")
	o.WaitFor("Not saved.")
	o.Has("2 added", "a ●")
	o.Press("ctrl+s")
	o.WaitFor("a has changed since it was read.")
	o.Press("e")
	o.WaitFor("Saved: a")
	if got := content(t, f, "/srv/a"); got != "one\nadded\n" {
		t.Errorf("the file holds %q", got)
	}
	o.started("change")
}

// openWith chooses a program for the marked file.
func (o *outside) openWith(program string) {
	o.t.Helper()
	o.Press("j")
	o.WaitFor("external editor")
	o.Click(program)
}

// waitStart takes messages until a program has noted something.
func (o *outside) waitStart() (noted []byte) {
	o.t.Helper()
	for end := time.Now().Add(testwait.Scaled(10 * time.Second)); len(noted) == 0; noted, _ = os.ReadFile(o.log) {
		if time.Now().After(end) {
			o.t.Fatal("no program starts")
		}
		o.Drain()
	}
	return noted
}

const programs = `open_with:
  - {name: Painter, command: change, files: ["*.PNG"], terminal: true}
  - {name: Window, command: look, files: ["*.png"]}
  - {name: Slow, command: wait, files: ["*.png"]}
  - {name: Pager, command: fail, view_only: true, terminal: true}
  - {name: Viewer, command: look, view_only: true}
  - {name: Missing, command: no-such-program}
`

func TestOpenWith(t *testing.T) {
	f := device(t, map[string]string{"/srv/a.png": "\x89PNG\x00", "/srv/b.txt": "text\n"})
	o := startOutside(t, f, programs)
	o.openWith("Painter")
	o.WaitFor("Saved: a.png")
	if got := content(t, f, "/srv/a.png"); got != "\x89PNG\x00added\n" {
		t.Errorf("the file holds %q", got)
	}
	o.WaitFor(" 11 B")
	o.openWith("Missing")
	o.WaitFor("This program cannot start")
	o.openWith("Pager")
	o.WaitFor("Pager failed")
	o.started("change", "fail")

	o.Press("down", "j")
	o.WaitFor("Pager")
	o.Lacks("Painter", "Window")
	o.Click("editor of qfiles")
	o.WaitFor("line 1, column 1")
	if got := content(t, f, "/srv/b.txt"); got != "text\n" || o.edits != 0 {
		t.Errorf("the file holds %q after %d editors", got, o.edits)
	}
}

// A program that ends at once may have handed the copy to one that runs already.
func TestProgramThatEndsAtOnce(t *testing.T) {
	f := device(t, map[string]string{"/srv/a.png": "\x89PNG\x00"})
	o := startOutside(t, f, programs)
	o.openWith("Window")
	o.WaitFor("Window ended at once.")
	noted, _ := os.ReadFile(o.log)
	_, copied, _ := strings.Cut(strings.SplitN(string(noted), "\n", 2)[0], " ")
	must(t, os.WriteFile(copied, []byte("painted\x00"), 0o600))
	o.Press("y")
	o.WaitFor("Saved: a.png")
	if got := content(t, f, "/srv/a.png"); got != "painted\x00" {
		t.Errorf("the file holds %q", got)
	}
	o.started("look")

	// What only shows the file may go on doing so until qfiles ends.
	must(t, os.Remove(o.log))
	o.WaitFor(" 8 B")
	o.openWith("Viewer")
	noted = o.waitStart()
	_, copied, _ = strings.Cut(strings.SplitN(string(noted), "\n", 2)[0], " ")
	if _, err := os.Stat(copied); err != nil {
		t.Error(err)
	}
	o.copies.Close()
	o.started("look")
}

func TestProgramBesideQfiles(t *testing.T) {
	f := device(t, map[string]string{"/srv/a.png": "\x89PNG\x00"})
	o := startOutside(t, f, programs)
	o.openWith("Slow")
	o.waitStart()
	o.openWith("Slow")
	o.Has("This file is open in a program already.")
	o.Press("q")
	o.Has("Slow has /srv/a.png open")
	o.Press("esc")
	put(t, f, "/srv/a.png", "outside\x00")
	must(t, os.WriteFile(filepath.Join(o.dir, "go"), nil, 0o600))
	o.WaitFor("a.png has changed since it was read.")
	o.Press("y")
	o.WaitFor("Saved: a.png")
	if got := content(t, f, "/srv/a.png"); got != "\x89PNG\x00\x01" {
		t.Errorf("the file holds %q", got)
	}
	o.started("wait")
}

// Whoever is logged in as root gets the editor as root, which the kit refuses.
func TestExternalEditorAsRoot(t *testing.T) {
	f := device(t, map[string]string{"/srv/a": "one\n"})
	o := startOutside(t, f, outsideFirst)
	o.refuse = exteditor.ErrRoot
	o.Press("enter")
	o.WaitFor("Saved: a")
	if got := content(t, f, "/srv/a"); got != "one\nadded\n" {
		t.Errorf("the file holds %q", got)
	}
	o.started("change")
}

func TestExternalEditorThatIsMissing(t *testing.T) {
	o := startOutside(t, device(t, map[string]string{"/srv/a": "one\n"}), outsideFirst+"editor: no-such-program\n")
	o.Press("enter")
	o.WaitFor("This program cannot start")
	o.WaitFor("line 1, column 1")
}

func TestCopyOfAProtectedFile(t *testing.T) {
	f := device(t, map[string]string{"/srv/a": "one\n"})
	o := startOutside(t, rootOnly{f}, outsideFirst)
	o.Press("enter")
	if runtime.GOOS != "linux" {
		o.WaitFor("no folder in memory")
		o.WaitFor("line 1, column 1")
		o.started()
		return
	}
	o.WaitFor("Saved: a")
	if noted := o.started("change"); !strings.Contains(noted, " /dev/shm/") {
		t.Errorf("the copy was elsewhere:\n%s", noted)
	}
}
