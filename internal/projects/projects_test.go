package projects_test

import (
	"errors"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// host makes every path, a folder where it ends with a slash.
func host(t *testing.T, paths ...string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	for _, p := range paths {
		dir := strings.TrimSuffix(p, "/")
		if dir == p {
			dir = path.Dir(p)
		}
		made := ""
		for _, name := range strings.Split(strings.TrimPrefix(dir, "/"), "/") {
			made += "/" + name
			if _, err := f.Stat(t.Context(), made); err != nil {
				if err := f.Mkdir(t.Context(), made, 0o755); err != nil {
					t.Fatal(err)
				}
			}
		}
		if dir != strings.TrimSuffix(p, "/") {
			if err := f.Create(t.Context(), p, 0o644, strings.NewReader("")); err != nil {
				t.Fatal(err)
			}
		}
	}
	return f
}

func TestFind(t *testing.T) {
	f := host(t, "/srv/ops/.git/HEAD", "/srv/ops/docs/", "/srv/ops/code/.git/HEAD", "/srv/ops/code/cmd/go.mod", "/srv/tree/.git", "/srv/empty/.git/",
		"/srv/web/package.json", "/srv/web/src/app/", "/srv/web/lib/composer.json", "/package.json", memfs.HomeDir+"/go.mod", memfs.HomeDir+"/a/")
	for dir, want := range map[string]projects.Found{
		"/srv/ops":           {Root: "/srv/ops", Git: true},
		"/srv/ops/docs":      {Root: "/srv/ops", Git: true},
		"/srv/ops/code/cmd":  {Root: "/srv/ops/code", Git: true},
		"/srv/tree":          {Root: "/srv/tree", Git: true},
		"/srv/web/src/app":   {Root: "/srv/web"},
		"/srv/web/lib":       {Root: "/srv/web/lib"},
		"/srv/empty":         {},
		"/srv":               {},
		memfs.HomeDir + "/a": {},
	} {
		if got, ok := projects.Find(t.Context(), f, dir); got != want || ok != (want.Root != "") {
			t.Errorf("%s: got %+v, %v", dir, got, ok)
		}
	}
}

func TestRepos(t *testing.T) {
	f := host(t, "/ops/.git/HEAD", "/ops/code/.git/HEAD", "/ops/group/a/lib/.git", "/ops/group/a/lib/deep/.git", "/ops/.cache/x/.git/HEAD",
		"/ops/node_modules/x/.git/HEAD", "/ops/closed/.git/HEAD", "/other/.git/HEAD")
	if err := f.Symlink(t.Context(), "/other", "/ops/link"); err != nil {
		t.Fatal(err)
	}
	if err := f.Chmod(t.Context(), "/ops/closed", 0); err != nil {
		t.Fatal(err)
	}
	got, err := projects.Repos(t.Context(), f, "/ops")
	if want := []string{"/ops", "/ops/code", "/ops/group/a/lib"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v", got, err)
	}
}

func pins(t *testing.T) projects.Pins {
	t.Helper()
	files, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return projects.Pins{Files: files}
}

func TestPins(t *testing.T) {
	p := pins(t)
	here, web := projects.Place{Home: "/home/me", Path: "/home/me/ops"}, projects.Place{Host: "web1", Home: "/root", Path: "/srv/app"}
	if err := errors.Join(p.Pin(here, "ops"), p.Pin(web, "Shop")); err != nil {
		t.Fatal(err)
	}
	list, _, err := p.Files.Projects.Load()
	want := []store.Project{{Location: store.Location{Path: "~/ops"}}, {Location: store.Location{Host: "web1", Path: "/srv/app"}, Name: "Shop"}}
	if err != nil || !slices.Equal(list.Projects, want) {
		t.Fatalf("got %+v, %v", list, err)
	}
	if err := p.Pin(web, "Store"); err != nil {
		t.Fatal(err)
	}
	if one, ok := p.At(web); !ok || projects.Name(one) != "Store" {
		t.Errorf("got %+v, %v", one, ok)
	}
	inside := here
	inside.Path += "/code/cmd"
	if one, at, ok := p.Around(inside); !ok || projects.Name(one) != "ops" || at != here {
		t.Errorf("got %+v at %+v, %v", one, at, ok)
	}
	// The same path on another host or below another home is another project.
	for _, other := range []projects.Place{{Host: "web2", Home: "/root", Path: "/srv/app"}, {Home: "/home/you", Path: "/home/me/ops"}} {
		if _, ok := p.At(other); ok {
			t.Errorf("%+v is pinned", other)
		}
	}
	if err := p.Unpin(here); err != nil {
		t.Fatal(err)
	}
	if _, ok := p.At(here); ok {
		t.Error("the pin is still there")
	}
	if _, ok := p.At(web); !ok {
		t.Error("the other pin is gone")
	}
}

func TestSuggestOnce(t *testing.T) {
	p := pins(t)
	at := projects.Place{Home: "/home/me", Path: "/home/me/ops"}
	for i, want := range []bool{true, false} {
		if yes, err := p.Suggest(at); yes != want || err != nil {
			t.Errorf("time %d: got %v, %v", i, yes, err)
		}
	}
	if yes, _ := p.Suggest(projects.Place{Host: "web1", Home: "/home/me", Path: "/home/me/ops"}); !yes {
		t.Error("the same path on another host is not suggested")
	}
	pinned := projects.Place{Path: "/srv/a"}
	if err := p.Pin(pinned, ""); err != nil {
		t.Fatal(err)
	}
	if yes, _ := p.Suggest(projects.Place{Path: "/srv/a/inner"}); yes {
		t.Error("a project inside a pinned one is suggested")
	}
	if err := p.Files.Config.Update(func(c *store.Config) error { c.SuggestProjects = false; return nil }); err != nil {
		t.Fatal(err)
	}
	if yes, _ := p.Suggest(projects.Place{Path: "/srv/b"}); yes {
		t.Error("a project is suggested although that is off")
	}
}

func TestHomePaths(t *testing.T) {
	for _, c := range []struct{ home, name, full string }{
		{"/home/a", "~", "/home/a"}, {"/home/a", "~/x", "/home/a/x"}, {"/root", "~/x", "/root/x"}, {"/home/a", "/home/ab", "/home/ab"}, {"/", "/x", "/x"},
	} {
		if got := fsys.ExpandHome(c.home, c.name); got != c.full {
			t.Errorf("%+v: expands to %q", c, got)
		}
		if got := fsys.ShortenHome(c.home, c.full); got != c.name {
			t.Errorf("%+v: shortens to %q", c, got)
		}
	}
}
