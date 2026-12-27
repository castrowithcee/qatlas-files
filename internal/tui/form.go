package tui

import (
	"context"
	"maps"
	"reflect"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// FormPrompt asks for some values over the screen. It suits what a Prompt cannot ask, such as a path with
// suggestions.
type FormPrompt struct {
	// Screen names the prompt for the help, such as "folder/rename".
	Screen string
	Title  kit.TextID
	Fields []kit.FormField
	// Sections are the ones the fields name, if any.
	Sections []kit.FormSection
	// Edits says that the values are those of something that is there already, so each change is marked beside its field.
	Edits bool
	// Yes is the word on the button that takes the values.
	Yes kit.TextID
	// Complete answers what a path field asks while someone types. It runs outside the event loop, and ctx ends
	// with the next change.
	Complete func(ctx context.Context, load kit.PathLoad) kit.PathResult
	// Check says what is wrong with the values, by field. It runs after every change on the event loop, and a yes
	// waits until nothing is wrong. Nil takes everything.
	Check func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string
	// Settle, where not nil, names what Check has to find out outside the event loop before a yes, such as whether a host
	// knows a name: work does that, and then takes the answer on the event loop. The prompt stays open meanwhile. A nil
	// work says that all is known.
	Settle func(values map[kit.FieldID]kit.FormValue) (work, then func())
	// Follow returns new values for fields that go with others. It runs after every change on the event loop, before
	// Check, and leaves out the field someone types in.
	Follow func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]kit.FormValue
	// Note says something about fields that stops no yes, by field.
	Note func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string
	// Change answers a change of the values with new texts for some fields, such as a name that follows from another
	// field. It runs on the event loop, before Check.
	Change func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string
	// Offer, where not nil, hears what the clipboard of the terminal holds, if the terminal tells, and answers as
	// Change does.
	Offer func(clipboard string, values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string
	// Replace is how many characters at the start of the first field the first typed text replaces, such as a file
	// name before its ending. The cursor stands behind them.
	Replace int
	// Done runs on the event loop after a yes, which closes the prompt.
	Done func(values map[kit.FieldID]kit.FormValue) tea.Cmd
	// Button, where it names an action of FormPage, leads to another way to fill the prompt in. It closes the prompt and
	// runs Other.
	Button kit.FormButton
	Other  func() tea.Cmd
}

// FormPage is the page of the key table for every FormPrompt.
const FormPage = "prompt"

// formOverlay is the open FormPrompt.
type formOverlay struct {
	*kit.Form
	s      *Shell
	prompt FormPrompt
	// fresh is true until the first key, while typed text still replaces the start of the first field. refused says
	// that a yes came too early, so an empty field counts as wrong too.
	fresh, refused bool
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
	buttons := []kit.FormButton{{Action: kit.ActionSave, Label: p.Yes, Primary: true}, {Action: kit.ActionBack, Label: textCancel}}
	if p.Button.Action != "" {
		buttons = slices.Insert(buttons, 1, p.Button)
	}
	form, err := kit.NewForm(kit.FormSpec{Title: p.Title, Fields: p.Fields, Sections: p.Sections, Keys: FormKeys(), CloseOutside: true,
		Buttons: buttons, ButtonsBelow: true, Creates: !p.Edits}, s.Keys(FormPage), s.text)
	o := &formOverlay{Form: form, s: s, prompt: p, fresh: p.Replace > 0, stop: func() {}}
	if cmd := s.show(o, err); err != nil {
		return cmd
	}
	if o.fresh {
		o.Act(ActFirst)
		for range p.Replace {
			o.Act(ActRight)
		}
	}
	cmd := o.changed()
	o.MarkSaved() // what the prompt filled in itself is no change, and the first values may have held a secret
	if p.Offer != nil {
		return tea.Batch(cmd, tea.ReadClipboard)
	}
	return cmd
}

// offer hands the clipboard to the prompt.
func (o *formOverlay) offer(clipboard string) tea.Cmd {
	if o.prompt.Offer == nil || clipboard == "" {
		return nil
	}
	o.set(o.prompt.Offer(clipboard, o.Values()))
	return o.changed()
}

func (o *formOverlay) set(texts map[kit.FieldID]string) {
	for id, text := range texts {
		v := o.Values()[id]
		if v.Text != text {
			v.Text = text
			_ = o.SetValue(id, v) // only a mistake in the prompt names a field it lacks
		}
	}
}

// replace deletes what the first typed or pasted text replaces.
func (o *formOverlay) replace(text string) {
	if o.fresh && text != "" {
		o.Update(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	}
	o.fresh = false
}

// key reads enter in a line of text as a yes, unless a suggestion is marked: then it takes that first.
func (o *formOverlay) key(msg tea.KeyPressMsg) tea.Cmd {
	o.replace(msg.Text)
	field := o.Focused()
	if _, onButton := o.FocusedButton(); onButton || o.Input() != kit.InputText || !o.s.keys.Is(msg, ActEnter, kit.InputText) {
		return o.take(o.Update(msg))
	}
	before := o.Values()[field].Text
	o.Act(ActNext)
	o.Focus(field)
	if o.Values()[field].Text != before {
		return o.changed()
	}
	return o.take(o.Act(kit.ActionSave))
}

func (o *formOverlay) click(r kit.MouseResult) tea.Cmd {
	o.fresh = false
	if r.Action != "" && r.Item == "" && !o.Unfolded() {
		return o.take(o.Act(r.Action))
	}
	return o.take(o.Click(r))
}

func (o *formOverlay) screen() string     { return o.prompt.Screen }
func (o *formOverlay) table() *kit.Keymap { return o.s.Keys(FormPage) }

// Hints call the yes by its own word, as its button does.
func (o *formOverlay) Hints() []kit.Hint {
	out := o.Form.Hints()
	for i := range out {
		if out[i].Action == kit.ActionSave {
			out[i].Label = o.prompt.Yes
		}
	}
	return out
}

func (o *formOverlay) paste(text string) tea.Cmd {
	o.replace(text)
	o.Paste(text)
	return o.changed()
}

func (o *formOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	switch {
	case id == "":
	case id == kit.ActionSave:
		return o.save()
	case id == kit.ActionBack:
		o.close()
		return nil
	case id == o.prompt.Button.Action:
		o.close()
		return o.prompt.Other()
	}
	return o.changed()
}

// save takes a yes.
func (o *formOverlay) save() tea.Cmd {
	o.refused = true
	if wrong := o.check(); len(wrong) > 0 {
		for _, f := range o.prompt.Fields {
			if wrong[f.ID] != "" {
				o.Focus(f.ID)
				break
			}
		}
		return nil
	}
	values := maps.Clone(o.Values())
	if o.prompt.Settle != nil {
		if work, then := o.prompt.Settle(values); work != nil {
			return o.s.Background(work, func() tea.Cmd {
				then()
				if o.s.over != overlay(o) {
					return nil
				}
				// Other values by now are no part of that yes.
				if !reflect.DeepEqual(values, o.Values()) {
					o.check()
					return nil
				}
				return o.save()
			})
		}
	}
	o.close()
	return o.prompt.Done(values)
}

// changed follows the last key or click.
func (o *formOverlay) changed() tea.Cmd {
	if o.prompt.Follow != nil {
		for id, v := range o.prompt.Follow(o.Values()) {
			_ = o.SetValue(id, v) // the prompt knows its own fields
		}
	}
	if o.prompt.Change != nil {
		o.set(o.prompt.Change(o.Values()))
	}
	o.check()
	return o.suggest()
}

// check shows what is wrong and returns it. An empty field is no mistake before a yes.
func (o *formOverlay) check() map[kit.FieldID]string {
	values := o.Values()
	var wrong, notes map[kit.FieldID]string
	if o.prompt.Check != nil {
		wrong = o.prompt.Check(values)
	}
	if o.prompt.Note != nil {
		notes = o.prompt.Note(values)
	}
	var warnings []kit.FormWarning
	for _, f := range o.prompt.Fields {
		if text := wrong[f.ID]; text != "" && (o.refused || values[f.ID].Text != "") {
			warnings = append(warnings, kit.FormWarning{Field: f.ID, Text: text})
		} else if notes[f.ID] != "" {
			warnings = append(warnings, kit.FormWarning{Field: f.ID, Text: notes[f.ID]})
		}
	}
	o.SetWarnings(warnings)
	return wrong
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
