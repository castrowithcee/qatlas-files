package tui

import (
	"context"
	"maps"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// FormPrompt asks for some values over the screen. It suits what a Prompt cannot ask, such as a path with
// suggestions.
type FormPrompt struct {
	Title  kit.TextID
	Fields []kit.FormField
	// Yes is the word on the button that takes the values.
	Yes kit.TextID
	// Complete answers what a path field asks while someone types. It runs outside the event loop, and ctx ends
	// with the next change.
	Complete func(ctx context.Context, load kit.PathLoad) kit.PathResult
	// Done runs on the event loop after a yes, which closes the prompt.
	Done func(values map[kit.FieldID]kit.FormValue) tea.Cmd
}

// formPage is the page of the key table for every FormPrompt.
const formPage = "prompt"

// formOverlay is the open FormPrompt.
type formOverlay struct {
	*kit.Form
	s      *Shell
	prompt FormPrompt
	// stop ends the suggestions that are still due.
	stop context.CancelFunc
}

// formMsg brings the suggestions for a path field of one prompt.
type formMsg struct {
	overlay *formOverlay
	result  kit.PathResult
}

// AskForm shows p.
func (s *Shell) AskForm(p FormPrompt) tea.Cmd {
	keys := kit.FormKeys{Up: ActUp, Down: ActDown, Next: ActNext, Prev: ActPrevious, PageUp: ActPageUp, PageDown: ActPageDown,
		Left: ActLeft, Right: ActRight, First: ActFirst, Last: ActLast, Enter: ActEnter, Toggle: ActToggle, Save: kit.ActionSave, Back: kit.ActionBack}
	form, err := kit.NewForm(kit.FormSpec{Title: p.Title, Fields: p.Fields, Keys: keys, CloseOutside: true,
		Buttons: []kit.FormButton{{Action: kit.ActionSave, Label: p.Yes, Primary: true}, {Action: kit.ActionBack, Label: textCancel}}}, s.Keys(formPage), s.text)
	o := &formOverlay{Form: form, s: s, prompt: p, stop: func() {}}
	if cmd := s.show(o, err); err != nil {
		return cmd
	}
	return o.suggest()
}

// key reads enter in a line of text as a yes, unless a suggestion is marked: then it takes that first.
func (o *formOverlay) key(msg tea.KeyPressMsg) tea.Cmd {
	field := o.Focused()
	if _, onButton := o.FocusedButton(); onButton || o.Input() != kit.InputText || !o.s.keys.Is(msg, ActEnter, kit.InputText) {
		return o.take(o.Update(msg))
	}
	before := o.Values()[field].Text
	o.Act(ActNext)
	o.Focus(field)
	if o.Values()[field].Text != before {
		return o.suggest()
	}
	return o.take(o.Act(kit.ActionSave))
}

func (o *formOverlay) click(r kit.MouseResult) tea.Cmd {
	if r.Action != "" && r.Item == "" {
		return o.take(o.Act(r.Action))
	}
	return o.take(o.Click(r))
}

func (o *formOverlay) paste(text string) tea.Cmd {
	o.Paste(text)
	return o.suggest()
}

func (o *formOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	switch id {
	case kit.ActionSave:
		o.close()
		return o.prompt.Done(maps.Clone(o.Values()))
	case kit.ActionBack:
		o.close()
		return nil
	}
	return o.suggest()
}

func (o *formOverlay) close() {
	o.stop()
	o.s.over = nil
}

// suggest asks for the suggestions the last change needs.
func (o *formOverlay) suggest() tea.Cmd {
	load, ok := o.TakePathLoad()
	if !ok || o.prompt.Complete == nil {
		return nil
	}
	o.stop()
	ctx, stop := context.WithCancel(context.Background())
	o.stop = stop
	return func() tea.Msg {
		return formMsg{o, o.prompt.Complete(ctx, load)}
	}
}
