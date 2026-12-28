package editor_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/uiprefs"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/guard"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	guardtab "github.com/castrowithcee/qatlas-files/internal/tui/guard"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	conf   = "/srv/app.yaml"
	config = "# Where the service listens.\nlisten:\n  host: 127.0.0.1\n  port: 8080\n"
)

var when = time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func device(t *testing.T, files map[string]string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/srv", 0o755))
	for name, content := range files {
		put(t, f, name, content)
	}
	return f
}

// put writes content as another program would.
func put(t *testing.T, f *memfs.FS, name, content string) {
	t.Helper()
	must(t, f.Create(t.Context(), name+".new", 0o644, strings.NewReader(content)))
	must(t, f.SetModTime(t.Context(), name+".new", when))
	must(t, f.RenameOver(t.Context(), name+".new", name))
}

func content(t *testing.T, f *memfs.FS, name string) string {
	t.Helper()
	h, err := f.Open(t.Context(), name)
	must(t, err)
	info, err := h.Stat(t.Context())
	must(t, err)
	data, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(t.Context(), h), 0, info.Size))
	must(t, err)
	return string(data)
}

func options(t *testing.T, files fsys.FS, at tui.Target) tui.Options {
	connect := func(context.Context, string) (fsys.FS, error) { return files, nil }
	kept := tuitest.Store(t, t.TempDir())
	unsaved := recovery.New(filepath.Join(t.TempDir(), "unsaved"), newVault(t))
	t.Cleanup(unsaved.Close)
	return tui.Options{Start: at, Store: kept, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: kept.FolderView}),
		viewer.Area(viewer.Options{Connect: connect}), editor.Area(editor.Options{Connect: connect, Folder: folder.Kind, Unsaved: unsaved, Every: time.Millisecond})}}
}

func show(t *testing.T, files fsys.FS, name string, width, height int) *tuitest.Screen {
	t.Helper()
	return tuitest.New(t, tuitest.Plain, width, height, options(t, files, tui.Target{Kind: editor.Kind, Path: name}))
}

// showAsync is show for a save that asks something.
func showAsync(t *testing.T, files fsys.FS, name string) *tuitest.Screen {
	t.Helper()
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 30, options(t, files, tui.Target{Kind: editor.Kind, Path: name}))
	s.WaitFor("line 1, column 1")
	return s
}

func clear(s *tuitest.Screen, n int) {
	s.Press("end")
	for range n {
		s.Press("backspace")
	}
}

func TestGolden(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	for _, width := range []int{60, 80, 120} {
		s := show(t, f, conf, width, 20)
		s.Golden(fmt.Sprintf("text-%d-en", width))
		s.Type("x")
		s.Press("f9", "esc") // the letter L would be text
		s.Golden(fmt.Sprintf("changed-%d-en", width))
	}
	show(t, f, "/srv/new.txt", 80, 20).Golden("new-80-en")
	s := show(t, f, conf, 80, 20)
	s.Press("f6")
	s.Golden("saveas-80-en")
}

func TestGoldenConflict(t *testing.T) {
	for lang, first := range map[string]string{"en": "line 1, column 1", "de": "Zeile 1, Spalte 1"} {
		f := device(t, map[string]string{conf: config})
		opts := options(t, f, tui.Target{Kind: editor.Kind, Path: conf})
		must(t, opts.Store.Appearance.Update(func(a *store.Appearance) error {
			a.Language = map[string]string{"en": uiprefs.LanguageEnglish, "de": uiprefs.LanguageGerman}[lang]
			return nil
		}))
		s := tuitest.NewAsync(t, tuitest.Plain, 100, 30, opts)
		s.WaitFor(first)
		put(t, f, conf, strings.Replace(config, "8080", "9090", 1))
		s.Type("# mine ")
		s.Press("ctrl+s")
		s.WaitFor("port: 9090")
		s.Golden("conflict-100-" + lang)
	}
}

// quit leaves the editor through the action overview, since letters and ctrl+c belong to the text.
func quit(s *tuitest.Screen) {
	s.Press("f4", "/")
	s.Type("quit")
	s.Press("enter", "enter")
}

func TestSaving(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := show(t, f, conf, 100, 24)
	s.Has("this device /srv/app.yaml", "1 |# Where", "line 1, column 1")
	s.Press("down", "end", "enter")
	s.Type("a: q?:1") // letters of actions are text here
	s.Has("3 a: q?:1", "app.yaml ●")
	s.Press("ctrl+s")
	s.Has("Saved: app.yaml")
	s.Lacks("app.yaml ●")
	if got, want := content(t, f, conf), strings.Replace(config, "listen:\n", "listen:\na: q?:1\n", 1); got != want {
		t.Errorf("the file holds %q", got)
	}
	s.Press("alt+z")
	s.Has("app.yaml ●")
	s.Press("ctrl+]")
	s.Has("app.yaml has unsaved changes. Discard them?")
	s.Press("esc", "ctrl+c") // which only copies here
	s.Lacks("Some tabs have unsaved changes.")
	quit(s)
	s.Has("Some tabs have unsaved changes.", "app.yaml (this device)")
}

func TestDesktopKeys(t *testing.T) {
	s := show(t, device(t, map[string]string{conf: config}), conf, 100, 24)
	s.Press("ctrl+a", "ctrl+x")
	s.Lacks("Where the service listens")
	if s.Raw == "" {
		t.Error("nothing reached the clipboard")
	}
	s.Press("ctrl+v", "ctrl+v")
	if n := strings.Count(s.Text(), "Where the service listens"); n != 2 {
		t.Errorf("%d copies:\n%s", n, s.Text())
	}
	s.Press("ctrl+z", "ctrl+z")
	s.Lacks("Where the service listens")
	s.Press("ctrl+y")
	s.Has("Where the service listens")
}

func TestIndentFollowsTheFile(t *testing.T) {
	f := device(t, map[string]string{conf: config, "/srv/go": "a\n\tb\n", "/srv/new.yml": "a:\n", "/srv/four": "a\n    b\n"})
	for name, want := range map[string]string{conf: "  " + config, "/srv/go": "\ta\n\tb\n", "/srv/new.yml": "  a:\n", "/srv/four": "    a\n    b\n"} {
		show(t, f, name, 80, 20).Press("tab", "ctrl+s")
		if got := content(t, f, name); got != want {
			t.Errorf("%s holds %q", name, got)
		}
	}
}

// TestLanguageKeepsTheUndo switches while a text has changes.
func TestLanguageKeepsTheUndo(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := tuitest.New(t, tuitest.Plain, 120, 24, options(t, f, tui.Target{Path: conf}))
	s.Press("enter")
	s.Type("x")
	s.Press("ctrl+pgup")
	s.Command("language")
	s.Press("ctrl+pgdown")
	s.Has("Zeile 1, Spalte 2", "app.yaml ●")
	s.Press("alt+z")
	s.Lacks("app.yaml ●")
}

func TestConflictChoices(t *testing.T) {
	theirs := strings.Replace(config, "8080", "9090", 1)
	begin := func(t *testing.T) (*memfs.FS, *tuitest.Screen) {
		f := device(t, map[string]string{conf: config})
		s := showAsync(t, f, conf)
		put(t, f, conf, theirs)
		s.Type("#")
		s.Press("ctrl+s")
		s.WaitFor("app.yaml has changed since it was read.")
		s.Has("- 4    port: 9090", "+ 4    port: 8080", "+ 1  ## Where")
		return f, s
	}
	f, s := begin(t)
	s.Press("esc")
	s.WaitFor("Not saved.")
	s.Has("app.yaml ●", "#|# Where")
	if content(t, f, conf) != theirs {
		t.Error("the file was overwritten")
	}

	s.Press("ctrl+s")
	s.WaitFor("has changed")
	put(t, f, conf, theirs+"more: true\n")
	s.Press("e")
	s.WaitFor("more: true") // it asks once more
	s.Press("e")
	s.WaitFor("Saved: app.yaml")
	if got := content(t, f, conf); got != "#"+config {
		t.Errorf("the file holds %q", got)
	}

	f, s = begin(t)
	s.Press("l")
	s.WaitFor("port: 9090")
	s.Lacks("●", "#|# Where", "has changed")
	s.Type("#")
	s.Press("ctrl+s")
	s.WaitFor("Saved: app.yaml")
	if got := content(t, f, conf); got != "#"+theirs {
		t.Errorf("the file holds %q", got)
	}

	f, s = begin(t)
	s.Press("u")
	s.WaitFor("save as")
	s.WaitFor("/srv/app.yaml")
	clear(s, len(".yaml"))
	s.Type("2.yaml")
	s.Press("enter")
	s.WaitFor("Saved: app2.yaml")
	s.Has("this device /srv/app2.yaml")
	if content(t, f, conf) != theirs || content(t, f, "/srv/app2.yaml") != "#"+config {
		t.Error("the files hold something else")
	}
}

func TestGoneAndGrown(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := showAsync(t, f, conf)
	s.Type("#")
	must(t, f.Remove(t.Context(), conf))
	s.Press("ctrl+s")
	s.WaitFor("app.yaml is gone.")
	s.Lacks("reload, lose mine")
	s.Press("esc")
	s.WaitFor("Not saved.")
	s.Wait(kit.ToastDuration) // the next "Not saved." must not be this one
	if _, err := f.Stat(t.Context(), conf); !errors.Is(err, fsys.ErrNotExist) {
		t.Fatalf("the file came back: %v", err)
	}
	put(t, f, conf, strings.Repeat("x", 9<<20))
	s.Press("ctrl+s")
	s.WaitFor("does not overwrite it")
	s.Lacks("e overwrite", "make it again")
	s.Press("esc")
	s.WaitFor("Not saved.")
	must(t, f.Remove(t.Context(), conf))
	s.Press("ctrl+s")
	s.WaitFor("is gone")
	s.Press("e")
	s.WaitFor("Saved: app.yaml")
	if content(t, f, conf) != "#"+config {
		t.Error("the file holds something else")
	}
}

// TestTypingWhileSaving holds the host back, and a question that comes up then takes none of the keys.
func TestTypingWhileSaving(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	hold, reached := make(chan struct{}), make(chan struct{}, 9)
	var slow atomic.Bool
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpStat && slow.Load() {
			reached <- struct{}{}
			<-hold
		}
		return nil
	}
	s := showAsync(t, f, conf)
	slow.Store(true)
	s.Type("a")
	s.Press("ctrl+s")
	<-reached
	s.Has("saving…")
	s.Type("b")
	s.Press("ctrl+s")
	s.Has("Wait until the file is read or saved.")
	quit(s)
	s.Has("Some tabs have unsaved changes.", "saving /srv/app.yaml")
	s.Press("esc")
	slow.Store(false)
	close(hold)
	s.WaitFor("Saved: app.yaml")
	s.Has("app.yaml ●", "ab|# Where")
	if got := content(t, f, conf); got != "a"+config {
		t.Errorf("the file holds %q", got)
	}

	put(t, f, conf, "theirs\n")
	hold = make(chan struct{})
	slow.Store(true)
	s.Press("ctrl+s")
	<-reached
	s.Type("e")
	slow.Store(false)
	close(hold)
	s.WaitFor("question: F8")
	s.Type("e")
	s.Has("abee|# Where")
	if got := content(t, f, conf); got != "theirs\n" {
		t.Errorf("typing has overwritten the file with %q", got)
	}
	s.Wait(kit.ToastDuration) // the first save says the same
	s.Press("f8", "e")
	s.WaitFor("Saved: app.yaml")
	s.Has("app.yaml ●")
	if got := content(t, f, conf); got != "ab"+config {
		t.Errorf("the file holds %q", got)
	}
}

func TestFailedSaves(t *testing.T) {
	f := device(t, map[string]string{conf: strings.Repeat(config, 4000)})
	s := show(t, f, conf, 100, 24)
	s.Type("a")
	must(t, f.Chmod(t.Context(), conf, 0o444))
	s.Press("ctrl+s")
	s.Has("Not saved: You have no permission for this.", "app.yaml ●")
	must(t, f.Chmod(t.Context(), conf, 0o644))
	writes := 0
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpReplace {
			if writes++; writes > 2 {
				return fsys.ErrDisconnected
			}
		}
		return nil
	}
	s.Type("b")
	s.Press("ctrl+s")
	s.Has("Not saved: The connection to the host is lost.", "mix of old and new content", "Your whole text is still here", "ab|# Where")
	s.Press("alt+z")
	s.Has("mix of old and new", "a|# Where")
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpReplace {
			return fsys.ErrDeclined
		}
		return nil
	}
	put(t, f, conf, strings.Repeat(config, 4000))
	s.Press("ctrl+s")
	s.Has("Not saved.")
	s.Lacks("mix of")

	s = show(t, f, "/nowhere/file", 100, 24)
	s.Press("ctrl+s")
	s.Has("Not saved: The folder /nowhere does not exist.")
}

func TestNewFile(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := tuitest.New(t, tuitest.Plain, 120, 24, options(t, f, tui.Target{Path: "/srv"}))
	s.Press("f7")
	s.Has("write new file", "/srv/")
	s.Press("enter")
	s.Has("Name a file, not a folder.")
	s.Type("fresh")
	s.Press("enter")
	s.Has("this device /srv/fresh", "new file: ctrl+s creates it")
	s.Lacks("app.yaml ●")
	s.Press("ctrl+s")
	s.Has("Saved: fresh")
	s.Lacks("new file:")
	s.Press("ctrl+pgup")
	s.Has("> [ ]   app.yaml", "fresh")

	// The same path again, relative to the home, comes back to its tab.
	must(t, f.Symlink(t.Context(), "/srv", "/home/user/srv"))
	s.Press("f7")
	clear(s, len("/srv/"))
	s.Type("~/notes")
	s.Press("enter")
	s.Has("this device /home/user/notes")
	s.Type("text")
	s.Press("ctrl+pgup", "ctrl+pgup", "f7")
	clear(s, len("/srv/"))
	s.Type("~/notes")
	s.Press("enter")
	s.Has("this device /home/user/notes", "text")
	if n := strings.Count(strings.Split(s.Text(), "\n")[4], "notes"); n != 1 {
		t.Errorf("%d tabs:\n%s", n, s.Text())
	}
}

func TestNameIsTakenMeanwhile(t *testing.T) {
	f := device(t, nil)
	s := showAsync(t, f, conf)
	s.Type("mine")
	put(t, f, conf, "theirs\n")
	s.Press("ctrl+s")
	s.WaitFor("app.yaml exists already.")
	s.Has("- 1  theirs", "+ 1  mine (no line break)", "reload, lose mine")
	s.Press("esc")
	s.WaitFor("Not saved.")
	if content(t, f, conf) != "theirs\n" {
		t.Error("the file was overwritten")
	}
}

func TestSaveAs(t *testing.T) {
	f := device(t, map[string]string{conf: config, "/srv/other": "theirs\n", "/srv/third": "three\n"})
	s := tuitest.NewAsync(t, tuitest.Plain, 120, 30, options(t, f, tui.Target{Path: "/srv/third"}))
	s.WaitFor("> [ ]   third")
	s.Press("enter")
	s.WaitFor("line 1, column 1")
	s.Press("ctrl+pgup", "home", "enter")
	s.WaitFor("this device /srv/app.yaml")
	s.WaitFor("line 1, column 1")
	s.Type("#")
	s.Press("f6")
	clear(s, len("app.yaml"))
	s.Type("third")
	s.Press("enter")
	s.Has("Another tab edits this file.")
	clear(s, len("third"))
	s.Type("other")
	s.Press("enter")
	s.WaitFor("other exists already.")
	s.Has("- 1  theirs")
	s.Lacks("reload, lose mine")
	s.Press("esc")
	s.WaitFor("Not saved.")
	s.Has("this device /srv/app.yaml", "app.yaml ●")
	inode, _ := f.Inode("/srv/other")
	s.Press("f6")
	clear(s, len("app.yaml"))
	s.Type("other")
	s.Press("enter")
	s.WaitFor("other exists already.")
	s.Press("e")
	s.WaitFor("Saved: other")
	s.Has("this device /srv/other")
	s.Lacks("app.yaml ●")
	if now, _ := f.Inode("/srv/other"); now != inode || content(t, f, "/srv/other") != "#"+config || content(t, f, conf) != config {
		t.Error("the files hold something else")
	}
}

func TestReload(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := show(t, f, conf, 100, 30)
	s.Type("#")
	put(t, f, conf, "theirs\n")
	reload := func() {
		s.Press("f4")
		s.Press("/")
		s.Type("again and asks")
		s.Press("enter", "enter")
	}
	reload()
	s.Has("app.yaml has unsaved changes. Reload the file?")
	s.Press("y")
	s.Has("1 |theirs")
	s.Lacks("app.yaml ●")
	must(t, f.Remove(t.Context(), conf))
	reload()
	s.Has("Not reloaded: It does not exist.", "1 |theirs")
}

// TestWhatTheEditorCannotTake opens files from the list of the folder.
func TestWhatTheEditorCannotTake(t *testing.T) {
	f := device(t, map[string]string{"/srv/a.bin": "a\x00b", "/srv/b.txt": "Gr\xfc\xdfe aus einer alten Datei\n", "/srv/c.log": strings.Repeat("a line of a log\n", 600_000)})
	s := tuitest.New(t, tuitest.Plain, 120, 24, options(t, f, tui.Target{Path: "/srv"}))
	s.Press("enter")
	s.Has("a.bin is no text, so it shows as bytes.", "61 00 62")
	s.Lacks("editor")
	s.Press("ctrl+pgup", "down", "enter")
	s.Has("b.txt is not UTF-8, so it shows as bytes.", "47 72 fc df")
	// The viewer is open already, and its text gives way to bytes.
	s.Press("H")
	s.Has(`Gr\xfc\xdfe`)
	s.Press("e")
	s.Has("b.txt is not UTF-8", "47 72 fc df")
	s.Press("ctrl+pgup", "down", "enter")
	s.Has("c.log is larger than 8 MiB", "1  a line of a log")
	s.Press("f3")
	if n := strings.Count(s.Text(), "c.log"); n == 0 || strings.Contains(s.Text(), "✎") {
		t.Errorf("an editor stays open:\n%s", s.Text())
	}
}

// TestHandingOverInTheBackground goes to another tab while the file is still read.
func TestHandingOverInTheBackground(t *testing.T) {
	f := device(t, map[string]string{"/srv/a.bin": "a\x00b"})
	hold := make(chan struct{})
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpOpen {
			<-hold
		}
		return nil
	}
	opts := options(t, f, tui.Target{Path: "/srv"})
	s := tuitest.NewAsync(t, tuitest.Plain, 80, 24, opts)
	s.WaitFor("> [ ]   a.bin")
	s.Press("enter", "ctrl+pgup")
	s.Has("[▱ srv ×]", "✎ a.bin")
	close(hold)
	s.WaitFor("≡ a.bin")
	s.Has("[▱ srv ×]", "a.bin is no text")
	s.Lacks("✎ a.bin")
	s.Press("ctrl+pgdown")
	s.WaitFor("61 00 62")
}

func TestViewerAndEditor(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := tuitest.New(t, tuitest.Plain, 120, 24, options(t, f, tui.Target{Path: conf}))
	s.Press("W")
	s.Has("[≡ app.yaml", "1  # Where")
	s.Press("e")
	s.Has("[✎ app.yaml", "1 |# Where")
	s.Type("mine")
	s.Press("ctrl+pgup", "e")
	s.Has("[✎ app.yaml", "mine|# Where")
	s.Press("ctrl+pgup", "ctrl+pgup", "enter")
	s.Has("[✎ app.yaml", "mine|# Where")
}

// deviceFS holds a pipe and counts what could open it.
type deviceFS struct {
	fsys.FS
	t *testing.T
}

func (d deviceFS) Lstat(ctx context.Context, name string) (fsys.Info, error) {
	return d.Stat(ctx, name)
}
func (d deviceFS) Stat(context.Context, string) (fsys.Info, error) {
	return fsys.Info{Name: "pipe", Mode: fs.ModeNamedPipe | 0o644}, nil
}
func (d deviceFS) Open(context.Context, string) (fsys.File, error) {
	d.t.Error("the pipe was opened")
	return nil, fsys.ErrUnsupported
}

func TestDevicesStayClosed(t *testing.T) {
	s := show(t, deviceFS{device(t, nil), t}, "/srv/pipe", 100, 24)
	s.Has("pipe is no file that can be edited.", "It never opens devices")
}

func TestUnreadable(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	must(t, f.Chmod(t.Context(), conf, 0))
	s := show(t, f, conf, 100, 24)
	s.Has("Could not open this file: You have no permission for this.")
	s.Press("ctrl+s")
	s.Has("No file is open here.")
	must(t, f.Chmod(t.Context(), conf, 0o600))
	s.Press("R")
	s.Has("1 |# Where")
}

// TestSystemFolder answers the warning, which shows at once because the person has just saved.
func TestSystemFolder(t *testing.T) {
	const hosts = "/etc/hosts"
	f := device(t, nil)
	must(t, f.Mkdir(t.Context(), "/etc", 0o755))
	put(t, f, hosts, "old\n")
	keeper := guard.New()
	opts := options(t, keeper.FS("", f), tui.Target{Kind: editor.Kind, Path: hosts})
	opts.Areas = append(opts.Areas, guardtab.Area(keeper))
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, opts)
	s.WaitFor("line 1, column 1")
	s.Type("#")
	s.Press("ctrl+s")
	s.WaitFor("This changes something in /etc")
	s.Press("esc")
	s.WaitFor("Not saved.")
	s.Has("hosts ●")
	if got := content(t, f, hosts); got != "old\n" {
		t.Errorf("the file holds %q after a no", got)
	}
	s.Press("ctrl+s")
	s.WaitFor("This changes something in /etc")
	s.Press("y")
	s.WaitFor("Saved: hosts")
	if got := content(t, f, hosts); got != "#old\n" {
		t.Errorf("the file holds %q", got)
	}
}

// TestMouse puts the cursor with a click, selects by dragging and presses a button.
func TestMouse(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	s := show(t, f, conf, 100, 24)
	s.Click("listen:")
	s.Has("line 2, column 1")
	mouse := tea.Mouse{X: 2, Button: tea.MouseLeft}
	for y, line := range strings.Split(s.Text(), "\n") {
		if strings.Contains(line, "listen:") {
			mouse.Y = y
		}
	}
	s.Send(tea.MouseClickMsg(mouse))
	mouse.X += 7 // without colours the cursor takes a cell
	s.Send(tea.MouseMotionMsg(mouse))
	s.Send(tea.MouseReleaseMsg(mouse))
	s.Press("delete")
	s.Has("2 |:")
	s.Click("undo")
	s.Has("listen|:")
	s.Click(" save •")
	s.Has("Saved: app.yaml")
}

// TestContentStaysAwayFromTheTerminal also looks at the lines of a conflict.
func TestContentStaysAwayFromTheTerminal(t *testing.T) {
	const evil = "a\x1b]0;owned\a \x1b[2J\u009b \u202e\n"
	f := device(t, map[string]string{conf: evil})
	s := showAsync(t, f, conf)
	s.Type("#")
	put(t, f, conf, evil+evil)
	s.Press("ctrl+s")
	for _, text := range []string{"owned", "has changed"} {
		s.WaitFor(text)
		for _, bad := range []string{"\x1b]0;", "\x1b[2J", "\a", "\u009b", "\u202e"} {
			if strings.Contains(s.View(), bad) {
				t.Errorf("the screen holds %q", bad)
			}
		}
	}
}

func TestHelp(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	opts := options(t, f, tui.Target{Path: conf})
	opts.Areas = append(opts.Areas, settings.Area(opts.Store, false)) // its keys are in the help of folders
	s := tuitest.New(t, tuitest.Plain, 120, 60, opts)
	s.Press("enter")
	for _, want := range []string{"When the file has changed", "Wenn sich die Datei geändert hat"} {
		s.Press("f9")
		s.Has(want)
		s.Lacks("{", "}")
		s.Press("esc", "ctrl+pgup")
		s.Command("language")
		s.Press("ctrl+pgdown")
	}
}

func TestActionsWhileTyping(t *testing.T) {
	s := show(t, device(t, map[string]string{conf: config}), conf, 100, 60)
	s.Press("f4")
	s.Has("alt+s/ctrl+f", "ctrl+z/alt+z", "ctrl+s ", "F9 ", "ctrl+c", "--               reload")
	for line := range strings.Lines(s.Text()) {
		if key := regexp.MustCompile(`║ [> ] (\S) `).FindStringSubmatch(line); key != nil {
			t.Errorf("%q is text here:\n%s", key[1], line)
		}
	}
	s.Click("alt+s/ctrl+f")
	s.Lacks("Actions")
	s.Type("port")
	s.Has("port_")
}
