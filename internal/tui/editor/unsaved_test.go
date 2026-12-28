package editor_test

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const pass = "correct horse"

func newVault(t *testing.T) *vault.Vault {
	t.Helper()
	v, err := vault.New(vault.Options{Dir: filepath.Join(t.TempDir(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	must(t, err)
	t.Cleanup(v.Lock)
	return v
}

// home is the folder of qfiles, which outlives a program.
type home struct {
	t     *testing.T
	dir   string
	vault *vault.Vault
	files fsys.FS
}

func newHome(t *testing.T, files fsys.FS) *home {
	return &home{t: t, dir: filepath.Join(t.TempDir(), "unsaved"), vault: newVault(t), files: files}
}

// program is one start of qfiles.
type program struct {
	*tuitest.Screen
	home  *home
	store *recovery.Store
}

// start opens the file at name, or a folder without one.
func (h *home) start(name string) program {
	h.t.Helper()
	at := tui.Target{Kind: editor.Kind, Path: name}
	if name == "" {
		at = tui.Target{Kind: folder.Kind, Path: "/srv"}
	}
	connect := func(context.Context, string) (fsys.FS, error) { return h.files, nil }
	kept := tuitest.Store(h.t, h.t.TempDir())
	unsaved := recovery.New(h.dir, h.vault)
	opts := tui.Options{Start: at, Store: kept, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: kept.FolderView}), viewer.Area(viewer.Options{Connect: connect}),
		editor.Area(editor.Options{Connect: connect, Folder: folder.Kind, Unsaved: unsaved, Every: time.Millisecond,
			Unlock: func(context.Context) error { return h.vault.Unlock([]byte(pass)) }})}}
	s := tuitest.New(h.t, tuitest.Plain, 100, 30, opts)
	return program{Screen: s, home: h, store: unsaved}
}

// breakOff ends the program as a signal does.
func (p program) breakOff() {
	p.End()
	p.store.Close()
}

func (h *home) left(want int) {
	h.t.Helper()
	if out, err := recovery.New(h.dir, h.vault).Left(); err != nil || len(out) != want {
		h.t.Errorf("%d changes are left, want %d: %v", len(out), want, err)
	}
}

// rootOnly is a host whose files only root can read.
type rootOnly struct{ *memfs.FS }

func (r rootOnly) Open(ctx context.Context, name string) (fsys.File, error) {
	if fsys.WithOwnRights(ctx) {
		return nil, &fsys.Error{Op: fsys.OpOpen, Path: name, Kind: fsys.ErrPermission}
	}
	return r.FS.Open(ctx, name)
}

func TestGoldenUnsaved(t *testing.T) {
	h := newHome(t, device(t, map[string]string{conf: config}))
	must(t, os.MkdirAll(h.dir, 0o700))
	for name, change := range map[string]string{"one": `"host":"web1","path":"/etc/nginx/nginx.conf","protected":true`, "two": `"path":"/srv/app.yaml"`} {
		text := `{"format":1,"kept":"` + when.Format(time.RFC3339) + `",` + change + `}`
		must(t, os.WriteFile(filepath.Join(h.dir, name+".a.json"), []byte(text), 0o600))
	}
	p := h.start("")
	p.Golden("unsaved-100-en")
	p.Command("language")
	p.Golden("unsaved-100-de")
}

func TestRestoring(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	h := newHome(t, f)
	p := h.start(conf)
	p.Type("# mine ")
	// What is on the disk does not depend on how the program ends.
	if entries, err := os.ReadDir(h.dir); err != nil || len(entries) != 2 {
		t.Errorf("there are %v, %v", entries, err)
	}
	p.breakOff()

	p = h.start("")
	p.Has("app.yaml", "/srv", "this device", "These changes were not saved")
	p.Press("v")
	p.Has("+ 1  # mine # Where the service listens.")
	p.Press("esc", "enter")
	p.Has("# mine # Where", "app.yaml ●", "Restored.")
	// Kept by this program now, so the old one is gone from the list.
	p.Click("Unsaved")
	p.Has("Nothing is left unsaved.")
	p.Press("esc", "ctrl+s")
	p.Has("Saved: app.yaml")
	if got := content(t, f, conf); got != "# mine "+config {
		t.Errorf("the file holds %q", got)
	}
	p.breakOff()
	h.left(0)
}

// TestRestoringOverAnotherChange asks before it replaces what came after the text.
func TestRestoringOverAnotherChange(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	h := newHome(t, f)
	p := h.start(conf)
	p.Type("# mine ")
	p.breakOff()
	put(t, f, conf, "outside\n")
	p = h.start("")
	p.Press("enter")
	p.Has("# mine # Where")
	p.breakOff() // and once more, so that the state of the file has to go along
	h.left(1)
	opts := options(t, f, tui.Target{Kind: folder.Kind, Path: "/srv"})
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 30, withStore(h, opts))
	s.WaitFor("These changes were not saved")
	s.WaitFor("app.yaml")
	s.Press("enter")
	s.WaitFor("# mine # Where")
	s.Press("ctrl+s")
	s.WaitFor("has changed since it was read")
	if got := content(t, f, conf); got != "outside\n" {
		t.Errorf("the file holds %q", got)
	}
}

func withStore(h *home, opts tui.Options) tui.Options {
	connect := func(context.Context, string) (fsys.FS, error) { return h.files, nil }
	opts.Areas[2] = editor.Area(editor.Options{Connect: connect, Folder: folder.Kind, Unsaved: recovery.New(h.dir, h.vault), Every: time.Millisecond})
	return opts
}

func TestChangesThatNobodyWants(t *testing.T) {
	f := device(t, map[string]string{conf: config, "/srv/b": "b\n"})
	h := newHome(t, f)
	p := h.start(conf)
	p.Type("x")
	p.Press("alt+z")
	p.breakOff()
	h.left(0)

	p = h.start(conf)
	p.Type("x")
	quit(p.Screen)
	p.Wait(time.Second)
	p.Press("y")
	if !p.Quit {
		t.Fatal("the program goes on")
	}
	p.breakOff()
	h.left(0)

	p = h.start(conf)
	p.Type("x")
	p.breakOff()
	p = h.start("")
	p.Press("d")
	p.Wait(time.Second)
	p.Press("esc")
	h.left(1)
	p.Press("d")
	p.Wait(time.Second)
	p.Press("y")
	p.Has("Nothing is left unsaved.")
	h.left(0)
	if got := content(t, f, conf); got != config {
		t.Errorf("the file holds %q", got)
	}
}

func TestSavedRightBeforeTheEnd(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	h := newHome(t, f)
	p := h.start(conf)
	p.Type("# mine ")
	p.breakOff()
	put(t, f, conf, "# mine "+config)
	p = h.start("")
	p.Press("enter")
	p.Has("app.yaml holds this text already.")
	p.Lacks("app.yaml ●")
	p.breakOff()
	h.left(0)
}

func TestFileIsNoTextAnyMore(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	h := newHome(t, f)
	p := h.start(conf)
	p.Type("# mine ")
	p.breakOff()
	put(t, f, conf, "\x00\x01")
	p = h.start("")
	p.Press("enter")
	p.Has("# mine # Where", "app.yaml ●")
	p.Press("f6", "end")
	p.Type(".mine")
	p.Press("enter")
	p.Has("Saved: app.yaml.mine")
	if got := content(t, f, conf+".mine"); got != "# mine "+config {
		t.Errorf("the file holds %q", got)
	}
	if got := content(t, f, conf); got != "\x00\x01" {
		t.Errorf("the old file holds %q", got)
	}
}

func TestProtectedFile(t *testing.T) {
	f := rootOnly{device(t, map[string]string{conf: config})}
	h := newHome(t, f)
	p := h.start(conf)
	p.Has("Only root can read this file. Without a vault")
	p.Type("# mine ")
	p.breakOff()
	h.left(0)

	_, err := h.vault.Create([]byte(pass))
	must(t, err)
	h.vault.Lock()
	p = h.start(conf)
	p.Lacks("Only root can read this file.")
	p.Type("# mine ")
	p.breakOff()
	entries, err := os.ReadDir(h.dir)
	must(t, err)
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(h.dir, e.Name()))
		must(t, err)
		if strings.Contains(string(data), `"text"`) {
			t.Errorf("%s holds the text", e.Name())
		}
	}
	p = h.start("")
	p.Press("enter")
	p.Has("# mine # Where")
	if h.vault.State() != vault.Open {
		t.Error("the text came from a locked vault")
	}
	p.breakOff()
	h.left(1)
}

func TestTypingWhileKeeping(t *testing.T) {
	f := device(t, map[string]string{conf: config})
	h := newHome(t, f)
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 30, withStore(h, options(t, f, tui.Target{Kind: editor.Kind, Path: conf})))
	s.WaitFor("line 1, column 1")
	for _, one := range []string{"a", "b", "c"} {
		s.Send(tea.KeyPressMsg{Code: rune(one[0]), Text: one})
	}
	testwait.Until(t, 10*time.Second, "the last letter on the disk", func() bool {
		s.Receive()
		entries, _ := os.ReadDir(h.dir)
		for _, e := range entries {
			data, _ := os.ReadFile(filepath.Join(h.dir, e.Name()))
			if strings.Contains(string(data), base64.StdEncoding.EncodeToString([]byte("abc# Where"))[:12]) {
				return true
			}
		}
		return false
	})
}
