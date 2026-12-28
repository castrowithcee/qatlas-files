package compare_test

import (
	"slices"
	"testing"
)

func TestContextMenuInTheFolders(t *testing.T) {
	s := startFolders(t, sites(t), 120)
	s.Press("space")
	s.RightClick("drafts/")
	s.Lacks("[x]")
	if got := s.MenuNames(); !slices.Equal(got, []string{"open", "copy"}) {
		t.Errorf("the menu holds %q", got)
	}
	s.Press("c")
	s.Has("drafts: v copies")
	s.Press("space", "home", "space")
	s.RightClick("drafts/")
	if got := s.MenuNames(); !slices.Equal(got, []string{"copy"}) {
		t.Errorf("the menu of two entries holds %q", got)
	}
	s.Press("esc")
	s.RightClick("size     different")
	s.Press("enter")
	s.Has("- this device: /etc/site/css/size", "+ web1: /etc/site/css/size")
}
