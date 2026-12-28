package settings_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func start(t *testing.T, files *store.Store, width, height int) *tuitest.Screen {
	t.Helper()
	connect := func(context.Context, string) (fsys.FS, error) { return memfs.New(), nil }
	return tuitest.New(t, tuitest.Plain, width, height, tui.Options{Store: files, Start: tui.Target{Path: "/srv"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: files.FolderView}), settings.Area(files, false)}})
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func config(t *testing.T, files *store.Store) store.Config {
	t.Helper()
	c, _, err := files.Config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// clear empties the focused text field.
func clear(s *tuitest.Screen) {
	s.Press("end")
	for range 20 {
		s.Press("backspace")
	}
}

func TestEverySettingSurvivesARestart(t *testing.T) {
	dir := t.TempDir()
	files := tuitest.Store(t, dir)
	s := start(t, files, 80, 60)
	s.Command("settings")
	s.Has("for some minutes", fsys.Native("", "~/repos"), "English")
	s.Press("ctrl+s")
	s.Has("Nothing has changed here.")
	s.Press("f9")
	s.Has("Settings and files", "ctrl+s saves the settings")
	s.Press("esc")
	s.Press("down")
	clear(s)
	s.Type("15")
	s.Press("down", "enter", "down", "enter", "down")
	s.Type("nano -w")
	s.Press("down")
	clear(s)
	s.Type("~/src")
	s.Press("down")
	clear(s)
	s.Type("0")
	// The choices take the next value with the right key.
	s.Press("down", "enter", "down", "enter", "down", "enter", "down", "enter", "down", "enter", "down", "enter")
	s.Press("ctrl+s")
	s.Has("Einstellungen gespeichert.")
	if got := config(t, files); !reflect.DeepEqual(got, store.Config{Sudo: store.Minutes(15), Standard: store.External, Editor: "nano -w", CloneDir: "~/src"}) {
		t.Errorf("got %+v", got)
	}

	again := start(t, tuitest.Store(t, dir), 80, 60)
	again.Command("settings")
	again.Has("15", "nano -w", fsys.Native("", "~/src"), "nichts sagen", "Deutsch")
	look, _, err := files.Appearance.Load()
	if err != nil || look.Theme == "" || look.Theme == "terminal" || look.Language == "" {
		t.Errorf("got %+v, %v", look, err)
	}
	again.Has(look.Theme)

	for _, c := range []struct {
		want store.SudoDuration
		keys []string
	}{{store.UntilQuit, []string{"down"}}, {store.EveryOperation, []string{"up", "up"}}} {
		again.Click("sudo offen halten")
		again.Press(c.keys...)
		again.Press("enter", "ctrl+s")
		if got := config(t, files); got.Sudo != c.want {
			t.Errorf("sudo %v, want %v\n%s", got.Sudo, c.want, again.Text())
		}
	}
}

func TestWrongValuesAreNotSaved(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	s := start(t, files, 80, 60)
	s.Command("settings")
	s.Press("down")
	clear(s)
	s.Type("0")
	s.Press("down", "down", "down")
	clear(s)
	s.Type("repos")
	s.Press("down")
	s.Type("000")
	s.Press("ctrl+s")
	s.Has("This is no number of minutes.", "This is no full path.", "Locks after 0 to 1440")
	if _, err := os.Stat(files.Config.Path()); err == nil {
		t.Error("a wrong value was saved")
	}
	s.Press("esc")
	s.Has("Settings has unsaved changes.")
}

func TestChangeByHandIsTakenAndNeverOverwritten(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	s := start(t, files, 80, 60)
	s.Command("settings")
	write(t, files.Config.Path(), "editor: micro\n")
	s.Press("down")
	s.Has("micro")
	s.Press("down", "down")
	s.Type("x")
	const byHand = "editor: helix # mine\n"
	write(t, files.Config.Path(), byHand)
	s.Press("ctrl+s")
	s.Has("File changed") // the rest breaks where the path ends
	s.Press("esc")
	s.Has("microx")
	s.Press("ctrl+s", "y")
	s.Has("helix")
	if b, _ := os.ReadFile(files.Config.Path()); string(b) != byHand {
		t.Errorf("the file became %q", b)
	}
}

func TestBrokenFileIsReportedAndLeftAlone(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	const text = "version: 1\nsudo_duration: soon\n"
	write(t, files.Config.Path(), text)
	s := start(t, files, 160, 60)
	s.Has("qfiles uses the defaults", "config.yaml:2:")
	s.Command("settings")
	s.Has("sudo_duration must be", fsys.Native("", "~/repos"))
	s.Press("down", "down", "down")
	s.Type("nano")
	s.Press("ctrl+s")
	s.Has("Correct the file.", "nano")
	if b, _ := os.ReadFile(files.Config.Path()); string(b) != text {
		t.Errorf("the file became %q", b)
	}
}

func TestLookChangedElsewhereStays(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	s := start(t, files, 80, 60)
	s.Command("settings")
	s.Press("enter", "down", "enter")
	s.Command("theme")
	s.Command("language")
	s.Has("Einstellungen", "bis qfiles endet")
	look, _, _ := files.Appearance.Load()
	s.Press("ctrl+s")
	if now, _, err := files.Appearance.Load(); err != nil || now != look || config(t, files).Sudo != store.UntilQuit {
		t.Errorf("got %+v, want %+v, %v", now, look, err)
	}
	s.Has(look.Theme, "Deutsch")
}

func TestGoldenSettings(t *testing.T) {
	testwait.NotOnWindows(t, "a path below the home shows with a backslash there")
	for name, c := range map[string]struct {
		width  int
		german bool
	}{"settings-80-en": {80, false}, "settings-80-de": {80, true}, "settings-160-en": {160, false}} {
		home := t.TempDir()
		t.Setenv("HOME", home)
		s := start(t, tuitest.Store(t, filepath.Join(home, ".qatlas", "files")), c.width, 24)
		if c.german {
			s.Command("language")
		}
		s.Command("settings")
		s.Golden(name)
	}
}

func TestLookOfThisDevice(t *testing.T) {
	dir := t.TempDir()
	files := tuitest.Store(t, dir)
	// A file as an earlier version wrote it loads without a word.
	write(t, files.Appearance.Path(), "version: 1\ntheme: terminal # mine\nlanguage: english\n")
	s := start(t, files, 80, 90)
	s.Lacks("tui.yaml")
	s.Command("settings")
	s.Has("> Keep sudo", "icons", "pictures", "mouse", "right click", "two lines", "✲ Settings")
	s.Lacks("start view")
	change := func(want string, keys ...string) {
		t.Helper()
		s.Press(append(keys, "ctrl+s")...)
		s.Has("Settings saved.")
		if b, _ := os.ReadFile(files.Appearance.Path()); !strings.Contains(string(b), want) {
			t.Errorf("the file lacks %q:\n%s", want, b)
		}
	}
	clicks := func() bool {
		s.ClickArea("Files")
		works := strings.Contains(s.Text(), "this device /srv")
		if works {
			s.Command("settings")
		}
		return works
	}
	change("icons: nerdfont", "down", "down", "down", "down", "down", "down", "down", "down", "down", "enter", "down", "enter")
	s.Lacks("✲", "▱")
	s.Has("\uf013 Settings")
	change("icons: none", "enter", "down", "enter")
	s.Has("[Settings]")
	change("pictures: false", "down", "enter", "down", "enter")
	change("mouse: false", "down", "enter", "down", "enter")
	if s.Mouse() || clicks() {
		t.Error("the mouse works although it is off")
	}
	change("right_click: false", "down", "enter", "down", "enter")
	change("footer: 1", "down", "enter", "up", "enter")

	again := start(t, tuitest.Store(t, dir), 80, 90)
	again.Command("settings")
	again.Has("[Settings]", "one line")
	again.Lacks("two lines", "Unicode", "automatic")
	if again.Mouse() {
		t.Error("the mouse is on again after a restart")
	}
	change("right_click: true", "up", "enter", "up", "enter")
	change("mouse: true", "up", "enter", "up", "enter")
	if !s.Mouse() || !clicks() {
		t.Error("the mouse stays off")
	}
	if b, _ := os.ReadFile(files.Appearance.Path()); !strings.Contains(string(b), "theme: terminal # mine") || strings.Contains(string(b), "start") {
		t.Errorf("the file became:\n%s", b)
	}
}

func TestPicturesShowWhereTheTerminalDrawsThem(t *testing.T) {
	s := start(t, tuitest.Store(t, t.TempDir()), 80, 90)
	s.Command("settings")
	if s.Has("✲ Settings"); s.Pictures() > 0 {
		t.Error("pictures show before the terminal says that it draws them")
	}
	s.Send(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	if s.Lacks("✲"); s.Pictures() == 0 {
		t.Error("no picture shows")
	}
	for range 10 {
		s.Press("down")
	}
	s.Press("enter", "down", "enter", "ctrl+s")
	if s.Has("Settings saved.", "✲ Settings"); s.Pictures() > 0 {
		t.Error("pictures show although they are off")
	}
}

func TestRightsOnWindows(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	s := tuitest.New(t, tuitest.Plain, 80, 24, tui.Options{Store: files, Start: tui.Target{Kind: settings.Kind}, Areas: []func(*tui.Shell) tui.Area{settings.Area(files, true)}})
	s.Has("Administrator rights, sudo", "How long they stay open after you have agreed.")
	s.Lacks("password")
	s.Command("language")
	s.Has("Administratorrechte, sudo", "Wie lange sie offen bleiben, nachdem du")
	s.Lacks("Passwort")
}

// toChannel goes to the last field, where going down stops.
func toChannel(s *tuitest.Screen) {
	for range 20 {
		s.Press("down")
	}
}

// hasWrapped finds texts wherever the lines break, which depends on the length of the temporary path.
func hasWrapped(t *testing.T, s *tuitest.Screen, texts ...string) {
	t.Helper()
	joined := func(text string) string {
		return strings.Join(strings.FieldsFunc(text, func(r rune) bool { return unicode.IsSpace(r) || r == '▕' || r == '▐' }), "")
	}
	for _, want := range texts {
		if !strings.Contains(joined(s.Text()), joined(want)) {
			t.Fatalf("the screen lacks %q:\n%s", want, s.Text())
		}
	}
}

func TestUpdateChannelOfThisDevice(t *testing.T) {
	files := tuitest.Store(t, t.TempDir())
	s := start(t, files, 40, 24)
	s.Command("settings")
	toChannel(s)
	s.Has("channel", "stable", "This device only.", "Release candidates may", "have bugs.")
	hasWrapped(t, s, "a newer stable one.")
	s.Press("ctrl+s")
	s.Has("Nothing has changed here.")
	if _, err := os.Stat(files.Updates.Path()); err == nil {
		t.Error("a file without a choice")
	}

	// A file changed outside is read again, and saving another field leaves it as it is.
	const byHand = "skipped_release: v9.0.0\nupdate_channel: nightly\n"
	write(t, files.Updates.Path(), byHand)
	s.Press("pgup", "down")
	clear(s)
	s.Type("15")
	s.Press("ctrl+s")
	s.Has("Settings saved.")
	if b, _ := os.ReadFile(files.Updates.Path()); string(b) != byHand {
		t.Errorf("the file became %q", b)
	}

	saved := func(channel string) {
		t.Helper()
		got, _, err := files.Updates.Load()
		if want := (store.Updates{Skipped: "v9.0.0", Channel: channel}); err != nil || got != want {
			t.Errorf("got %+v, %v, want %+v", got, err, want)
		}
	}
	toChannel(s)
	s.Press("enter", "down", "enter", "ctrl+s")
	s.Has("release candida")
	saved(store.ChannelReleaseCandidate)

	// A change outside while a choice waits is never overwritten.
	s.Press("enter", "up", "enter")
	write(t, files.Updates.Path(), "skipped_release: v9.0.0\nupdate_channel: release-candidate # mine\n")
	s.Press("ctrl+s")
	hasWrapped(t, s, "updates.yaml", "Read it again?")
	s.Press("y")
	saved(store.ChannelReleaseCandidate)
	s.Press("enter", "up", "enter", "ctrl+s")
	saved(store.ChannelStable)

	write(t, files.Updates.Path(), "update_channel: [\n")
	s.Press("enter", "down", "enter", "ctrl+s")
	hasWrapped(t, s, "updates.yaml:1:", "Correct the file.")
	if b, _ := os.ReadFile(files.Updates.Path()); string(b) != "update_channel: [\n" {
		t.Errorf("the file became %q", b)
	}

	german := start(t, tuitest.Store(t, t.TempDir()), 40, 24)
	german.Command("language")
	german.Command("settings")
	toChannel(german)
	german.Has("Update-Kanal", "stabil", "Nur für dieses", "Fehler", "stabilen.")
}
