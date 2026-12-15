package projects

import (
	"path"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Pins are the pinned projects and what qfiles remembers about the others.
type Pins struct {
	Files *store.Store
}

// Around returns the innermost pinned project p lies in or is.
func (s Pins) Around(p store.Place) (store.Project, store.Place, bool) {
	list, _, _ := s.Files.Projects.Load()
	for at := path.Clean(p.Path); ; at = path.Dir(at) {
		here := store.Place{Host: p.Host, Home: p.Home, Path: at}
		if i := find(list, here); i >= 0 {
			return list.Projects[i], here, true
		}
		if at == "/" || at == "." {
			return store.Project{}, store.Place{}, false
		}
	}
}

// At returns the pinned project at p.
func (s Pins) At(p store.Place) (store.Project, bool) {
	list, _, _ := s.Files.Projects.Load()
	if i := find(list, p); i >= 0 {
		return list.Projects[i], true
	}
	return store.Project{}, false
}

func find(list store.Projects, p store.Place) int {
	return slices.IndexFunc(list.Projects, func(one store.Project) bool { return p.Is(one.Location) })
}

// Pin pins p under name, or renames it where it is pinned. The name of the folder is kept as no name.
func (s Pins) Pin(p store.Place, name string) error {
	name = strings.TrimSpace(name)
	if name == path.Base(p.Path) {
		name = ""
	}
	return s.Files.Projects.Update(func(list *store.Projects) error {
		if i := find(*list, p); i >= 0 {
			list.Projects[i].Name = name
			return nil
		}
		list.Projects = append(list.Projects, store.Project{Location: p.Kept(), Name: name})
		return nil
	})
}

// Unpin removes every entry for p.
func (s Pins) Unpin(p store.Place) error {
	return s.Files.Projects.Update(func(list *store.Projects) error {
		list.Projects = slices.DeleteFunc(list.Projects, func(one store.Project) bool { return p.Is(one.Location) })
		return nil
	})
}

// Drop removes the entries written as loc, also while nobody knows the home directory of the host.
func (s Pins) Drop(loc store.Location) error {
	return s.Files.Projects.Update(func(list *store.Projects) error {
		list.Projects = slices.DeleteFunc(list.Projects, func(one store.Project) bool { return one.Location == loc })
		return nil
	})
}

// Suggest reports whether someone should hear that p can be pinned, and remembers that it was said.
func (s Pins) Suggest(p store.Place) (bool, error) {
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
		list.Projects = append(list.Projects, store.Project{Location: p.Kept()})
		return nil
	})
}

// Name is the name of p to show.
func Name(p store.Project) string {
	if p.Name != "" {
		return p.Name
	}
	return path.Base(p.Path)
}
