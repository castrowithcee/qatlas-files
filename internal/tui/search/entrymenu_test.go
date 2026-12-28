package search_test

import (
	"context"
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui/search"
)

// TestContextMenuWhileResultsCome opens the menu of a result that then moves down.
func TestContextMenuWhileResultsCome(t *testing.T) {
	f, seen := host(t), make(chan struct{})
	f.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/srv/app/src" {
			select {
			case <-seen:
			case <-ctx.Done():
			}
		}
		return nil
	}
	s := start(t, f, 80, search.Kind, true)
	s.Type("config")
	s.WaitFor("config/main.yaml")
	s.Has("> config/")
	s.RightClick("config/main.yaml")
	s.Has("> config/main.yaml")
	if got := s.MenuNames(); !slices.Equal(got, []string{"open", "open in folder"}) {
		t.Errorf("the menu holds %q", got)
	}
	close(seen)
	s.WaitFor("src/config.go")
	s.Press("O")
	s.WaitFor("> [ ]   main.yaml")
	s.Has("web1 / srv / app / config")
}

func TestContextMenuOfAMatch(t *testing.T) {
	s := startContent(t, onDevice(t), 80, search.ContentKind, false)
	s.Type("port")
	s.Press("tab")
	s.Type("notes*")
	s.Press("enter")
	s.RightClick("port port")
	if got := s.MenuNames(); !slices.Equal(got, []string{"open", "open in folder"}) {
		t.Errorf("the menu holds %q", got)
	}
	s.Press("enter")
	s.Has("notes.txt", "3  port port")
}
