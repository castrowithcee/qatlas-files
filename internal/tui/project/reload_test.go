package project_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// addRepo makes a repository below root whose same.txt holds its name.
func addRepo(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, name)
	run(t, root, "init", "-q", "-b", "main", dir)
	write(t, dir, map[string]string{"same.txt": name + "\n"})
}

// changeAbove opens a project whose repositories x-other and z-last, one after the other, hold a file of the same name, lets choose do its
// part, and then reads again after a-first above them has come or gone.
func changeAbove(t *testing.T, gone bool, choose func(*tuitest.Screen)) (*tuitest.Screen, string) {
	t.Helper()
	root := shop(t)
	addRepo(t, root, "x-other")
	addRepo(t, root, "z-last")
	if gone {
		addRepo(t, root, "a-first")
	}
	s := start(t, root, 120, 45, project.Kind)
	choose(s)
	if gone {
		if err := os.RemoveAll(filepath.Join(root, "a-first")); err != nil {
			t.Fatal(err)
		}
	} else {
		addRepo(t, root, "a-first")
	}
	s.Press("R")
	if shown := strings.Contains(s.Text(), "a-first  main"); shown == gone {
		t.Fatalf("a-first shows: %v\n%s", shown, s.Text())
	}
	return s, root
}

func TestReloadKeepsWhatIsChosen(t *testing.T) {
	for _, c := range []struct {
		name, chosen, other string
		gone                bool
	}{{"added", "z-last", "x-other", false}, {"gone", "x-other", "z-last", true}} {
		for _, how := range []string{"ticked", "marked"} {
			choose := func(s *tuitest.Screen) {
				mark(t, s, c.chosen+"  main")
				s.Press("down", "down")
				s.Has("+" + c.chosen)
				if how == "ticked" {
					s.Press("space", "home")
				}
			}
			t.Run(c.name+"/"+how+"/stage", func(t *testing.T) {
				s, root := changeAbove(t, c.gone, choose)
				s.Press("s")
				for name, want := range map[string]string{c.chosen: "same.txt\n", c.other: ""} {
					if got := run(t, filepath.Join(root, name), "ls-files"); got != want {
						t.Errorf("%s: staged is %q", name, got)
					}
				}
			})
			t.Run(c.name+"/"+how+"/discard", func(t *testing.T) {
				s, root := changeAbove(t, c.gone, choose)
				s.Press("d", "y")
				if got := trashed(t, "same.txt"); got != c.chosen+"\n" {
					t.Errorf("the trash holds %q", got)
				}
				if _, err := os.Stat(filepath.Join(root, c.other, "same.txt")); err != nil {
					t.Error(err)
				}
			})
		}
	}
}

func TestReloadKeepsWhatIsFolded(t *testing.T) {
	s, _ := changeAbove(t, false, func(s *tuitest.Screen) {
		mark(t, s, "z-last  main")
		s.Press("down", "left")
	})
	for name, want := range map[string]bool{"x-other": true, "z-last": false} {
		_, below, _ := strings.Cut(s.Text(), name+"  main")
		if name == "x-other" {
			below, _, _ = strings.Cut(below, "z-last  main")
		}
		if got := strings.Contains(below, "same.txt"); got != want {
			t.Errorf("%s shows its file: %v\n%s", name, got, s.Text())
		}
	}
}
