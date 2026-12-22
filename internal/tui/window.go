package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Part is a part of the kit that stands over the screen with its own keys and drawing, such as the snippet picker.
type Part interface {
	kit.Modal
	Paste(text string) bool
	Input() kit.InputFocus
}

// Window puts a Part over the screen.
type Window struct {
	// Screen names the window for the help, such as "snippets".
	Screen string
	Part   Part
	// Answer takes what the part answers, such as the key to go back. The window stays open until close runs.
	Answer func(act kit.ActionID, close func()) tea.Cmd
}

// Show puts w over the screen. The part reads the keys of Keys(FormPage).
func (s *Shell) Show(w Window) { s.over = &windowOverlay{w.Part, s, w} }

// FormKeys are the keys of a form in any area.
func FormKeys() kit.FormKeys {
	return kit.FormKeys{Up: ActUp, Down: ActDown, Next: ActNext, Prev: ActPrevious, PageUp: ActPageUp, PageDown: ActPageDown,
		Left: ActLeft, Right: ActRight, First: ActFirst, Last: ActLast, Enter: ActEnter, Toggle: ActToggle, Save: kit.ActionSave, Back: kit.ActionBack}
}

type windowOverlay struct {
	Part
	s      *Shell
	window Window
}

func (o *windowOverlay) screen() string     { return o.window.Screen }
func (o *windowOverlay) table() *kit.Keymap { return o.s.Keys(FormPage) }

func (o *windowOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o *windowOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }

// hintKeys are the keys behind those hints of the footer that a part reads only as a key press.
var hintKeys = map[kit.ActionID]tea.KeyPressMsg{
	ActEnter: {Code: tea.KeyEnter}, ActUp: {Code: tea.KeyUp}, ActDown: {Code: tea.KeyDown}, ActNext: {Code: tea.KeyTab},
	ActPrevious: {Code: tea.KeyTab, Mod: tea.ModShift}, kit.ActionSave: {Code: tea.KeyF2},
}

func (o *windowOverlay) click(r kit.MouseResult) tea.Cmd {
	if key, ok := hintKeys[r.Action]; ok && r.Item == "" {
		return o.key(key)
	}
	return o.take(o.Click(r))
}

func (o *windowOverlay) take(act kit.ActionID, _ bool) tea.Cmd {
	if act == "" {
		return nil
	}
	return o.window.Answer(act, func() { o.s.drop(o) })
}
