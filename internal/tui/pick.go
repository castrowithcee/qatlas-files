package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// PickPage is the page of the key table for the buttons of a Pick. They need keys that are no text, since letters
// filter the list.
const PickPage = "pick"

// Pick is a list over the screen to choose one entry from. Typing filters it.
type Pick struct {
	// Screen names the list for the help, such as "folder/options".
	Screen       string
	Title, Empty kit.TextID
	Columns      []kit.Column
	// Groups stand in this order.
	Groups  []kit.ListGroup
	Items   []kit.ListItem
	Buttons []kit.FormButton
	// Open runs after the list has closed on the chosen entry.
	Open func(kit.ItemID) tea.Cmd
	// Menu, where not nil, gives the entries a context menu with what Open does. It returns the name of that for an entry,
	// or "" for one without a menu. The ID of an entry then has to say which one it is, never its place in the list.
	Menu func(kit.ItemID) kit.TextID
	// Choose, where not nil, comes in place of Open, and the list stays open.
	Choose func(kit.ItemID, *Picker) tea.Cmd
	// Press runs the action of a button on the marked entry. The list stays open until Close.
	Press func(kit.ActionID, kit.ItemID, *Picker) tea.Cmd
	// Start, where not nil, runs once the list shows, such as to load more entries for Fill.
	Start func(*Picker) tea.Cmd
	// Paste, where not nil, gets pasted text first and reports whether it took it. Else it goes to the filter.
	Paste func(string, *Picker) (tea.Cmd, bool)
	// Done, where not nil, runs when the list closes.
	Done func()
}

// Picker is an open Pick.
type Picker struct {
	*kit.List
	s    *Shell
	pick Pick
}

// Pick shows p.
func (s *Shell) Pick(p Pick) tea.Cmd {
	list, err := kit.NewList(kit.ListSpec{Title: p.Title, Empty: p.Empty, Columns: p.Columns, Buttons: p.Buttons, Keys: ListKeys(),
		Search: kit.SearchAsTyped, Outline: true, CloseOutside: true,
		// One click is enough where nothing else can be done with an entry.
		ClickOpens: len(p.Buttons) == 0, Menu: p.Menu != nil}, s.Keys(PickPage), s.text)
	if err != nil {
		return s.show(nil, err)
	}
	list.SetGrouped(true)
	o := &Picker{List: list, s: s, pick: p}
	if err := o.Fill(p.Groups, p.Items); err != nil {
		return s.show(nil, err)
	}
	list.Reset()
	s.show(o, nil)
	if p.Start != nil {
		return p.Start(o)
	}
	return nil
}

// Fill replaces the entries. The filter and the marked entry stay.
func (o *Picker) Fill(groups []kit.ListGroup, items []kit.ListItem) error {
	if err := o.SetGroups(groups); err != nil {
		return err
	}
	return o.SetItems(items)
}

// Showing reports whether the list is still open, also under a question.
func (o *Picker) Showing() bool { return o.s.over == overlay(o) }

// Close takes the list off the screen.
func (o *Picker) Close() {
	if o.Showing() {
		o.s.over = nil
		if o.pick.Done != nil {
			o.pick.Done()
		}
	}
}

func (o *Picker) key(msg tea.KeyPressMsg) tea.Cmd {
	// In the filter ctrl+x cuts what is selected, before it is the key of a button.
	if kit.KeyName(msg) == "ctrl+x" {
		o.Update(msg)
		if text, cut := o.s.keys.TakeCopy(); cut {
			return o.s.Copy(text)
		}
	}
	for _, b := range o.pick.Buttons {
		if o.s.Keys(PickPage).Is(msg, b.Action, o.Input()) {
			return o.press(b.Action)
		}
	}
	open, handled := o.Update(msg)
	return o.take(open, handled, o.s.keys.Is(msg, kit.ActionBack, o.Input()))
}

func (o *Picker) click(r kit.MouseResult) tea.Cmd {
	if r.Menu {
		return o.openMenu(r)
	}
	if slices.ContainsFunc(o.pick.Buttons, func(b kit.FormButton) bool { return b.Action == r.Action }) {
		return o.press(r.Action)
	}
	act := o.Click
	if r.Action != "" && r.Item == "" {
		act = func(r kit.MouseResult) (kit.ItemID, bool) { return o.Act(r.Action) }
	}
	open, handled := act(r)
	return o.take(open, handled, r.Action == kit.ActionBack || r.Zone == kit.ZoneOutside)
}

// openMenu lays the context menu of the entry r names over the list, which stays open below it.
func (o *Picker) openMenu(r kit.MouseResult) tea.Cmd {
	at, ok := o.MenuEntry(r)
	if !ok || o.pick.Menu(at) == "" {
		return nil
	}
	menu, err := o.s.newEntryMenu(r, o.table(), []kit.Hint{{Action: ActEnter, Label: o.pick.Menu(at)}}, func(kit.ActionID) bool {
		_, there := o.MenuEntry(r)
		return there && o.s.window() == overlay(o)
	}, func(kit.ActionID) tea.Cmd { return o.take(at, true, false) })
	if err != nil {
		o.s.Notify(kit.MessageError, err.Error())
	} else if menu != nil {
		o.s.above = append(o.s.above, menu)
	}
	return nil
}

// Overlay is that of the list. Its line for the filter takes no click, since typing filters at once.
func (o *Picker) Overlay(styles kit.Styles, behind string, width, height int, room kit.Rect) (string, []kit.Target, bool) {
	view, targets, ok := o.List.Overlay(styles, behind, width, height, room)
	return view, withoutFilter(targets), ok
}

func (o *Picker) View(styles kit.Styles, width, height int) (string, []kit.Target) {
	view, targets := o.List.View(styles, width, height)
	return view, withoutFilter(targets)
}

func withoutFilter(targets []kit.Target) []kit.Target {
	return slices.DeleteFunc(targets, func(t kit.Target) bool { return t.Action == kit.ActionSearch })
}

func (o *Picker) screen() string     { return o.pick.Screen }
func (o *Picker) table() *kit.Keymap { return o.s.Keys(PickPage) }

func (o *Picker) paste(text string) tea.Cmd {
	if o.pick.Paste != nil {
		if cmd, taken := o.pick.Paste(text, o); taken {
			return cmd
		}
	}
	o.Paste(text)
	return nil
}

func (o *Picker) take(open kit.ItemID, handled, back bool) tea.Cmd {
	switch {
	case open != "" && o.pick.Choose != nil:
		return o.pick.Choose(open, o)
	case open != "":
		o.Close()
		return o.pick.Open(open)
	case !handled && back:
		o.Close()
	}
	return nil
}

func (o *Picker) press(id kit.ActionID) tea.Cmd {
	marked, ok := o.Selected()
	if !ok || id == "" {
		return nil
	}
	return o.pick.Press(id, marked, o)
}
