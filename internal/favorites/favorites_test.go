package favorites_test

import (
	"reflect"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/favorites"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestHomesOfTwoHosts proves that "~" means the home of the host of the entry.
func TestHomesOfTwoHosts(t *testing.T) {
	files, err := store.Open(t.TempDir())
	must(t, err)
	l := favorites.List{File: files.Favorites}
	a, b := store.Place{Host: "a", Home: "/home/me", Path: "/home/me/www"}, store.Place{Host: "b", Home: "/root", Path: "/root/www"}
	must(t, l.Set(a, store.Folder, "www", []string{"web"}))
	must(t, l.Set(b, store.Folder, "Root web", nil))
	must(t, l.Set(b, store.Folder, "Web", nil))
	all, _, err := files.Favorites.Load()
	must(t, err)
	want := []store.Favorite{{Location: store.Location{Host: "a", Path: "~/www"}, Kind: store.Folder, Tags: []string{"web"}},
		{Location: store.Location{Host: "b", Path: "~/www"}, Kind: store.Folder, Name: "Web"}}
	if !reflect.DeepEqual(all.Favorites, want) {
		t.Fatalf("got %+v", all.Favorites)
	}
	if f, ok := l.At(a); !ok || favorites.Name(f) != "www" {
		t.Errorf("got %+v, %v", f, ok)
	}
	if _, ok := l.At(store.Place{Host: "b", Home: "/root", Path: "/home/me/www"}); ok {
		t.Error("the home of another host counts")
	}
	must(t, l.Change(want[0].Location, "Site", []string{"x"}))
	must(t, l.Remove(want[1].Location))
	if all, _, _ = files.Favorites.Load(); len(all.Favorites) != 1 || all.Favorites[0].Name != "Site" || all.Favorites[0].Host != "a" {
		t.Errorf("got %+v", all.Favorites)
	}
}

func TestTags(t *testing.T) {
	if got := favorites.Tags(" web, db  web,,x "); !reflect.DeepEqual(got, []string{"web", "db", "x"}) {
		t.Errorf("got %q", got)
	}
}
