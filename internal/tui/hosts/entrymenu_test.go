package hosts_test

import (
	"slices"
	"testing"
)

func TestContextMenu(t *testing.T) {
	f := &fake{names: []string{"web1", "db1"}}
	s := start(t, f, list, 110, 30)
	s.WaitFor("deploy@web1-internal")
	s.RightClick("db1")
	if got := s.MenuNames(); !slices.Equal(got, []string{"open", "install", "start"}) {
		t.Errorf("the menu holds %q", got)
	}
	s.Press("s")
	s.WaitFor("qfiles is not installed on db1. I installs it.")
	s.RightClick("web1")
	s.Press("enter")
	s.WaitFor("web1 /")
	if !slices.Contains(f.connects, "web1") {
		t.Errorf("connected to %q", f.connects)
	}
}
