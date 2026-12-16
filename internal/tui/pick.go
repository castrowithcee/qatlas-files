package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// PickPage is the page of the key table for the buttons of a Pick. They need keys that are no text, since letters
// filter the list.
const PickPage = "pick"

// Pick is a list over the screen to choose one entry from. Typing filters it.
type Pick struct {
	Title, Empty kit.TextID
	Columns      []kit.Column
	// Groups stand in this order.
	Groups  []kit.ListGroup
	Items   []kit.ListItem
	Buttons []kit.FormButton
	// Open runs after the list has closed on the chosen entry.
	Open func(kit.ItemID) tea.Cmd
	// Choose, where not nil, comes in place of Open, and the list stays open.
	Choose func(kit.ItemID, *Picker) tea.Cmd
	// Press runs the action of a button on the marked entry. The list stays open until Close.
	Press func(kit.ActionID, kit.ItemID, *Picker) tea.Cmd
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
		Search: kit.SearchAsTyped, Outline: true, CloseOutside: true, ClickOpens: true}, s.Keys(PickPage), s.text)
	if err != nil {
		return s.show(nil, err)
	}
	list.SetGrouped(true)
	o := &Picker{List: list, s: s, pick: p}
	if err := o.Fill(p.Groups, p.Items); err != nil {
		return s.show(nil, err)
	}
	list.Reset()
	return s.show(o, nil)
}

// Fill replaces the entries. The filter and the marked entry stay.
func (o *Picker) Fill(groups []kit.ListGroup, items []kit.ListItem) error {
	if err := o.SetGroups(groups); err != nil {
		return err
	}
	return o.SetItems(items)
}

// Close takes the list off the screen.
func (o *Picker) Close() {
	if o.s.over == overlay(o) {
		o.s.over = nil
	}
}

func (o *Picker) key(msg tea.KeyPressMsg) tea.Cmd {
	for _, b := range o.pick.Buttons {
		if o.s.Keys(PickPage).Is(msg, b.Action, o.Input()) {
			return o.press(b.Action)
		}
	}
	open, handled := o.Update(msg)
	return o.take(open, handled, o.s.keys.Is(msg, kit.ActionBack, o.Input()))
}

func (o *Picker) click(r kit.MouseResult) tea.Cmd {
	open, handled := o.Click(r)
	if !handled && r.Zone != kit.ZoneOutside && r.Action != kit.ActionBack {
		return o.press(r.Action)
	}
	return o.take(open, handled, true)
}

func (o *Picker) paste(text string) tea.Cmd { o.Paste(text); return nil }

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
