package usage_test

import (
	"slices"
	"testing"
)

func TestContextMenu(t *testing.T) {
	f := host(t)
	gone := func(name string) bool { _, err := f.Lstat(t.Context(), name); return err != nil }
	s := count(t, f, 120)
	s.RightClick("app.conf")
	if got := s.MenuNames(); !slices.Equal(got, []string{"open", "delete"}) {
		t.Errorf("the menu holds %q", got)
	}
	s.Press("d")
	s.WaitFor("What you deleted is in the trash.")
	if !gone("/srv/app.conf") || gone("/srv/logs") {
		t.Error("the menu deleted something else")
	}
	s.RightClick("logs/")
	s.Press("enter")
	s.Has("this device /srv/logs", "today")
	s.Press("space", "down", "space")
	s.RightClick("old/")
	if got := s.MenuNames(); !slices.Equal(got, []string{"delete"}) {
		t.Errorf("the menu of two entries holds %q", got)
	}
	s.Press("d")
	s.WaitFor("Nothing takes room here.")
	if !gone("/srv/logs/old") || !gone("/srv/logs/today") {
		t.Error("the menu does not delete the selection")
	}
}
