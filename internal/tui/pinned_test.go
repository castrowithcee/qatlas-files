package tui_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// window is one qfiles in the folder dir with tabs for folders, for files and for something that cannot be pinned.
type window struct {
	*tuitest.Screen
	dir   string
	shell *tui.Shell
	hosts hosts
	// opened are the places of all tabs that were opened, and asked the hosts whose home was asked for.
	opened, asked []string
}

func (w *window) area(s *tui.Shell) tui.Area {
	w.shell = s
	open := func(at tui.Target) (tui.Tab, tea.Cmd) {
		w.opened = append(w.opened, strings.TrimPrefix(at.Host+":", ":")+at.Path)
		return &note{target: at}, nil
	}
	return tui.Area{
		Hosts: &w.hosts,
		Home: func(_ context.Context, host string) (string, error) {
			w.asked = append(w.asked, host)
			return "/home/me", nil
		},
		Kinds: []tui.KindSpec{
			{Kind: "folder", Icon: icons.Folder, Pin: tui.PinPlace, Open: open},
			{Kind: "file", Icon: icons.FileText, Single: true, Pin: tui.PinFile, Open: open},
			{Kind: "output", Icon: icons.Window, Open: open},
		},
		Texts: i18n.Catalogs[kit.TextID]{i18n.English: {"note.move": "move", "note.take": "take"}, i18n.German: {"note.move": "Bewegen", "note.take": "Nehmen"}},
	}
}

func newWindow(t *testing.T, dir string, start tui.Target) *window {
	t.Helper()
	w := &window{dir: dir}
	w.Screen = tuitest.New(t, tuitest.Plain, 120, 24, tui.Options{Store: tuitest.Store(t, dir), Start: start, Areas: []func(*tui.Shell) tui.Area{w.area}})
	return w
}

// pins writes the file with the pinned tabs, and kept reads its entries as "kind host:path".
func pins(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "tabs.yaml"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func kept(t *testing.T, dir string) string {
	t.Helper()
	all, _, err := tuitest.Store(t, dir).Tabs.Load()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, one := range all.Tabs {
		out = append(out, one.Kind+" "+one.Host+":"+one.Path)
	}
	return strings.Join(out, ", ")
}

// line is the line of the tabs with single blanks and without their icons.
func (w *window) line() string {
	line := strings.Split(w.Text(), "\n")[4]
	line = strings.NewReplacer("▱", "", "▤", "", "◫", "", "≡", "", "▾", "").Replace(line)
	return strings.Join(strings.Fields(line), " ")
}

func (w *window) shows(t *testing.T, want string) {
	t.Helper()
	if got := w.line(); got != want {
		t.Errorf("the tabs are %q, want %q", got, want)
	}
}

func (w *window) open(at tui.Target, where tui.Where) { w.Run(w.shell.Open(at, where)); w.Send(nil) }

const three = `version: 1
tabs:
  - path: ~/one
    kind: folder
  - host: web
    path: ~/two
    kind: folder
  - path: /etc/three
    kind: file
`

func TestStartWithPinnedTabs(t *testing.T) {
	here := tui.Target{Path: "/srv/here"}
	for _, c := range []struct {
		name, file   string
		start        tui.Target
		line, opened string
	}{
		{"none", "", here, "[ here ×]", "/srv/here"},
		{"one", "tabs:\n  - path: \"~\"\n", here, "■ me × [ here ×]", "/srv/here"},
		{"several", three, here, "■ one × ■ two · web × ■ three × [ here ×]", "/srv/here"},
		{"a pinned folder", three, tui.Target{Path: "/home/me/one"}, "[ ■ one ×] ■ two · web × ■ three ×", "/home/me/one"},
		{"a pinned file", three, tui.Target{Path: "/etc/three"}, "■ one × ■ two · web × [ ■ three ×]", "/etc/three"},
		{"a pinned place on a host", three, tui.Target{Host: "web", Path: "two"}, "■ one × [ ■ two · web ×] ■ three ×", "web:~/two"},
		{"another place on that host", three, tui.Target{Host: "web", Path: "/srv"}, "■ one × ■ two · web × ■ three × [ srv · web ×]", "web:/srv"},
		{"the full path there", three, tui.Target{Host: "web", Path: "/home/me/two"}, "■ one × [ ■ two · web ×] ■ three ×", "web:/home/me/two web:~/two"},
		{"another kind for the place", "tabs:\n  - path: /srv/here\n    kind: output\n", here, "[ here ×]", "/srv/here"},
		{"named twice", "tabs:\n  - path: ~/a\n  - path: /home/me/a\n", here, "■ a × [ here ×]", "/srv/here"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.file != "" {
				pins(t, dir, c.file)
			}
			w := newWindow(t, dir, c.start)
			w.shows(t, c.line)
			if got := strings.Join(w.opened, " "); got != c.opened {
				t.Errorf("opened %q, want %q", got, c.opened)
			}
		})
	}
}

func TestPinnedTabOpensOnceItIsActive(t *testing.T) {
	dir := t.TempDir()
	pins(t, dir, three)
	w := newWindow(t, dir, tui.Target{Path: "/srv/here"})
	if slices.Contains(w.asked, "web") {
		t.Error("the start asks the host of a tab nobody looks at")
	}
	w.Press("ctrl+pgup", "ctrl+pgup")
	w.Has("note ~/two")
	w.Press("ctrl+pgdown", "ctrl+pgup")
	if got := strings.Join(w.opened, " "); got != "/srv/here /etc/three web:~/two" {
		t.Errorf("opened %q", got)
	}
	// Two keys in one message meet the real tab as well.
	w = newWindow(t, dir, tui.Target{Path: "/srv/here"})
	key := tea.KeyPressMsg{Code: tea.KeyPgUp, Mod: tea.ModCtrl}
	w.Send(kit.InputBatch{key, tea.KeyPressMsg{Code: 'x', Text: "x"}})
	tab, ok := w.shell.Active().(*note)
	if !ok || len(tab.got) == 0 {
		t.Error("the second key is lost")
	}
}

func TestPinMoveAndUnpin(t *testing.T) {
	dir := t.TempDir()
	w := newWindow(t, dir, tui.Target{Path: "/home/me/one"})
	w.Command("pin tab")
	w.Has("Pinned: one")
	w.open(tui.Target{Kind: "folder", Host: "web", Path: "two"}, tui.InNewTab)
	w.Command("pin tab")
	w.open(tui.Target{Kind: "file", Path: "/etc/three"}, tui.InNewTab)
	w.open(tui.Target{Kind: "folder", Path: "/srv/four"}, tui.InNewTab)
	w.shows(t, "■ one × ■ two · web × three × [ four ×]")
	if got := kept(t, dir); got != "folder :~/one, folder web:~/two" {
		t.Errorf("kept %q", got)
	}

	// A tab that is not pinned stays behind the pinned ones.
	w.Press("alt+shift+left", "alt+shift+left")
	w.Has("Pinned tabs stay left of the others.")
	w.shows(t, "■ one × ■ two · web × [ four ×] three ×")
	w.Command("pin tab")
	w.Press("alt+shift+right")
	w.shows(t, "■ one × ■ two · web × [ ■ four ×] three ×")
	w.Press("alt+shift+left", "alt+shift+left")
	w.shows(t, "[ ■ four ×] ■ one × ■ two · web × three ×")
	w.Press("alt+shift+right")
	if got := kept(t, dir); got != "folder :~/one, folder :/srv/four, folder web:~/two" {
		t.Errorf("kept %q", got)
	}

	w.Press("ctrl+pgup")
	w.Command("unpin tab")
	w.Has("No longer pinned: one")
	w.shows(t, "■ four × ■ two · web × [ one ×] three ×")
	if got := kept(t, dir); got != "folder :/srv/four, folder web:~/two" {
		t.Errorf("kept %q", got)
	}
	newWindow(t, dir, tui.Target{Path: "/srv/here"}).shows(t, "■ four × ■ two · web × [ here ×]")
}

func TestOnlyPinningChangesThePinnedTabs(t *testing.T) {
	dir := t.TempDir()
	pins(t, dir, three)
	first := newWindow(t, dir, tui.Target{Path: "/home/me/one"})
	second := newWindow(t, dir, tui.Target{Path: "/srv/here"})
	before, err := os.ReadFile(filepath.Join(dir, "tabs.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// The same tab goes to another folder, gives way to a file, and closes.
	first.shell.Active().(*note).target.Path = "/srv/elsewhere"
	first.Send(nil)
	first.shows(t, "[ ■ elsewhere ×] ■ two · web × ■ three ×")
	first.open(tui.Target{Kind: "file", Path: "/etc/fstab"}, tui.Here)
	first.shows(t, "[ ■ fstab ×] ■ two · web × ■ three ×")
	first.Press("ctrl+]", "ctrl+]")
	first.shows(t, "[ ■ three ×]")
	second.Press("ctrl+]")
	second.Press("t")
	if after, err := os.ReadFile(filepath.Join(dir, "tabs.yaml")); err != nil || string(after) != string(before) {
		t.Errorf("the file became\n%s", after)
	}
	newWindow(t, dir, tui.Target{Path: "/srv/here"}).shows(t, "■ one × ■ two · web × ■ three × [ here ×]")
}

func TestPinnedTabsOfSeveralWindows(t *testing.T) {
	dir := t.TempDir()
	first, second := newWindow(t, dir, tui.Target{Path: "/a"}), newWindow(t, dir, tui.Target{Path: "/b"})
	first.Command("pin tab")
	second.Command("pin tab")
	first.open(tui.Target{Path: "/c"}, tui.InNewTab)
	first.Command("pin tab")
	// The first window does not know /b, which stays where it is.
	first.Press("alt+shift+left")
	if got := kept(t, dir); got != "folder :/c, folder :/a, folder :/b" {
		t.Errorf("kept %q", got)
	}
	second.open(tui.Target{Path: "/c"}, tui.InNewTab)
	second.Command("pin tab")
	second.shows(t, "■ b × [ ■ c ×]")
	second.Command("pin tab")
	second.open(tui.Target{Path: "/b"}, tui.InNewTab)
	second.Command("pin tab")
	second.Has("Another tab is pinned for this place already.")
	if got := kept(t, dir); got != "folder :/a, folder :/b" {
		t.Errorf("kept %q", got)
	}
	// A tab another window has unpinned does not come back by moving.
	first.Press("alt+shift+right")
	if got := kept(t, dir); got != "folder :/a, folder :/b" {
		t.Errorf("kept %q", got)
	}
}

func TestWindowsPinAtTheSameTime(t *testing.T) {
	dir := t.TempDir()
	var all []*window
	for _, name := range []string{"/a", "/b", "/c", "/d", "/e"} {
		all = append(all, newWindow(t, dir, tui.Target{Path: name}))
	}
	var work sync.WaitGroup
	for _, w := range all {
		work.Go(func() { w.Command("pin tab") })
	}
	work.Wait()
	if got := strings.Count(kept(t, dir), "folder"); got != len(all) {
		t.Errorf("%d of %d tabs are kept: %s", got, len(all), kept(t, dir))
	}
}

func TestTabThatCannotBePinned(t *testing.T) {
	dir := t.TempDir()
	w := newWindow(t, dir, tui.Target{Path: "/a"})
	w.open(tui.Target{Kind: "output", Path: "/x"}, tui.InNewTab)
	w.Command("pin tab")
	w.Has("Only folders, files, projects and their")
	if got := kept(t, dir); got != "" {
		t.Errorf("kept %q", got)
	}
}

func TestPinnedTabsThatCannotBeRead(t *testing.T) {
	for name, text := range map[string]string{"broken": "tabs: [", "newer": "version: 99\ntabs: []\n"} {
		dir := t.TempDir()
		pins(t, dir, text)
		w := newWindow(t, dir, tui.Target{Path: "/a"})
		w.shows(t, "[ a ×]")
		w.Command("pin tab")
		w.shows(t, "[ a ×]")
		w.Has("tabs.yaml")
		if got, err := os.ReadFile(filepath.Join(dir, "tabs.yaml")); err != nil || string(got) != text {
			t.Errorf("%s: the file became %q, %v", name, got, err)
		}
	}
}

func TestTabsWithOnePathBecomeOne(t *testing.T) {
	dir := t.TempDir()
	pins(t, dir, "tabs:\n  - host: web\n    path: ~/x\n    kind: file\n")
	w := newWindow(t, dir, tui.Target{Path: "/a"})
	full := tui.Target{Kind: "file", Host: "web", Path: "/home/me/x"}
	w.open(full, tui.InNewTab)
	w.Press("ctrl+pgup", "ctrl+pgup")
	tab := w.shell.Active()
	if _, gone := w.shell.Settle(tab, full); !gone {
		t.Fatal("two tabs show one file")
	}
	w.Send(nil)
	w.shows(t, "[ ■ x · web ×] a ×")
	if tab.(*note).closed != 1 {
		t.Error("the tab that gave way is not closed")
	}
}

func TestGoldenPinnedTabs(t *testing.T) {
	for name, term := range map[string]tui.Terminal{"pinned-120": tuitest.Plain, "pinned-120-ascii": {Profile: kit.ProfileNone, Charset: kit.CharsetASCII}} {
		dir := t.TempDir()
		pins(t, dir, three)
		w := &window{dir: dir}
		s := tuitest.New(t, term, 120, 12, tui.Options{Store: tuitest.Store(t, dir), Start: tui.Target{Path: "/srv/here"}, Areas: []func(*tui.Shell) tui.Area{w.area}})
		s.Golden(name)
	}
}
