package tui

import (
	"io/fs"
	"maps"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Seen is the screen as a test of all screens uses it: what the person can press and click now.
type Seen struct {
	// Screen names the window that has the input, or the kind of the page or tab.
	Screen string
	Window bool
	Mouse  *kit.MouseMap
	Keys   *kit.Keymap
	Hints  []kit.Hint
	Input  kit.InputFocus
	// Overview is the open action overview, else nil.
	Overview *kit.ActionOverview
	// Message is what the toast was last told, until a click on it takes it away, else nil.
	Message *kit.Message
	// Refused says that Message tells why an action of this kind of tab cannot run now.
	Refused bool
	// Look changes with the theme and the language.
	Look string
}

// Seen is what shows since the last Update.
func (m Model) Seen() Seen {
	s := m.s
	out := Seen{Screen: string(s.activeKind()), Mouse: s.mouse, Keys: s.pageKeys(), Hints: s.bar, Input: s.input(), Message: s.message,
		Look: s.prefs.Theme + " " + s.prefs.Language}
	out.Refused = s.message != nil && s.message == s.refused.message && len(s.refused.action.Pages) > 0
	if o := s.top(); o != nil {
		out.Window = true
		out.Screen, out.Keys, out.Hints, out.Input = o.screen(), o.table(), o.Hints(), o.Input()
		if a, ok := o.(actionsOverlay); ok {
			out.Overview = a.ActionOverview
		}
	}
	return out
}

// Dismiss takes the toast away as its time would.
func (m Model) Dismiss() { m.s.message = nil }

// Ticker replaces what asks for a message after a while, for tests.
func (m Model) Ticker(tick func(d time.Duration, msg tea.Msg) tea.Cmd) { m.s.tick = tick }

// Unsized reports that another tab or page shows than at the last Draw, which does not know how large it is yet. Update
// never leaves it like that.
func (m Model) Unsized() bool { return m.s.Active() != m.s.sized }

// Texts are those of the frame and of every area.
func (m Model) Texts() i18n.Catalogs[kit.TextID] { return m.s.texts }

// Kinds are the kinds of all tabs and pages, with the one in force while no tab is open.
func (m Model) Kinds() []Kind {
	return append(slices.Sorted(maps.Keys(m.s.kinds)), noTab)
}

// Help is the folder of help pages of the frame and of every area, and tells whether a placeholder names an action.
func (m Model) Help() (pages fs.FS, action func(name string) bool) {
	known := map[kit.ActionID]bool{}
	for _, a := range m.s.keys.Actions() {
		known[a.ID] = true
	}
	return m.s.help, func(name string) bool { return known[kit.ActionID(name)] }
}
