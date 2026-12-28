package project

import (
	"fmt"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// PointAt implements tui.EntryPointer. The side is part of what an entry is, since staging one that is staged takes it
// back.
func (t *Tab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	if t.form != nil {
		return tui.Pointed{}, false
	}
	at, ok := tui.PointInList(t.list, r, func(id kit.ItemID) string {
		e, known := t.entries[id]
		if !known {
			return ""
		}
		return fmt.Sprintf("%q %d %q %q", t.place(t.repos[e.repo].root), e.side, e.change.Path, e.change.From)
	})
	if ok {
		e, _ := t.marked()
		at.NoEnter, at.Enter = !t.subject(e).compares(), textCompare
	}
	return at, ok
}

// PointAt implements tui.EntryPointer, for the commits and for the files of the open one.
func (t *historyTab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	if t.open != nil {
		return t.open.pointAt(r)
	}
	return tui.PointInList(t.list, r, func(id kit.ItemID) string { return fmt.Sprintf("%q %s", t.place(), id) })
}

func (v *commitView) pointAt(r kit.MouseResult) (tui.Pointed, bool) {
	at, ok := tui.PointInList(v.list, r, func(id kit.ItemID) string {
		// The ID in the list is its place there.
		return fmt.Sprintf("%q %s %q", v.tab.place(), v.entry.ID, v.entries[id].change.Path)
	})
	if ok {
		s, _ := v.marked()
		at.NoEnter, at.Enter = !s.compares(), textCompare
	}
	return at, ok
}

// PointAt implements tui.EntryPointer. Both commits are part of what an entry is, since a branch may move.
func (t *rangeTab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	at, ok := tui.PointInList(t.list, r, func(id kit.ItemID) string {
		return fmt.Sprintf("%q %s %s %q", fsys.Location{Host: t.at.Host, Path: t.at.Path}, t.got.parent, t.got.now, t.entries[id].change.Path)
	})
	if ok {
		s, _ := t.marked()
		at.NoEnter, at.Enter = !s.compares(), textCompare
	}
	return at, ok
}

func (t *historyTab) place() fsys.Location { return fsys.Location{Host: t.at.Host, Path: t.at.Path} }
