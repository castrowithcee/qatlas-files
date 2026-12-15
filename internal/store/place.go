package store

import (
	"path"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Place is an absolute path on a host, with the home directory there.
type Place struct {
	Host, Home, Path string
}

// Is reports whether loc names p. A "~" in it means the home on the host of p.
func (p Place) Is(loc Location) bool {
	return loc.Host == p.Host && path.Clean(fsys.ExpandHome(p.Home, loc.Path)) == path.Clean(p.Path)
}

// Kept is p as the files write it, so that a file shared between devices fits every home.
func (p Place) Kept() Location {
	return Location{Host: p.Host, Path: fsys.ShortenHome(p.Home, p.Path)}
}
