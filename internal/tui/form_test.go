package tui_test

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func TestFormPrompt(t *testing.T) {
	s, w := start(t, tuitest.Plain, 80, 24, tui.Options{})
	var got []string
	ask := func() {
		s.Run(w.shell.AskForm(tui.FormPrompt{
			Title: "note.name", Yes: "note.move",
			Fields: []kit.FormField{{ID: "path", Kind: kit.FieldPath, Label: "note.single", Value: kit.FormValue{Text: "/a"}}},
			Complete: func(_ context.Context, load kit.PathLoad) kit.PathResult {
				return kit.PathResult{Token: load.Token, Entries: []kit.Suggestion{{Text: load.Typed + "1"}, {Text: load.Typed + "2"}}}
			},
			Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
				got = append(got, values["path"].Text)
				return nil
			},
		}))
		s.Send(nil)
	}
	last := func(want string) {
		t.Helper()
		if len(got) == 0 || got[len(got)-1] != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	ask()
	s.Has("/a1", "/a2")
	s.Type("b")
	s.Has("/ab2")
	s.Lacks("/a2")
	s.Press("enter")
	last("/ab")

	ask()
	s.Press("down", "down", "enter")
	s.Has("/a2/2")
	s.Click("/a2/1")
	s.Has("/a2/1/2")
	s.Press("enter")
	last("/a2/1/")

	ask()
	s.Send(tea.PasteMsg{Content: "c"})
	s.Has("/ac1")
	s.Click("F2 move")
	last("/ac")

	ask()
	s.Click("esc cancel")
	s.Lacks("/a1")
	ask()
	s.Press("esc")
	s.Lacks("/a1")
	if len(got) != 3 {
		t.Errorf("a cancelled prompt was taken: %q", got)
	}
}
