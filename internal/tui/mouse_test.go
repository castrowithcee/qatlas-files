package tui_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func TestCtrlCInATextFieldQuitsNothing(t *testing.T) {
	s, _ := plain(t)
	s.Press(":")
	s.Type("tab")
	s.Press("ctrl+c")
	if s.Quit || s.Raw != "" {
		t.Fatalf("without a selection: quit %v, copied %q", s.Quit, s.Raw)
	}
	s.Press("ctrl+a", "ctrl+c")
	if s.Quit || s.Raw == "" {
		t.Errorf("with a selection: quit %v, copied %q", s.Quit, s.Raw)
	}
	s.Press("esc", "ctrl+c")
	if !s.Quit {
		t.Error("ctrl+c no longer quits where nothing is typed")
	}
}

// TestPointerShowsWhatAClickHits moves the pointer without a button, which reaches no tab.
func TestPointerShowsWhatAClickHits(t *testing.T) {
	s, w := start(t, tui.Terminal{Profile: kit.ProfileANSI16, Charset: kit.CharsetUnicode}, 100, 24, tui.Options{})
	plain, got := s.View(), len(w.tabs[0].got)
	s.Send(tea.MouseMotionMsg{X: 2, Y: 3, Button: tea.MouseNone})
	if s.View() == plain {
		t.Error("the button under the pointer looks like the others")
	}
	s.Send(tea.MouseMotionMsg{X: 2, Y: 20, Button: tea.MouseNone})
	if s.View() != plain {
		t.Error("the highlight stays where the pointer left")
	}
	if len(w.tabs[0].got) != got {
		t.Errorf("the tab got %v", w.tabs[0].got[got:])
	}
}

// TestClickClosesAnOpenList clicks beside the open list of a choice field, on nothing and on a button.
func TestClickClosesAnOpenList(t *testing.T) {
	for _, beside := range []string{"Which way?", "cancel ]"} {
		s, w := plain(t)
		var taken int
		s.Run(w.shell.AskForm(tui.FormPrompt{Screen: "note/form", Title: "note.name", Yes: "note.move",
			Fields: []kit.FormField{{ID: "way", Kind: kit.FieldChoice, Label: "note.single", Hint: "note.reason",
				Choices: []kit.Choice{{ID: "a", Text: "short"}, {ID: "b", Text: "long"}}, Value: kit.FormValue{Choice: "a"}}},
			Done: func(map[kit.FieldID]kit.FormValue) tea.Cmd { taken++; return nil }}))
		s.Send(nil)
		s.Press("enter")
		s.Has("long")
		if beside == "Which way?" {
			s.ClickAt(30, rowOf(s, "note ═")+1)
		} else {
			s.Click(beside)
		}
		s.Lacks("long")
		s.Has("short", "cancel ]")
		if taken > 0 {
			t.Error("the form was taken")
		}
	}
}

// rowOf is the row that shows text.
func rowOf(s *tuitest.Screen, text string) int {
	before, _, _ := strings.Cut(s.Text(), text)
	return strings.Count(before, "\n")
}

func TestAClickOnAToastOnlyClosesIt(t *testing.T) {
	s, w := plain(t)
	w.shell.Notify(kit.MessageWarning, "The hive is asleep.")
	s.Send(nil)
	s.Has("The hive is asleep.")
	got := len(w.tabs[0].got)
	s.Click("The hive")
	s.Lacks("The hive is asleep.")
	if len(w.tabs[0].got) != got {
		t.Errorf("the tab got %v", w.tabs[0].got[got:])
	}
}
