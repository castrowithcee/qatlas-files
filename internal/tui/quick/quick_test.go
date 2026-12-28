package quick_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/quick"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type setup struct {
	*tuitest.Screen
	files   *store.Store
	history *history.History
	// connected are the hosts qfiles asked for, in order.
	connected *[]string
}

func host(t *testing.T) *memfs.FS {
	t.Helper()
	f := memfs.New()
	for _, dir := range []string{"/srv", "/srv/www", "/etc", "/etc/nginx", memfs.HomeDir + "/notes"} {
		must(t, f.Mkdir(t.Context(), dir, 0o755))
	}
	must(t, f.Create(t.Context(), "/etc/nginx/nginx.conf", 0o644, strings.NewReader("x")))
	must(t, f.SetModTime(t.Context(), "/srv/www", time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)))
	return f
}

func start(t *testing.T, width int, prepare func(*store.Store, *history.History)) setup {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	h, err := history.Open(files.Local())
	must(t, err)
	t.Cleanup(func() { _ = h.Close() })
	if prepare != nil {
		prepare(files, h)
	}
	known := map[string]*memfs.FS{"": host(t), "web1": host(t)}
	s := setup{files: files, history: h, connected: &[]string{}}
	connect := func(_ context.Context, name string) (fsys.FS, error) {
		*s.connected = append(*s.connected, name)
		if f := known[name]; f != nil {
			return f, nil
		}
		return nil, &fsys.Error{Op: fsys.OpHome, Path: name, Kind: fsys.ErrDisconnected}
	}
	q := quick.New(quick.Options{Files: files, History: h, Hosts: func() ([]string, error) { return []string{"web1", "db.example"}, nil }})
	s.Screen = tuitest.New(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Path: "/srv"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: files.FolderView,
			Projects: projects.Pins{Files: files}, Visit: q.Visits(history.Folder, ""), Missing: q.Missing}), q.Area}})
	return s
}

func fill(t *testing.T) func(*store.Store, *history.History) {
	return func(files *store.Store, h *history.History) {
		must(t, files.Favorites.Update(func(f *store.Favorites) error {
			f.Favorites = []store.Favorite{
				{Location: store.Location{Host: "web1", Path: "/etc/nginx/nginx.conf"}, Kind: store.SingleFile, Tags: []string{"proxy"}},
				{Location: store.Location{Path: "~/notes"}, Kind: store.Folder, Name: "My notes"},
				{Location: store.Location{Host: "web1", Path: "~/gone"}, Kind: store.Folder},
			}
			return nil
		}))
		must(t, files.Projects.Update(func(p *store.Projects) error {
			p.Projects = []store.Project{{Location: store.Location{Host: "web1", Path: "/srv/www"}, Name: "Shop"}}
			return nil
		}))
		for range 3 {
			must(t, h.Visit(t.Context(), history.Place{Location: fsys.Location{Host: "web1", Path: "/etc"}, Kind: history.Folder}, time.Now()))
		}
	}
}

func TestGoldenQuickAccess(t *testing.T) {
	testwait.NotOnWindows(t, "a path below the home shows with a backslash there")
	for _, width := range []int{60, 80, 160} {
		s := start(t, width, fill(t))
		s.Press("o")
		s.Golden(fmt.Sprintf("list-%d-en", width))
		s.Type("w")
		s.Golden(fmt.Sprintf("filter-%d-en", width))
		s.Press("esc", "esc")
		s.Command("language")
		s.Press("o")
		s.Golden(fmt.Sprintf("list-%d-de", width))
	}
	s := start(t, 80, fill(t))
	s.Press("*")
	s.Golden("favorite-80-en")
}

func TestOpeningTheListConnectsToNoHost(t *testing.T) {
	s := start(t, 100, fill(t))
	*s.connected = nil
	s.Press("o")
	s.Has("nginx.conf", "Shop", "db.example")
	s.Type("shop")
	if len(*s.connected) > 0 {
		t.Errorf("the list connects to %q", *s.connected)
	}
}

func TestEveryFavoriteIsTypedAndEntered(t *testing.T) {
	for typed, want := range map[string]string{"nginx.c": "nginx.conf", "proxy": "etc / nginx", "my no": "user / notes", "shop": "srv / www", "db.ex": "The connection to the host is lost."} {
		s := start(t, 100, fill(t))
		s.Press("o")
		s.Type(typed)
		s.Press("enter")
		s.Has(want)
		s.Lacks("Favorites")
	}
}

func TestHostOpensItsHome(t *testing.T) {
	s := start(t, 100, nil)
	s.Press("o")
	s.Type("web1")
	s.Press("enter")
	s.Has("web1 / home / user", "notes")
	// The tab went there itself, so the way back stays.
	s.Press("b")
	s.Has("this device / srv")
}

func TestMouse(t *testing.T) {
	s := start(t, 100, fill(t))
	s.Click("actions")
	s.Press("/")
	s.Type("favorite, project")
	s.Click("quick access")
	s.Has("Favorites")
	s.Click("My notes")
	s.Has("Favorites")
	s.DoubleClick("My notes")
	s.Has("user / notes")
	s.Press("o")
	s.DoubleClick("Shop")
	s.Has("web1 / srv / www")
	s.Press("o")
	s.Type("shop")
	s.Click("new tab ]")
	if n := strings.Count(s.Text(), "▱ www"); n != 2 {
		t.Errorf("%d tabs show the project:\n%s", n, s.Text())
	}
	s.Press("o")
	s.ClickAt(1, 22)
	s.Lacks("Favorites")
}

// TestFilterCuts cuts the filter with the key that else takes a place off the list.
func TestFilterCuts(t *testing.T) {
	s := start(t, 100, fill(t))
	s.Press("o")
	s.Type("shop")
	s.Lacks("My notes")
	s.Press("ctrl+a", "ctrl+x")
	s.Has("My notes")
	s.Lacks("Remove")
	s.Press("ctrl+v")
	s.Lacks("My notes")
}

func TestVisitedFoldersAreForgotten(t *testing.T) {
	s := start(t, 100, nil)
	s.Press("enter", "R", "R", "o")
	s.Has("Visited", "/srv/www")
	seen, err := s.history.Recent(t.Context(), history.Folder, 9)
	must(t, err)
	if len(seen) != 2 || seen[0].Count != 1 {
		t.Errorf("reading a folder again counts: %+v", seen)
	}
	s.Type("www")
	s.Press("ctrl+x")
	s.Has("Remove www from this list?")
	s.Press("y")
	s.Lacks("/srv/www")
	if seen, _ = s.history.Recent(t.Context(), history.Folder, 9); len(seen) != 1 || seen[0].Path != "/srv" {
		t.Errorf("got %+v", seen)
	}
}

func favorites(t *testing.T, s setup) []store.Favorite {
	t.Helper()
	all, _, err := s.files.Favorites.Load()
	must(t, err)
	return all.Favorites
}

func TestKeepingFavorites(t *testing.T) {
	s := start(t, 100, nil)
	s.Press("*")
	s.Has("/srv/www", "Favorite")
	s.Press("down")
	s.Type("Web root")
	s.Press("down")
	s.Type("www, site")
	s.Press("ctrl+s")
	s.Has("Favorite saved: www")
	if got := favorites(t, s); len(got) != 1 || got[0].Path != "/srv/www" || got[0].Kind != store.Folder || got[0].Name != "Web root" || len(got[0].Tags) != 2 {
		t.Fatalf("got %+v", got)
	}
	s.Press("o")
	s.Type("site")
	s.Press("f7")
	s.Has("Change favorite", "Web root")
	s.Type("s")
	s.Press("ctrl+s")
	s.Has("Web roots", "Favorites")
	s.Type("roots")
	s.Press("ctrl+x", "y")
	if got := favorites(t, s); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
	s.Press("esc", "esc", "o")
	s.Type("db.ex")
	s.Press("ctrl+x")
	s.Has("Hosts come from your SSH configuration.")
}

func TestPlaceThatIsGone(t *testing.T) {
	for _, keep := range []bool{true, false} {
		s := start(t, 100, fill(t))
		s.Press("o")
		s.Type("gone")
		s.Press("enter")
		s.Has("web1:~/gone does not exist any more.", "keep")
		// The folder from before is still there.
		want := 2
		if keep {
			s.Press("esc")
			want = 3
		} else {
			s.Press("y")
		}
		s.Has("this device / srv")
		if got := favorites(t, s); len(got) != want {
			t.Errorf("keep %v leaves %+v", keep, got)
		}
	}
}
