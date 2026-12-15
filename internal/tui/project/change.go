package project

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/git"
)

// idle says why git cannot change anything now.
func (t *Tab) idle() kit.TextID {
	switch {
	case t.form != nil:
		return textInCommit
	case t.busy:
		return textBusy
	}
	return ""
}

// needs says why no chosen entry fits.
func (t *Tab) needs(fits func(entry) bool, otherwise kit.TextID) kit.TextID {
	if why := t.idle(); why != "" {
		return why
	}
	for _, e := range t.chosen() {
		if fits(e) {
			return ""
		}
	}
	return otherwise
}

func (e entry) toStage() bool { return e.side != staged }

func canStage(t *Tab) kit.TextID { return t.needs(entry.toStage, textNothingToStage) }

func canUnstage(t *Tab) kit.TextID {
	return t.needs(func(e entry) bool { return e.side == staged }, textNothingStaged)
}

func (t *Tab) stage() tea.Cmd {
	return t.each(entry.toStage, func(ctx context.Context, root string, changes []git.Change) error {
		return git.Stage(ctx, t.files, root, changes)
	})
}

func (t *Tab) unstage() tea.Cmd {
	return t.each(func(e entry) bool { return e.side == staged }, func(ctx context.Context, root string, changes []git.Change) error {
		return git.Unstage(ctx, t.files, root, changes)
	})
}

// each runs do for every repository with its chosen changes that fit.
func (t *Tab) each(fits func(entry) bool, do func(ctx context.Context, root string, changes []git.Change) error) tea.Cmd {
	changes := make([][]git.Change, len(t.repos))
	for _, e := range t.chosen() {
		if fits(e) {
			changes[e.repo] = append(changes[e.repo], e.change)
		}
	}
	repos := t.repos
	return t.change(func(ctx context.Context) error {
		var errs []error
		for i, some := range changes {
			if len(some) > 0 {
				errs = append(errs, do(ctx, repos[i].root, some))
			}
		}
		return errors.Join(errs...)
	})
}

// change runs do beside the event loop and then reads everything again. It goes on when the tab closes.
func (t *Tab) change(do func(context.Context) error) tea.Cmd {
	t.busy = true
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		return changedMsg{err: do(ctx), clear: true}
	})
}
