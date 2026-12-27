package tui

import (
	"cmp"
	"math"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Pointed is what the context menu of an entry is about.
type Pointed struct {
	// ID says which entry it is, and which others are selected with it: never its place in the list. While it stays the
	// same, an action does what the person chose.
	ID string
	// Several says that more than one entry is selected and the one under the pointer is among them.
	Several bool
}

// EntryPointer is a Tab with entries that have a context menu, whose targets set kit.Target.Menu.
type EntryPointer interface {
	// PointAt marks the entry r asks the menu for and changes nothing else. It reports false where r names none or the
	// entry is gone. The frame asks as the menu opens, and with the same r before an action runs. After the first time
	// Tab.Update gets r too: a selection the entry is not part of ends then, so that the menu is for this entry alone.
	PointAt(r kit.MouseResult) (Pointed, bool)
}

// OneEntry is an Action.OnEntry for what is about the marked entry alone, whatever is selected.
func OneEntry(_ Tab, several bool) bool { return !several }

// EachEntry is an Action.OnEntry for what is about the selected entries, or the marked one where none is.
func EachEntry(Tab, bool) bool { return true }

// contextOverlay is the context menu of an entry.
type contextOverlay struct {
	*kit.ContextMenu
	s    *Shell
	keys *kit.Keymap
}

func (o *contextOverlay) screen() string        { return "contextmenu" }
func (o *contextOverlay) table() *kit.Keymap    { return o.keys }
func (o *contextOverlay) Input() kit.InputFocus { return kit.InputNavigation }
func (o *contextOverlay) paste(string) tea.Cmd  { return nil }

func (o *contextOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o *contextOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }

func (o *contextOverlay) take(act kit.ActionID, _ bool) tea.Cmd {
	if act == "" {
		return nil
	}
	o.s.drop(o)
	if act == kit.ActionBack {
		return nil
	}
	return o.s.run(act)
}

// openEntryMenu opens the context menu of the entry r names, where anything can be done with it.
func (s *Shell) openEntryMenu(r kit.MouseResult) tea.Cmd {
	tab := s.Active()
	t, ok := tab.(EntryPointer)
	if !ok {
		return nil
	}
	at, ok := t.PointAt(r)
	if !ok {
		return nil
	}
	cmd := s.toTab(r)
	keys := s.pageKeys()
	menu, err := kit.NewContextMenu(kit.ContextMenuSpec{X: r.X, Y: r.Y, Actions: s.entryHints(at.Several),
		Keys: kit.ContextMenuKeys{Up: ActUp, Down: ActDown, Enter: ActEnter, Back: kit.ActionBack},
		Acts: func(id kit.ActionID) bool {
			if s.Active() == tab {
				if now, ok := t.PointAt(r); ok && now.ID == at.ID && s.onEntry(id, now.Several) {
					return true
				}
			}
			s.Notify(kit.MessageWarning, s.text.Lookup(textEntryChanged))
			return false
		}}, keys, s.text)
	if err != nil {
		return tea.Batch(cmd, s.show(nil, err))
	}
	if len(menu.Actions()) > 0 {
		s.over = &contextOverlay{menu, s, keys}
	}
	return cmd
}

// onEntry reports whether the action id is still about the entry of an open menu. What the tab reads itself always is.
func (s *Shell) onEntry(id kit.ActionID, several bool) bool {
	a, ok := s.action(id)
	return !ok || s.refusal(a) != "" || a.OnEntry(s.Active(), several) // run says why it is refused
}

// entryHints are the actions that can run on the entry under the pointer now, the most important ones first.
func (s *Shell) entryHints(several bool) []kit.Hint {
	var out []kit.Hint
	for _, h := range s.tabHints() {
		if h.Action == ActEnter && h.Label != kit.TextKeyChoose && !several {
			out = append(out, kit.Hint{Action: h.Action, Label: h.Label, Priority: tabPriorities[ActEnter]})
		}
	}
	for _, a := range s.actions.in(s.activeKind()) {
		// The kit names each action with its key, and only a kind of tab the action works in is one OnEntry knows.
		if a.OnEntry == nil || len(a.DefaultKeys) == 0 || s.refusal(a) != "" || !a.OnEntry(s.Active(), several) {
			continue
		}
		out = append(out, kit.Hint{Action: a.ID, Label: cmp.Or(a.Short, a.label(s.Active())), Priority: cmp.Or(a.Priority, math.MaxInt)})
	}
	slices.SortStableFunc(out, func(a, b kit.Hint) int { return cmp.Compare(a.Priority, b.Priority) })
	return out
}
