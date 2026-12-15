// Package favorites keeps bookmarks of files and folders on any host.
package favorites

import (
	"path"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

// List is the file with the favorites.
type List struct {
	File *store.File[store.Favorites]
}

// At returns the favorite for p.
func (l List) At(p store.Place) (store.Favorite, bool) {
	all, _, _ := l.File.Load()
	if i := slices.IndexFunc(all.Favorites, func(f store.Favorite) bool { return p.Is(f.Location) }); i >= 0 {
		return all.Favorites[i], true
	}
	return store.Favorite{}, false
}

// Set adds p, or changes the favorite for it.
func (l List) Set(p store.Place, kind store.Kind, name string, tags []string) error {
	if old, ok := l.At(p); ok {
		return l.Change(old.Location, name, tags)
	}
	return l.File.Update(func(all *store.Favorites) error {
		all.Favorites = append(all.Favorites, named(store.Favorite{Location: p.Kept(), Kind: kind}, name, tags))
		return nil
	})
}

// Change gives the favorite written as loc another name and other tags.
func (l List) Change(loc store.Location, name string, tags []string) error {
	return l.File.Update(func(all *store.Favorites) error {
		for i, f := range all.Favorites {
			if f.Location == loc {
				all.Favorites[i] = named(f, name, tags)
			}
		}
		return nil
	})
}

// Remove drops the favorite written as loc.
func (l List) Remove(loc store.Location) error {
	return l.File.Update(func(all *store.Favorites) error {
		all.Favorites = slices.DeleteFunc(all.Favorites, func(f store.Favorite) bool { return f.Location == loc })
		return nil
	})
}

func named(f store.Favorite, name string, tags []string) store.Favorite {
	f.Name, f.Tags = strings.TrimSpace(name), tags
	if f.Name == path.Base(f.Path) {
		f.Name = ""
	}
	return f
}

// Name is the name of f to show.
func Name(f store.Favorite) string {
	if f.Name != "" {
		return f.Name
	}
	return path.Base(f.Path)
}

// Tags reads tags parted by commas or spaces, each once.
func Tags(text string) []string {
	var out []string
	for _, tag := range strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	return out
}
