package editor

import (
	"context"
	"errors"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// UnsavedKind is the page that lists unsaved changes of earlier starts.
const UnsavedKind tui.Kind = "unsaved"

const (
	actRestore kit.ActionID = "unsaved.restore"
	actCompare kit.ActionID = "unsaved.compare"
)

// list shows the changes that were left.
type list struct {
	*area
	ctx     context.Context
	stop    context.CancelFunc
	changes []recovery.Change
	rows    *kit.List
	// err is why some cannot be read, and broken why there are no rows, which is a mistake in this package.
	err, broken error
}

// listed is the answer to load.
type listed struct {
	changes []recovery.Change
	err     error
}

func newList(a *area) *list {
	l := &list{area: a}
	l.ctx, l.stop = context.WithCancel(context.Background())
	l.build()
	return l
}

func (l *list) build() {
	keys := tui.ListKeys()
	l.rows, l.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnFile}, {Title: textColumnFolder, Flex: true, Dimmed: true}, {Title: textColumnHost}, {Title: textColumnKept, Optional: true}},
		Keys:    keys, Menu: true, Empty: textNothingLeft,
	}, l.shell.Keys(UnsavedKind), l.shell.Text())
	l.show()
}

func (l *list) show() {
	if l.broken != nil {
		return
	}
	items := make([]kit.ListItem, len(l.changes))
	for i, c := range l.changes {
		items[i] = kit.ListItem{ID: kit.ItemID(c.ID), Cells: []string{path.Base(c.Path), fsys.Native(c.Host, path.Dir(c.Path)), l.shell.HostName(c.Host), c.Kept.Local().Format(time.DateTime)}}
	}
	l.broken = l.rows.SetItems(items)
}

func (l *list) load() tea.Cmd {
	store := l.opts.Unsaved
	return l.shell.For(l, func() tea.Msg {
		changes, err := store.Left()
		return listed{changes, err}
	})
}

// relist reads the list again where it is open.
func (a *area) relist() tea.Cmd {
	if a.list == nil {
		return nil
	}
	return a.list.load()
}

// lookForLeft opens the list at the start where an earlier one has left changes.
func (a *area) lookForLeft() tea.Cmd {
	if a.opts.Unsaved == nil {
		return nil
	}
	var changes []recovery.Change
	var err error
	return a.shell.Background(func() { changes, err = a.opts.Unsaved.Left() }, func() tea.Cmd {
		if len(changes) == 0 && err == nil {
			return nil
		}
		return a.shell.Open(tui.Target{Kind: UnsavedKind}, tui.InNewTab)
	})
}

func (a *area) listActions() []tui.Action {
	if a.opts.Unsaved == nil {
		return nil
	}
	page := []string{string(UnsavedKind)}
	marked := func(t tui.Tab) kit.TextID {
		if _, ok := t.(*list).marked(); !ok {
			return textNoneMarked
		}
		return ""
	}
	add := func(act kit.Action, command string, priority int, run func(*list, recovery.Change) tea.Cmd) tui.Action {
		return tui.Action{Action: act, Command: command, Does: kit.CommandDo, Priority: priority, Ready: marked, OnEntry: tui.OneEntry,
			Run: func(t tui.Tab) tea.Cmd { l := t.(*list); c, _ := l.marked(); return run(l, c) }}
	}
	drop := tui.Standard(kit.ActionDelete, UnsavedKind)
	drop.Help, drop.Explain = kit.TextKeyDiscard, textExplainDrop
	return []tui.Action{
		add(kit.Action{ID: actRestore, Level: kit.LevelLetter, DefaultKeys: []string{"b"}, Help: textRestore, Explain: textExplainRestore, Pages: page}, "restore change", 1, (*list).restore),
		add(kit.Action{ID: actCompare, Level: kit.LevelLetter, DefaultKeys: []string{"v"}, Help: textCompare, Explain: textExplainCompare, Pages: page}, "compare change", 2, (*list).compare),
		add(drop, "discard change", 3, (*list).drop),
	}
}

func (l *list) marked() (recovery.Change, bool) {
	if l.broken != nil {
		return recovery.Change{}, false
	}
	id, ok := l.rows.Selected()
	for _, c := range l.changes {
		if ok && kit.ItemID(c.ID) == id {
			return c, true
		}
	}
	return recovery.Change{}, false
}

// read gets the text of c and hands it to then on the event loop. For a protected one the vault has to be open.
func (l *list) read(c recovery.Change, work func(left) error, then func(left) tea.Cmd) tea.Cmd {
	out := left{Change: c}
	var err error
	return l.shell.Background(func() {
		if c.Protected {
			if err = l.opts.Unlock(l.ctx); err != nil {
				return
			}
		}
		var content recovery.Content
		if content, err = l.opts.Unsaved.Content(c); err != nil {
			return
		}
		if out.origin, out.text = content.Origin, string(content.Text); work != nil {
			err = work(out)
		}
	}, func() tea.Cmd {
		if err == nil {
			return then(out)
		}
		if !errors.Is(err, tui.ErrDeclined) && !errors.Is(err, context.Canceled) {
			l.shell.Notify(kit.MessageError, l.say(textNotRead, oneLine(l.reason(err))))
		}
		return l.relist()
	})
}

func (l *list) reason(err error) string {
	if errors.Is(err, vault.ErrAbsent) || errors.Is(err, vault.ErrNotFound) {
		return l.say(textNotInVault)
	}
	if id := refusal(err); id != "" {
		return l.say(textNoText)
	}
	return fileinfo.Reason(l.shell.Text(), l.shell.Hosts(), err)
}

// restore opens the file with the text that was left. The change stays until that text is kept anew.
func (l *list) restore(c recovery.Change) tea.Cmd {
	return l.read(c, nil, func(one left) tea.Cmd {
		at := tui.Target{Kind: Kind, Host: c.Host, Path: c.Path}
		if there := l.shell.Find(at); there != nil && there.Info().Changed {
			l.shell.Notify(kit.MessageWarning, l.say(textOpenChanged))
			return nil
		}
		cmd := l.shell.OpenTab(at, tui.InNewTab)
		t, ok := l.shell.Active().(*Tab)
		if !ok {
			return cmd
		}
		return tea.Batch(cmd, t.restore(one))
	})
}

// compare shows what differs between the file and the text that was left.
func (l *list) compare(c recovery.Change) tea.Cmd {
	var lines []string
	return l.read(c, func(one left) (err error) {
		ctx, end := fsys.AsOne(l.ctx)
		defer end()
		lines, err = l.compareWith(ctx, one)
		return err
	}, func(left) tea.Cmd {
		question := textDiffers
		if len(lines) == 0 {
			question = textSame
		}
		return l.shell.Confirm(tui.Prompt{Screen: "unsaved/compare", Title: textCompare, Question: l.say(question, path.Base(c.Path)), Notice: true, Details: lines}, nil)
	})
}

func (l *list) drop(c recovery.Change) tea.Cmd {
	return l.shell.Confirm(tui.Prompt{Screen: "unsaved/discard", Title: textUnsaved, Question: l.say(textDropAsk, path.Base(c.Path)), Consequence: l.say(textDropThen),
		Yes: kit.TextKeyDiscard, Danger: true}, func() tea.Cmd {
		var err error
		return l.shell.Background(func() { err = l.opts.Unsaved.Drop(c) }, func() tea.Cmd {
			if err != nil {
				l.shell.Notify(kit.MessageError, l.say(textNotDropped, oneLine(l.reason(err))))
			}
			return l.relist()
		})
	})
}

// Info implements tui.Tab.
func (l *list) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: UnsavedKind}, Title: l.say(textUnsaved)}
}

// Close implements tui.Tab.
func (l *list) Close() {
	l.stop()
	l.area.list = nil
}

// Input implements tui.Tab.
func (l *list) Input() kit.InputFocus {
	if l.broken != nil {
		return kit.InputNavigation
	}
	return l.rows.Input()
}

// Hints implements tui.Tab.
func (l *list) Hints() []kit.Hint {
	if l.broken != nil {
		return nil
	}
	return l.rows.Hints()
}

// Update implements tui.Tab.
func (l *list) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case listed:
		l.changes, l.err = msg.changes, msg.err
		l.show()
		return nil
	case tui.LanguageChanged:
		l.build()
		return nil
	}
	if l.broken != nil {
		return nil
	}
	var open kit.ItemID
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		open, _ = l.rows.Update(msg)
	case tea.PasteMsg:
		l.rows.Paste(msg.Content)
	case kit.ActionID:
		open, _ = l.rows.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			l.rows.Wheel(msg.WheelSteps)
		} else {
			open, _ = l.rows.Click(msg)
		}
	}
	if c, ok := l.marked(); ok && open != "" {
		return l.restore(c)
	}
	return nil
}

// PointAt implements tui.EntryPointer. Enter does the same as the action to restore.
func (l *list) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	at, ok := tui.PointInList(l.rows, r, func(id kit.ItemID) string { return string(id) })
	at.NoEnter = true
	return at, ok
}

// Draw implements tui.Tab.
func (l *list) Draw(r tui.Room) (string, []kit.Target) {
	lines := []string{""}
	say := []string{l.say(textAboutUnsaved)}
	if l.err != nil {
		say = append(say, l.say(textNotListed, oneLine(l.err.Error())))
	}
	if l.broken != nil {
		say = []string{l.broken.Error()}
	}
	for _, one := range say {
		for _, line := range fileinfo.Wrap(one, max(r.Width-2, 1)) {
			lines = append(lines, " "+line)
		}
	}
	if l.broken != nil {
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), nil
	}
	lines = append(lines, "")
	view, targets := l.rows.View(r.Styles, r.Width, max(r.Height-len(lines), 1))
	return strings.Join(append(lines, view), "\n"), kit.OffsetTargets(targets, 0, len(lines))
}

// Back implements tui.Backer.
func (l *list) Back() bool {
	if l.broken != nil {
		return false
	}
	_, done := l.rows.Act(kit.ActionBack)
	return done
}
