package tui_test

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// TestHelpAndActionsOverAForm opens both over a form with typed text, which stays.
func TestHelpAndActionsOverAForm(t *testing.T) {
	s, w := plain(t)
	var got string
	s.Run(w.shell.AskForm(tui.FormPrompt{Screen: "note/move", Title: "note.name", Yes: "note.move",
		Fields: []kit.FormField{{ID: "to", Kind: kit.FieldText, Label: "note.single"}},
		Done:   func(values map[kit.FieldID]kit.FormValue) tea.Cmd { got = values["to"].Text; return nil }}))
	s.Type("typed")
	form := s.Text()
	same := func(way string) {
		t.Helper()
		if s.Text() != form {
			t.Errorf("%s does not lead back to the form:\n%s", way, s.Text())
		}
	}
	s.Press("f9")
	s.Lacks("typed")
	s.Press("esc")
	same("esc from the help")
	s.Press("f4")
	s.Has("Actions", "next field", "Takes the values")
	s.Press("f4")
	same("f4 from the actions")
	s.Press("f4", "f9", "f4")
	same("f4 from the help over the actions")
	s.Press("f4", "/")
	s.Type("move")
	s.Press("enter", "enter")
	if got != "typed" {
		t.Errorf("the yes among the actions took %q", got)
	}
	s.Lacks("typed")
}

func TestQuestionThatEndsUnderItsActions(t *testing.T) {
	s, w := plain(t)
	open, yes := true, false
	s.Run(w.shell.Confirm(tui.Prompt{Screen: "note/drop", Title: "note.name", Question: "Really?", Consequence: "It goes.", While: func() bool { return open }},
		func() tea.Cmd { yes = true; return nil }))
	s.Send(nil)
	s.Press("k")
	s.Has("Actions", "yes")
	open = false
	s.Press("y")
	if yes {
		t.Error("the answer to a question that is gone counts")
	}
}

// TestListTakesItsHints clicks on the keys below a list without buttons.
func TestListTakesItsHints(t *testing.T) {
	s, w := plain(t)
	var got kit.ItemID
	s.Run(w.shell.Pick(tui.Pick{Screen: "note/pick", Title: "note.name", Empty: "note.reason", Columns: []kit.Column{{Title: "note.name"}},
		Items: []kit.ListItem{{ID: "a", Cells: []string{"first"}}, {ID: "b", Cells: []string{"second"}}},
		Open:  func(id kit.ItemID) tea.Cmd { got = id; return nil }}))
	s.Send(nil)
	s.Click("↓ down")
	s.Click("enter choose")
	if got != "b" {
		t.Errorf("the clicks chose %q:\n%s", got, s.Text())
	}
}
