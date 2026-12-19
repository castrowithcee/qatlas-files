package git_test

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func TestPlaceOf(t *testing.T) {
	const want = "example.com/group/tool"
	for _, same := range []string{"git@example.com:group/tool.git", "ssh://git@example.com:2222/group/tool", "https://example.com/group/Tool.git/",
		"https://me:pw@" + "example.com:8443/group/tool"} {
		if got := git.PlaceOf(same); got != want {
			t.Errorf("%s is at %q", same, got)
		}
	}
	for _, none := range []string{"", "/srv/tool", "file:///srv/tool", "ext::sh"} {
		if got := git.PlaceOf(none); got != "" {
			t.Errorf("%q is at %q", none, got)
		}
	}
}

func TestOrigins(t *testing.T) {
	testwait.NotOnWindows(t, testwait.NoCommands)
	home := filepath.Dir(repo(t))
	for dir, url := range map[string]string{"all/one": "https://example.com/one", "all/group/two": "git@example.com:two.git", "else where": "ssh://git@example.com/three", "unasked": "https://example.com/four"} {
		dir = filepath.Join(home, dir)
		run(t, home, "init", "-q", dir)
		run(t, dir, "remote", "add", "origin", url)
	}
	run(t, home, "init", "-q", filepath.Join(home, "all", "none"))
	got, err := git.Origins(t.Context(), local.New(), filepath.Join(home, "all"), []string{filepath.Join(home, "else where"), filepath.Join(home, "gone")})
	if want := []string{"example.com/one", "example.com/three", "example.com/two"}; err != nil || !slices.Equal(slices.Sorted(maps.Keys(got)), want) {
		t.Errorf("got %v, %v", got, err)
	}
	if got, err := git.Origins(t.Context(), local.New(), filepath.Join(home, "gone"), nil); err != nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}
