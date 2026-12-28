package tui

import (
	"embed"
	"errors"
	"io/fs"
	"slices"
	"strings"
)

//go:embed help
var helpFiles embed.FS

// HelpPages returns the folder help of files, with one folder of Markdown pages per topic. A page names the kinds
// of tab it belongs to under screens.
func HelpPages(files embed.FS) fs.FS {
	pages, err := fs.Sub(files, "help")
	if err != nil {
		panic(err) // the name is fixed and valid
	}
	return pages
}

// Pages shows the help folders of several sources, such as a part of the kit with pages of its own, as one.
func Pages(sets ...fs.FS) fs.FS { return helpSet(sets) }

// helpSet shows the topics of the frame and of every area as one folder.
type helpSet []fs.FS

func (h helpSet) Open(name string) (fs.File, error) {
	for _, pages := range h {
		if f, err := pages.Open(name); !errors.Is(err, fs.ErrNotExist) {
			return f, err
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// ReadDir implements fs.ReadDirFS.
func (h helpSet) ReadDir(name string) ([]fs.DirEntry, error) {
	var out []fs.DirEntry
	found := false
	for _, pages := range h {
		entries, err := fs.ReadDir(pages, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		found = true
		out = append(out, entries...)
	}
	if !found {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}
	slices.SortFunc(out, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return out, nil
}
