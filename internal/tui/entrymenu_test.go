package tui_test

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// TestContextMenuOverAList opens the menu of an entry of a list over the screen, which changes meanwhile.
func TestContextMenuOverAList(t *testing.T) {
	items := func(ids ...string) (out []kit.ListItem) {
		for _, id := range ids {
			out = append(out, kit.ListItem{ID: kit.ItemID(id), Cells: []string{"entry " + id}})
		}
		return out
	}
	for name, c := range map[string]struct {
		after []string
		want  kit.ItemID
	}{"moved": {[]string{"new", "newer", "b", "a"}, "b"}, "gone": {[]string{"a", "new"}, ""}} {
		s, w := plain(t)
		var got kit.ItemID
		var open *tui.Picker
		s.Run(w.shell.Pick(tui.Pick{Screen: "note/pick", Title: "note.name", Empty: "note.reason", Columns: []kit.Column{{Title: "note.name"}},
			Items: items("a", "b", "fixed"),
			Menu: func(id kit.ItemID) kit.TextID {
				if id == "fixed" {
					return ""
				}
				return "note.take"
			},
			Start: func(p *tui.Picker) tea.Cmd { open = p; return nil },
			Open:  func(id kit.ItemID) tea.Cmd { got = id; return nil }}))
		s.Send(nil)
		s.RightClick("entry fixed")
		if names := s.MenuNames(); names != nil {
			t.Errorf("an entry without an action has the menu %q", names)
		}
		s.RightClick("entry b")
		if names := s.MenuNames(); !slices.Equal(names, []string{"take"}) {
			t.Errorf("the menu holds %q", names)
		}
		s.Press("esc")
		s.RightClick("entry b")
		s.Click("Type to search")
		s.Has(">     entry b", "entry a")
		if s.MenuNames() != nil || !open.Showing() || got != "" {
			t.Errorf("the menu does not lead back to the list alone:\n%s", s.Text())
		}
		s.Hold("entry b", tea.MouseLeft, tea.ModAlt, 0)
		if err := open.Fill(nil, items(c.after...)); err != nil {
			t.Fatal(err)
		}
		s.Press("enter")
		if got != c.want || open.Showing() != (c.want == "") {
			t.Errorf("%s: the menu chose %q:\n%s", name, got, s.Text())
		}
		if c.want == "" {
			s.Has("has changed. Nothing was done.", "entry new")
		}
	}
}
