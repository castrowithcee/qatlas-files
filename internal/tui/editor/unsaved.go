package editor

import (
	"context"
	"crypto/rand"
	"errors"
	"path"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// keepEvery is how long a change waits at most before it is kept. Writing it takes a moment more.
const keepEvery = 700 * time.Millisecond

// unsaved is the part of a Tab that keeps its unsaved changes for the next start.
type unsaved struct {
	// slot is nil where nothing is kept.
	slot *recovery.Slot
	// protected says that only root can read the file, or that nobody knows.
	protected bool
	// dirty says that the text has changed since it was kept, and keeping that the next time is under way.
	dirty, keeping bool
	// failed says why the last time did not work.
	failed error
	// waiting is what to put in place of the text once the file is open.
	waiting *left
	// adopted is the change of an earlier start that the text goes on with, until this tab has kept it itself.
	adopted *recovery.Change
}

// left is a change of an earlier start with its text.
type left struct {
	recovery.Change
	origin document.Origin
	text   string
	// unsaved is why a text of this start comes here. Nothing has kept it yet.
	unsaved error
}

type (
	keepNow struct{}
	// kept is the answer to keep. adopted says that the change of an earlier start is gone.
	kept struct {
		err     error
		adopted bool
	}
)

func (u *unsaved) begin(s *recovery.Store) {
	if s != nil {
		u.slot = s.Slot(rand.Text())
	}
}

// protected reports whether the user cannot read the file without more rights. Where that is unclear, it is so.
func protected(ctx context.Context, files fsys.FS, name string) bool {
	ctx = fsys.Quiet(fsys.OwnRights(ctx))
	f, err := files.Open(ctx, name)
	if err == nil {
		_ = f.Close()
		return false
	}
	return !errors.Is(err, fsys.ErrNotExist)
}

// keepSoon makes sure that a change is kept after a while.
func (t *Tab) keepSoon() tea.Cmd {
	if t.slot == nil || !t.dirty || t.keeping {
		return nil
	}
	t.keeping = true
	return t.shell.For(t, tea.Tick(t.opts.Every, func(time.Time) tea.Msg { return keepNow{} }))
}

// keep writes the text as it is now, or gives up what was kept where everything is saved.
func (t *Tab) keep() tea.Cmd {
	t.dirty = false
	if !t.text.Modified() {
		t.keeping, t.failed = false, nil
		adopted := t.adopted
		t.adopted = nil
		t.giveUp()
		if adopted == nil {
			return nil
		}
		return t.shell.Background(func() { _ = t.opts.Unsaved.Drop(*adopted) }, t.relist)
	}
	if t.homeless() {
		t.keeping = false
		return nil
	}
	write := t.writing()
	return t.shell.For(t, func() tea.Msg { return write() })
}

// homeless says that the text may only go into a vault and that there is none.
func (t *Tab) homeless() bool { return t.protected && !t.opts.Unsaved.Vault() }

// writing returns the work to keep the text as it is now.
func (t *Tab) writing() func() kept {
	text, _ := t.text.Snapshot()
	change := recovery.Change{Host: t.at.Host, Path: t.at.Path, Protected: t.protected}
	content := recovery.Content{Origin: t.doc.Origin(), Text: []byte(text)}
	slot, n, adopted, store := t.slot, t.slot.Next(), t.adopted, t.opts.Unsaved
	return func() kept {
		if err := slot.Keep(n, change, content); err != nil {
			return kept{err: err}
		}
		if adopted == nil {
			return kept{}
		}
		err := store.Drop(*adopted)
		return kept{err: err, adopted: err == nil}
	}
}

func (t *Tab) kept(msg kept) tea.Cmd {
	t.keeping, t.failed = false, msg.err
	if msg.adopted {
		t.adopted = nil
		return t.relist()
	}
	return nil
}

// giveUp drops what was kept, because it is saved or the person does not want it.
func (t *Tab) giveUp() {
	if t.slot == nil {
		return
	}
	t.slot.Drop(t.slot.Next())
	if t.adopted != nil {
		t.opts.Unsaved.DropSoon(*t.adopted)
		t.adopted = nil
	}
}

// Rescue implements tui.Rescuer.
func (t *Tab) Rescue() {
	t.stop()
	if t.slot == nil || t.text == nil {
		return
	}
	if !t.text.Modified() {
		t.giveUp()
		return
	}
	if !t.homeless() {
		// What was kept before stays where this fails, and nobody is there to hear of it.
		_ = t.writing()()
	}
}

// notKept says why unsaved changes would be lost, or "".
func (t *Tab) notKept() string {
	switch {
	case t.slot == nil:
		return ""
	case t.homeless():
		return t.say(tui.RightsText(t.doc.Files.Can(fsys.WindowsNames), textNoVault))
	case t.failed != nil:
		return t.say(textNotKept, oneLine(t.reason(t.failed)))
	}
	return ""
}

// restore puts the text of an earlier start in place, at once or when the file is open.
func (t *Tab) restore(l left) tea.Cmd {
	t.waiting = &l
	if t.text == nil {
		return nil
	}
	return tea.Batch(t.restorePending(), t.keepSoon())
}

func (t *Tab) restorePending() tea.Cmd {
	l := t.waiting
	if l == nil {
		return nil
	}
	t.waiting = nil
	if l.unsaved == nil {
		t.adopted = &l.Change
	}
	if t.doc.Exists && l.text == t.doc.Text && l.origin.BOM == t.doc.BOM {
		// It was saved right before the end. The next keep gives the change up.
		t.shell.Notify(kit.MessageStatus, t.say(textSavedAlready, kit.Escape(path.Base(t.at.Path))))
		return nil
	}
	if err := t.text.Load(l.text); err != nil {
		t.adopted = nil
		t.shell.Notify(kit.MessageError, err.Error())
		return nil
	}
	// No text has the revision 0, so this one counts as unsaved.
	t.text.MarkSaved(0)
	t.doc, t.protected, t.dirty = t.doc.From(l.origin), t.protected || l.Protected, true
	if l.unsaved != nil {
		return t.goOn(l.unsaved)
	}
	t.shell.Notify(kit.MessageStatus, t.say(textRestored))
	return nil
}

// goOn takes over a save from outside this tab that failed with err.
func (t *Tab) goOn(err error) tea.Cmd {
	if c := (*document.Conflict)(nil); errors.As(err, &c) {
		t.broken = c.Broken
		return t.save()
	}
	return t.settle(saved{job: t.begin(textSaving), path: t.at.Path, err: err})
}

// compareWith are the lines that differ between the file and the text of l.
func (a *area) compareWith(ctx context.Context, l left) ([]string, error) {
	files, err := a.opts.Connect(ctx, l.Host)
	if err != nil {
		return nil, err
	}
	doc, err := document.Open(ctx, files, l.Path)
	if err != nil {
		return nil, err
	}
	return a.differences(doc.Differences(l.text, maxCompared)), nil
}
