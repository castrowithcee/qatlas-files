package main

import (
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	kittest "github.com/castrowithcee/qatlas-kit/tuitest"

	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// startPinned starts the invented world with pinned tabs and presses keys.
func startPinned(t *testing.T, prepare func(*world), pinned []store.Tab, keys ...string) (*stage, *world) {
	t.Helper()
	emptyWorld(t)
	w, env := &world{dir: t.TempDir()}, kittest.Env{Width: 160, Height: 30}
	st := newStage(t, func(later func(func())) tui.Model {
		return w.build(env, true, func(w *world) {
			w.must(w.files.Tabs.Update(func(all *store.Tabs) error { all.Tabs = pinned; return nil }))
			if prepare != nil {
				prepare(w)
			}
		}, later)
	})
	t.Cleanup(st.end)
	st.open(w, env, keys)
	return st, w
}

func (s *stage) text() string { return ansi.Strip(s.view.Content) }

func pinnedAt(host string, kind tui.Kind, path string) store.Tab {
	return store.Tab{Location: store.Location{Host: host, Path: path}, Kind: string(kind)}
}

// TestPinnedTabOnAHost opens every kind of tab that can be pinned, by a path below the home only the host knows.
func TestPinnedTabOnAHost(t *testing.T) {
	for _, c := range []struct {
		kind        tui.Kind
		path, shows string
	}{
		{folder.Kind, "~/work", "ready.txt"},
		{viewer.Kind, "~/plain/one.txt", memfs.HomeDir + "/plain/one.txt"},
		{editor.Kind, "~/plain/one.txt", memfs.HomeDir + "/plain/one.txt"},
		{project.Kind, "~/work", "web " + work},
		{project.KindHistory, "~/work", "Second commit"},
	} {
		t.Run(string(c.kind), func(t *testing.T) {
			st, w := startPinned(t, nil, []store.Tab{pinnedAt("web", c.kind, c.path)})
			if state, _ := w.network.State("web"); state != ssh.Disconnected {
				t.Errorf("the start connects to the host: %v", state)
			}
			if !strings.Contains(st.text(), "■") || !strings.Contains(st.text(), "· web") {
				t.Errorf("the line of the tabs lacks the pinned one:\n%s", st.text())
			}
			st.do(func() { st.take(press("ctrl+pgup")) })
			if state, _ := w.network.State("web"); state != ssh.Connected || !strings.Contains(st.text(), c.shows) {
				t.Errorf("%v:\n%s", state, st.text())
			}
		})
	}
}

func TestPinnedPlaceThatIsGone(t *testing.T) {
	pinned := []store.Tab{pinnedAt("", folder.Kind, "~/gone"), pinnedAt("gone", editor.Kind, "/etc/motd")}
	st, _ := startPinned(t, nil, pinned)
	if !strings.Contains(st.text(), "ready.txt") {
		t.Errorf("the start does not show its folder:\n%s", st.text())
	}
	st.do(func() { st.take(press("ctrl+pgup")) })
	if !strings.Contains(st.text(), "nobody answers") {
		t.Errorf("the tab does not say why it is empty:\n%s", st.text())
	}
	st.do(func() { st.take(press("ctrl+pgup")) })
	if !strings.Contains(st.text(), "does not exist") {
		t.Errorf("the tab does not say why it is empty:\n%s", st.text())
	}
}

// TestPinnedFileWithAnExternalEditor keeps a pinned file in its tab, although files open outside of qfiles.
func TestPinnedFileWithAnExternalEditor(t *testing.T) {
	outside := func(w *world) {
		w.must(w.files.Config.Update(func(c *store.Config) error { c.Standard = store.External; return nil }))
	}
	st, _ := startPinned(t, outside, []store.Tab{pinnedAt("", editor.Kind, work+"/notes.txt")}, "ctrl+pgup")
	if got := st.seen.Screen; got != string(editor.Kind) || !strings.Contains(st.text(), "line 1, column 1") {
		t.Errorf("%s shows:\n%s", got, st.text())
	}
}

// TestPinKeepsThePathBelowTheHome pins a folder on a host, as the file is meant for several devices.
func TestPinKeepsThePathBelowTheHome(t *testing.T) {
	st, w := startPinned(t, func(w *world) { w.opts.Start = tui.Target{Host: "web", Path: "work"} }, nil, ":", "'pin tab", "enter")
	got, err := os.ReadFile(w.files.Tabs.Path())
	if err != nil || !strings.Contains(string(got), "host: web\n    path: ~/work\n    kind: folder") {
		t.Errorf("%s, %v\n%s", got, err, st.text())
	}
}

func TestStartSaysThatThePinnedTabsCannotBeRead(t *testing.T) {
	const broken = "tabs: ["
	st, w := startPinned(t, func(w *world) { w.must(os.WriteFile(w.files.Tabs.Path(), []byte(broken), 0o600)) }, nil)
	if m := st.seen.Message; m == nil || !strings.Contains(m.Text, "tabs.yaml") || !strings.Contains(st.text(), "ready.txt") {
		t.Errorf("the start shows:\n%s", st.text())
	}
	if got, err := os.ReadFile(w.files.Tabs.Path()); err != nil || string(got) != broken {
		t.Errorf("the file became %q, %v", got, err)
	}
}
