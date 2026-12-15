package projects

import (
	"path"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Pins are the pinned projects and what qfiles remembers about the others.
type Pins struct {
	Files *store.Store
}

// Place is a folder on a host, with the home directory there.
type Place struct {
	Host, Home, Path string
}

func (p Place) is(loc store.Location) bool {
	return loc.Host == p.Host && path.Clean(fsys.ExpandHome(p.Home, loc.Path)) == path.Clean(p.Path)
}

// Around returns the innermost pinned project p lies in or is.
func (s Pins) Around(p Place) (store.Project, Place, bool) {
	list, _, _ := s.Files.Projects.Load()
	for at := path.Clean(p.Path); ; at = path.Dir(at) {
		here := Place{p.Host, p.Home, at}
		if i := find(list, here); i >= 0 {
			return list.Projects[i], here, true
		}
		if at == "/" || at == "." {
			return store.Project{}, Place{}, false
		}
	}
}

// At returns the pinned project at p.
func (s Pins) At(p Place) (store.Project, bool) {
	list, _, _ := s.Files.Projects.Load()
	if i := find(list, p); i >= 0 {
		return list.Projects[i], true
	}
	return store.Project{}, false
}

func find(list store.Projects, p Place) int {
	return slices.IndexFunc(list.Projects, func(one store.Project) bool { return p.is(one.Location) })
}

// Pin pins p under name, or renames it where it is pinned. The name of the folder is kept as no name.
func (s Pins) Pin(p Place, name string) error {
	name = strings.TrimSpace(name)
	if name == path.Base(p.Path) {
		name = ""
	}
	return s.Files.Projects.Update(func(list *store.Projects) error {
		if i := find(*list, p); i >= 0 {
			list.Projects[i].Name = name
			return nil
		}
		list.Projects = append(list.Projects, store.Project{Location: p.kept(), Name: name})
		return nil
	})
}

// Unpin removes every entry for p.
func (s Pins) Unpin(p Place) error {
	return s.Files.Projects.Update(func(list *store.Projects) error {
		list.Projects = slices.DeleteFunc(list.Projects, func(one store.Project) bool { return p.is(one.Location) })
		return nil
	})
}

// Suggest reports whether someone should hear that p can be pinned, and remembers that it was said.
func (s Pins) Suggest(p Place) (bool, error) {
	if config, _, err := s.Files.Config.Load(); err != nil || !config.SuggestProjects {
		return false, err
	}
	if _, _, pinned := s.Around(p); pinned {
		return false, nil
	}
	if said, _, err := s.Files.Suggested.Load(); err != nil || find(said, p) >= 0 {
		return false, err
	}
	return true, s.Files.Suggested.Update(func(list *store.Projects) error {
		list.Projects = append(list.Projects, store.Project{Location: p.kept()})
		return nil
	})
}

// kept is p as the files write it, so that a file shared between devices fits every home.
func (p Place) kept() store.Location {
	return store.Location{Host: p.Host, Path: fsys.ShortenHome(p.Home, p.Path)}
}

// Name is the name of p to show.
func Name(p store.Project) string {
	if p.Name != "" {
		return p.Name
	}
	return path.Base(p.Path)
}
