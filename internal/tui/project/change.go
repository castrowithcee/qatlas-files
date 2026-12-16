package project

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"path"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// idle says why git cannot change anything now.
func (t *Tab) idle() kit.TextID {
	switch {
	case t.form != nil:
		return textInCommit
	case t.busy || t.stale || t.pulls():
		return textBusy
	}
	return ""
}

// needs says why no chosen entry fits.
func (t *Tab) needs(fits func(entry) bool, otherwise kit.TextID) kit.TextID {
	if why := t.idle(); why != "" {
		return why
	}
	if len(t.picked(fits)) == 0 {
		return otherwise
	}
	return ""
}

// picked are the chosen entries that fit.
func (t *Tab) picked(fits func(entry) bool) []entry {
	return slices.DeleteFunc(t.chosen(), func(e entry) bool { return !fits(e) })
}

func (e entry) toStage() bool   { return e.side != staged }
func (e entry) toUnstage() bool { return e.side == staged }

func canStage(t *Tab) kit.TextID {
	if t.inSide {
		return cmp.Or(t.idle(), t.side.canMove())
	}
	return t.needs(func(entry) bool { return true }, textNothingToStage)
}

// takesBack reports whether stage takes back, since everything chosen is staged already.
func (t *Tab) takesBack() bool {
	if t.inSide {
		return t.side.shown.staged
	}
	return len(t.picked(entry.toUnstage)) > 0 && len(t.picked(entry.toStage)) == 0
}

func stageLabel(back bool) kit.TextID {
	if back {
		return textUnstage
	}
	return textStage
}

// stage stages what is chosen, or takes it back where all of it is staged.
func (t *Tab) stage() tea.Cmd {
	switch {
	case t.inSide:
		return t.area.shell.For(t, t.side.moveLines(t.files))
	case t.takesBack():
		return t.change(t.batch(entry.toUnstage), git.Unstage)
	}
	return t.change(t.batch(entry.toStage), git.Stage)
}

// batch is the chosen part of the changes by repository. It keeps what a change needs, since the tab may read everything
// again before the change runs.
type batch struct {
	files   fsys.FS
	changes map[string][]git.Change
}

func (t *Tab) batch(fits func(entry) bool) batch {
	b := batch{files: t.files, changes: map[string][]git.Change{}}
	for _, e := range t.picked(fits) {
		root := t.repos[e.repo].root
		b.changes[root] = append(b.changes[root], e.change)
	}
	return b
}

// maxNamed is how many files a question lists.
const maxNamed = 8

func (e entry) toDiscard() bool {
	return (e.side == changed || e.side == untracked) && e.change.CanDiscard()
}

func canDiscard(t *Tab) kit.TextID { return t.needs(entry.toDiscard, textNothingToDiscard) }

// discard asks first. What a file holds goes to the trash, so it can come back.
func (t *Tab) discard() tea.Cmd {
	var names []string
	chosen, places := t.batch(entry.toDiscard), map[fsys.Location]bool{}
	for _, e := range t.picked(entry.toDiscard) {
		names = append(names, e.change.Path)
		places[fsys.Location{Host: t.at.Host, Path: path.Dir(t.subject(e).path())}] = true
	}
	p := tui.Prompt{Screen: "project/discard", Title: textDiscardTitle, Question: t.text(textDiscardAsk, len(names)), Consequence: t.text(textDiscardThen),
		Details: names[:min(len(names), maxNamed)], Yes: textDiscard, Danger: true}
	if more := len(names) - maxNamed; more > 0 {
		p.Details = append(p.Details, t.text(textAndMore, more))
	}
	local := t.at.Host == ""
	one := func(ctx context.Context, files fsys.FS, root string, changes []git.Change) error {
		bin, err := trash.Open(ctx, files, local)
		if err != nil {
			return err
		}
		var errs []error
		put := func(ctx context.Context, name string) error { _, err := bin.Put(ctx, name); return err }
		for _, c := range changes {
			if err := git.Discard(ctx, files, root, c, put); err != nil {
				errs = append(errs, &fileError{c.Path, err})
			}
		}
		return errors.Join(errs...)
	}
	return t.area.shell.Confirm(p, func() tea.Cmd {
		t.places = places
		return t.change(chosen, one)
	})
}

// fileError says which file err is about.
type fileError struct {
	name string
	err  error
}

func (e *fileError) Error() string { return e.name + ": " + e.err.Error() }
func (e *fileError) Unwrap() error { return e.err }

// change runs do for every repository of b beside the event loop and then reads everything again. It goes on when the
// tab closes.
func (t *Tab) change(b batch, do func(ctx context.Context, files fsys.FS, root string, changes []git.Change) error) tea.Cmd {
	t.busy = true
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		var errs []error
		for _, root := range slices.Sorted(maps.Keys(b.changes)) {
			errs = append(errs, do(ctx, b.files, root, b.changes[root]))
		}
		return changedMsg{err: errors.Join(errs...), clear: true}
	})
}
