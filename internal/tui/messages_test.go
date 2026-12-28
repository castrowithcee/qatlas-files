package tui_test

import (
	"context"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func TestAToastGoesByItselfAndStandsOverAWindow(t *testing.T) {
	s, w := plain(t)
	w.shell.Notify(kit.MessageResult, "The honey is in.")
	s.Send(nil)
	s.Press("?")
	if got := s.Toast(); !strings.Contains(got, "The honey is in.") {
		t.Fatalf("over the help the toast says %q:\n%s", got, s.Text())
	}
	s.Press("esc", "down")
	s.Has("The honey is in.")
	s.Wait(kit.ToastDuration)
	s.Lacks("The honey is in.")
	s.Lacks("message") // a success is not kept
}

// TestAToastOnTheScreenIsAlwaysDrawnAgain lets the time of a toast end at every look at the clock during a drawing and
// right after it.
func TestAToastOnTheScreenIsAlwaysDrawnAgain(t *testing.T) {
	w := &world{}
	m, err := tui.New(tui.Options{Store: tuitest.Store(t, t.TempDir()), Areas: []func(*tui.Shell) tui.Area{w.area},
		Start: tui.Target{Path: "/srv/one"}}, tuitest.Plain)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	now, step := time.Unix(1e9, 0), time.Duration(0)
	var due tea.Msg
	m.Clock(func() time.Time { now = now.Add(step); return now })
	m.Ticker(func(_ time.Duration, msg tea.Msg) tea.Cmd { due = msg; return nil })
	update := func(msg tea.Msg) bool {
		m.Update(msg)
		return strings.Contains(m.View().Content, "The honey is in.")
	}
	update(tea.WindowSizeMsg{Width: 80, Height: 24})
	var stood, gone bool
	for looks := range 20 {
		w.shell.Notify(kit.MessageResult, "The honey is in.")
		if !update(nil) || due == nil {
			t.Fatal("the toast does not come up, or nothing draws it again")
		}
		tick := due
		due, now, step = nil, now.Add(kit.ToastDuration-time.Duration(looks)*time.Millisecond), time.Millisecond
		if update(tick) {
			stood = true
			if due == nil {
				t.Fatalf("a toast that ends %d looks at the clock later stays on the screen", looks)
			}
			step = 0
			now = now.Add(kit.ToastDuration)
			update(due)
		} else {
			gone = true
		}
		due, step = nil, 0
	}
	if !stood || !gone {
		t.Errorf("no toast ended within a drawing: stood %v, gone %v", stood, gone)
	}
}

func TestAMessageFromItsAppearanceToItsRemoval(t *testing.T) {
	s, w := plain(t)
	w.shell.Notify(kit.MessageWarning, "Not now.") // the reason an action cannot run is not kept
	w.shell.Notify(kit.MessageError, "The hive burns.\nRun.")
	w.shell.Warn("The frost is near.")
	s.Send(nil)
	s.Has("2 messages")
	s.Wait(kit.ToastDuration)
	s.Lacks("The frost is near.")
	s.Click("2 messages")
	s.Has("The hive burns.", "Run.", "The frost is near.")
	s.Lacks("Not now.")
	s.Press("esc")
	s.Lacks("The hive burns.")
	s.Press(`"`)
	s.Press("delete")
	s.Has("The hive burns.", "1 message")
	s.Lacks("The frost is near.")
	s.Press("X")
	s.Has("No messages")
	s.Press("esc")
	s.Lacks("1 message")
}

func TestGoldenHeaderNamesTheVersionOrANewerOne(t *testing.T) {
	u := &updater{}
	s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Version: "v0.1.0", Update: u.update})
	s.Has("Qatlas Files  v0.1.0")
	newer, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Version: "v0.1.0", Update: u.update,
		Newer: func(context.Context) (string, error) { return "v0.2.0", nil }})
	newer.Has("Update v0.1.0 → v0.2.0")
	newer.Golden("header-newer-100")
	u.version = "v0.2.0"
	newer.Click("Update v0.1.0")
	newer.WaitFor("v0.2.0")
}

func TestGoldenToastAndMessages(t *testing.T) {
	for _, c := range []struct {
		name          string
		width, height int
		profile       kit.ColorProfile
	}{{"100", 100, 24, kit.ProfileNone}, {"80-16-colors", 80, 24, kit.ProfileANSI16}} {
		s, w := start(t, tui.Terminal{Profile: c.profile, Charset: kit.CharsetUnicode}, c.width, c.height, tui.Options{})
		w.shell.Notify(kit.MessageError, "The hive burns.")
		w.shell.Warn("The frost is near.")
		s.Send(nil)
		s.Golden("toast-" + c.name)
		s.Wait(time.Second)
		s.Press(`"`)
		s.Golden("messages-" + c.name)
	}
}
