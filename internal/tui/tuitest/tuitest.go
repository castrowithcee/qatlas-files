// Package tuitest drives the interface in tests without a terminal: it types, clicks on what the screen shows and
// compares the screen with golden files.
package tuitest

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// updateEnv makes Golden write the files again; `just snap-update` sets it.
const updateEnv = "SNAP_UPDATE"

// Screen is a running interface.
type Screen struct {
	t     *testing.T
	model tea.Model
	// shell is the frame, nil without an area.
	shell *tui.Shell
	inbox chan tea.Msg
	// async runs commands beside the test, see NewAsync.
	async bool
	// Quit is set once the program would end.
	Quit bool
	// Raw is what was written to the terminal past the screen, such as the clipboard.
	Raw string
	// HidePlace keeps the line with the place out of golden files, for a folder that each run names anew.
	HidePlace bool
	// now is the clock of the interface. It moves only with Wait and WaitFor.
	now time.Time
	// due is the message the interface waits for, which Wait delivers.
	due tea.Msg
	end sync.Once
}

// Plain is a terminal without colour that draws Unicode.
var Plain = tui.Terminal{Profile: kit.ProfileNone, Charset: kit.CharsetUnicode}

// New starts the interface in width by height cells. Without a Store it gets one in a folder of the test.
func New(t *testing.T, term tui.Terminal, width, height int, opts tui.Options) *Screen {
	t.Helper()
	return start(t, term, width, height, opts, false)
}

// NewAsync is New for commands that wait, such as those for a slow host. They run in the background, and their
// messages reach the interface only through Receive and WaitFor.
func NewAsync(t *testing.T, term tui.Terminal, width, height int, opts tui.Options) *Screen {
	t.Helper()
	return start(t, term, width, height, opts, true)
}

func start(t *testing.T, term tui.Terminal, width, height int, opts tui.Options, async bool) *Screen {
	t.Helper()
	if opts.Store == nil {
		opts.Store = Store(t, t.TempDir())
	}
	s := &Screen{t: t, inbox: make(chan tea.Msg, 64), async: async, now: time.Date(2001, 9, 9, 3, 46, 40, 0, time.Local)}
	if len(opts.Areas) > 0 {
		first := opts.Areas[0]
		opts.Areas = slices.Clone(opts.Areas)
		opts.Areas[0] = func(shell *tui.Shell) tui.Area { s.shell = shell; return first(shell) }
	}
	m, err := tui.New(opts, term)
	if err != nil {
		t.Fatal(err)
	}
	s.model = m
	m.Attach(func(msg tea.Msg) { s.inbox <- msg })
	m.Clock(func() time.Time { return s.now })
	m.Ticker(func(_ time.Duration, msg tea.Msg) tea.Cmd {
		s.due = msg
		return nil
	})
	t.Cleanup(s.End)
	s.do(m.Init())
	s.Send(tea.WindowSizeMsg{Width: width, Height: height})
	return s
}

// End ends the program, as after a signal where the person has not ended it. Every other use comes before it.
func (s *Screen) End() { s.end.Do(s.model.(tui.Model).Close) }

// Store opens the files of qfiles in dir.
func Store(t *testing.T, dir string) *store.Store {
	t.Helper()
	s, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// Send hands msg to the interface and runs every command that follows. A command must not wait for an answer of
// the person; start such work in a goroutine and use WaitFor.
func (s *Screen) Send(msg tea.Msg) {
	var cmd tea.Cmd
	s.model, cmd = s.model.Update(msg)
	s.do(cmd)
}

// Run runs a command an area returned outside of Update.
func (s *Screen) Run(cmd tea.Cmd) { s.do(cmd) }

// Changed tells every tab that the folder at and those below it have changed.
func (s *Screen) Changed(at fsys.Location) { s.Run(s.shell.Tell(tui.FoldersChanged{Below: &at})) }

func (s *Screen) do(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	if s.async {
		go func() {
			select {
			case s.inbox <- cmd():
			case <-s.t.Context().Done():
			}
		}()
		return
	}
	s.handle(cmd())
}

func (s *Screen) handle(msg tea.Msg) {
	switch msg := msg.(type) {
	case nil:
	case tea.BatchMsg:
		for _, one := range msg {
			s.do(one)
		}
	case tea.QuitMsg:
		s.Quit = true
	case tea.RawMsg:
		s.Raw += msg.Msg.(string)
	default:
		// What the runtime answers itself, such as a question for the colours, stays without effect.
		if reflect.TypeOf(msg).PkgPath() != reflect.TypeOf(tea.QuitMsg{}).PkgPath() {
			s.Send(msg)
		}
	}
}

// Receive waits for one message of background work and hands it to the interface.
func (s *Screen) Receive() {
	s.t.Helper()
	select {
	case msg := <-s.inbox:
		s.handle(msg)
	case <-time.After(testwait.Scaled(5 * time.Second)):
		s.t.Fatalf("no message of background work arrives:\n%s", s.Text())
	}
}

// Drain hands every message that has arrived to the interface, for work that shows nothing on the screen.
func (s *Screen) Drain() {
	for {
		select {
		case msg := <-s.inbox:
			s.handle(msg)
		case <-time.After(testwait.Scaled(10 * time.Millisecond)):
			return
		}
	}
}

// Wait lets time pass for the interface, and hands it what it asked to hear after a while.
func (s *Screen) Wait(d time.Duration) {
	s.now = s.now.Add(d)
	if msg := s.due; msg != nil {
		s.due = nil
		s.Send(msg)
	}
}

// WaitFor takes messages of background work until the screen shows text, and leaves the person the time to read it.
func (s *Screen) WaitFor(text string) {
	s.t.Helper()
	// Work that repeats itself sends messages without end.
	for end := time.Now().Add(testwait.Scaled(10 * time.Second)); !s.shows(text); {
		if time.Now().After(end) {
			s.t.Fatalf("the screen never shows %q:\n%s", text, s.Text())
		}
		s.Receive()
	}
	s.Wait(time.Second)
}

var named = map[string]tea.Key{
	"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape}, "tab": {Code: tea.KeyTab}, "backspace": {Code: tea.KeyBackspace}, "delete": {Code: tea.KeyDelete},
	"up": {Code: tea.KeyUp}, "down": {Code: tea.KeyDown}, "left": {Code: tea.KeyLeft}, "right": {Code: tea.KeyRight},
	"home": {Code: tea.KeyHome}, "end": {Code: tea.KeyEnd}, "space": {Code: tea.KeySpace, Text: " "},
	"pgup": {Code: tea.KeyPgUp}, "pgdown": {Code: tea.KeyPgDown},
	"alt+left": {Code: tea.KeyLeft, Mod: tea.ModAlt}, "alt+right": {Code: tea.KeyRight, Mod: tea.ModAlt},
	"f2": {Code: tea.KeyF2}, "f3": {Code: tea.KeyF3}, "f4": {Code: tea.KeyF4}, "f5": {Code: tea.KeyF5}, "f6": {Code: tea.KeyF6}, "f7": {Code: tea.KeyF7}, "f8": {Code: tea.KeyF8}, "f9": {Code: tea.KeyF9},
	"ctrl+c": {Code: 'c', Mod: tea.ModCtrl}, "ctrl+x": {Code: 'x', Mod: tea.ModCtrl}, "ctrl+s": {Code: 's', Mod: tea.ModCtrl}, "ctrl+a": {Code: 'a', Mod: tea.ModCtrl}, "ctrl+v": {Code: 'v', Mod: tea.ModCtrl}, "ctrl+y": {Code: 'y', Mod: tea.ModCtrl}, "ctrl+z": {Code: 'z', Mod: tea.ModCtrl}, "alt+z": {Code: 'z', Mod: tea.ModAlt}, "ctrl+l": {Code: 'l', Mod: tea.ModCtrl}, "ctrl+r": {Code: 'r', Mod: tea.ModCtrl}, "ctrl+]": {Code: ']', Mod: tea.ModCtrl},
	"ctrl+pgup": {Code: tea.KeyPgUp, Mod: tea.ModCtrl}, "ctrl+pgdown": {Code: tea.KeyPgDown, Mod: tea.ModCtrl},
	"alt+shift+left":  {Code: tea.KeyLeft, Mod: tea.ModAlt | tea.ModShift},
	"alt+shift+right": {Code: tea.KeyRight, Mod: tea.ModAlt | tea.ModShift},
}

// Press presses keys by name, such as "enter" or "q".
func (s *Screen) Press(keys ...string) {
	s.t.Helper()
	for _, name := range keys {
		key, ok := named[name]
		if !ok {
			runes := []rune(name)
			if len(runes) != 1 {
				s.t.Fatalf("unknown key %q", name)
			}
			key = tea.Key{Code: runes[0], Text: name}
		}
		s.Send(tea.KeyPressMsg(key))
	}
}

// Choose takes the value that stands steps below the one in force, for the choice field with the focus.
func (s *Screen) Choose(steps int) {
	s.t.Helper()
	s.Press("enter")
	for range steps {
		s.Press("down")
	}
	s.Press("enter")
}

// Type types text one character at a time.
func (s *Screen) Type(text string) {
	s.t.Helper()
	for _, r := range text {
		s.Press(string(r))
	}
}

// Command runs the action name of the command search.
func (s *Screen) Command(name string) {
	s.t.Helper()
	s.Press(":")
	s.Type(name)
	s.Press("enter")
}

// Click clicks on the first place the screen shows text.
func (s *Screen) Click(text string) {
	s.t.Helper()
	s.ClickAt(s.find(text))
}

// DoubleClick is two quick clicks on the first place the screen shows text.
func (s *Screen) DoubleClick(text string) {
	s.t.Helper()
	x, y := s.find(text)
	s.ClickAt(x, y)
	s.press(x, y)
}

// find is the cell where the screen first shows text.
func (s *Screen) find(text string) (x, y int) {
	s.t.Helper()
	for y, line := range strings.Split(s.Text(), "\n") {
		if before, _, ok := strings.Cut(line, text); ok {
			return ansi.StringWidth(before), y
		}
	}
	s.t.Fatalf("the screen does not show %q:\n%s", text, s.Text())
	return 0, 0
}

// ClickArea clicks on an area in the navigation, whose name may be a part of that of the product above.
func (s *Screen) ClickArea(name string) {
	s.t.Helper()
	line := strings.Split(s.Text(), "\n")[1]
	before, _, ok := strings.Cut(line, name)
	if !ok {
		s.t.Fatalf("the navigation does not show %q: %q", name, line)
	}
	s.ClickAt(ansi.StringWidth(before), 1)
}

// ClickAt clicks on a cell, slowly enough that no two clicks are a double click.
func (s *Screen) ClickAt(x, y int) {
	s.Wait(kit.DoubleClickTime + time.Millisecond)
	s.press(x, y)
}

// RightClick clicks with the right button on the first place the screen shows text.
func (s *Screen) RightClick(text string) {
	s.t.Helper()
	s.Hold(text, tea.MouseRight, 0, 0)
}

// Hold presses button together with mod on the first place the screen shows text, and lets go after the time.
func (s *Screen) Hold(text string, button tea.MouseButton, mod tea.KeyMod, after time.Duration) {
	s.t.Helper()
	x, y := s.find(text)
	s.HoldAt(x, y, button, mod, after)
}

// HoldAt is Hold on a cell.
func (s *Screen) HoldAt(x, y int, button tea.MouseButton, mod tea.KeyMod, after time.Duration) {
	s.Wait(kit.DoubleClickTime + time.Millisecond)
	mouse := tea.Mouse{X: x, Y: y, Button: button, Mod: mod}
	s.Send(tea.MouseClickMsg(mouse))
	s.Wait(after)
	s.Send(tea.MouseReleaseMsg(mouse))
}

// MenuNames are the actions of the open context menu in their order, nil without one.
func (s *Screen) MenuNames() []string {
	if s.model.(tui.Model).Seen().Screen != "contextmenu" {
		return nil
	}
	lines := strings.Split(s.Text(), "\n")
	at, from := 0, 0
	for i, line := range lines { // a window below the menu begins above it
		if corner := strings.LastIndex(line, "╔"); corner >= 0 {
			at, from = ansi.StringWidth(line[:corner]), i+1
		}
	}
	var out []string
	for _, line := range lines[from:] {
		row, _, _ := strings.Cut(ansi.TruncateLeft(line, at+4, ""), "║")
		fields := strings.Fields(row)
		if len(fields) < 2 || strings.HasPrefix(row, "═") {
			break
		}
		out = append(out, strings.Join(fields[1:], " "))
	}
	return out
}

func (s *Screen) press(x, y int) {
	mouse := tea.Mouse{X: x, Y: y, Button: tea.MouseLeft}
	s.Send(tea.MouseClickMsg(mouse))
	s.Send(tea.MouseReleaseMsg(mouse))
}

// LastFolder is the folder the calling shell would go to.
func (s *Screen) LastFolder() string { return s.model.(tui.Model).LastFolder() }

// Text is the screen without escape sequences.
func (s *Screen) Text() string { return ansi.Strip(s.View()) }

// View is the screen as the terminal gets it.
func (s *Screen) View() string { return s.model.View().Content }

// Mouse says whether the interface asks the terminal for the mouse.
func (s *Screen) Mouse() bool { return s.model.View().MouseMode != tea.MouseModeNone }

// Pictures counts the pictures on the screen.
func (s *Screen) Pictures() int { return len(s.model.View().Images) }

// Photos are the pictures on the screen that are no icons.
func (s *Screen) Photos() []tea.Image {
	var out []tea.Image
	for _, im := range s.model.View().Images {
		if im.Width != 2 || im.Height != 1 { // icons take two cells of one line
			out = append(out, im)
		}
	}
	return out
}

// Toast is what the toast on the screen says in one line, or "".
func (s *Screen) Toast() string {
	lines := strings.Split(s.Text(), "\n")
	for y := len(lines) - 1; y >= 0; y-- {
		before, _, ok := strings.Cut(lines[y], "╭")
		if !ok {
			continue
		}
		var words []string
		left := ansi.StringWidth(before)
		for _, line := range lines[y+1:] {
			line = strings.Trim(ansi.TruncateLeft(line, left, ""), "│━ ")
			if strings.HasPrefix(line, "╰") {
				break
			}
			words = append(words, line)
		}
		return strings.TrimSpace(strings.Join(words, " "))
	}
	return ""
}

// shows reports whether the screen shows text, in a toast also over several lines.
func (s *Screen) shows(text string) bool {
	return strings.Contains(s.Text(), text) || strings.Contains(s.Toast(), text)
}

// Has fails unless the screen shows every text.
func (s *Screen) Has(texts ...string) {
	s.t.Helper()
	for _, text := range texts {
		if !s.shows(text) {
			s.t.Errorf("the screen lacks %q:\n%s", text, s.Text())
		}
	}
}

// Lacks fails if the screen shows one of the texts.
func (s *Screen) Lacks(texts ...string) {
	s.t.Helper()
	for _, text := range texts {
		if s.shows(text) {
			s.t.Errorf("the screen shows %q:\n%s", text, s.Text())
		}
	}
}

// Golden compares the screen with testdata/<name>.golden, escape sequences included.
func (s *Screen) Golden(name string) {
	s.t.Helper()
	view := s.View()
	if lines := strings.Split(view, "\n"); s.HidePlace && len(lines) > 5 {
		lines[5] = "(place)"
		view = strings.Join(lines, "\n")
	}
	got, file := view+"\n", filepath.Join("testdata", name+".golden")
	if os.Getenv(updateEnv) != "" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			s.t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			s.t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		s.t.Fatal(err)
	}
	if got != string(want) {
		s.t.Errorf("the screen differs from %s; `just snap-update` writes it again\ngot:\n%s\nwant:\n%s", file, got, want)
	}
}
