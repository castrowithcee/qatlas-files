package project

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// Tab shows the changes of every repository of a project beside the comparison of the marked one.
type Tab struct {
	area *area
	at   tui.Target
	// ctx ends with the tab.
	ctx  context.Context
	stop context.CancelFunc

	// reads counts the looks; only the last one is of use.
	reads   int
	loading bool
	files   fsys.FS
	repos   []repo
	err     error

	list    *kit.List
	entries map[kit.ItemID]entry
	// broken is why a part of the kit cannot be built, which is a mistake in this package.
	broken error
	// busy says that git changes something.
	busy bool
	// places are the folders a discard changes, for the other tabs.
	places map[fsys.Location]bool

	// side is the comparison beside the list, and inSide says that the keys move in it.
	side   compare
	inSide bool
	wide   bool

	// form is the open commit. drafts keep the messages of those that were left.
	form   *form
	drafts map[string]string
}

// changedMsg says that git has changed something, or why not.
type changedMsg struct {
	err error
	// clear says that the ticks have done their work.
	clear bool
}

func (a *area) open(at tui.Target) (tui.Tab, tea.Cmd) {
	t := &Tab{area: a, at: at, drafts: map[string]string{}}
	t.ctx, t.stop = context.WithCancel(context.Background())
	t.side = compare{area: a, ctx: t.ctx}
	t.build()
	return t, t.Reload()
}

func (t *Tab) text(id kit.TextID, args ...any) string { return t.area.text(id, args...) }

func (t *Tab) build() {
	var mark kit.ItemID
	if t.list != nil {
		mark, _ = t.list.Selected()
	}
	t.list, t.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnFile, Tone: tone}, {Title: textColumnWhere, Flex: true, Dimmed: true, Optional: true}},
		Keys:    tickKeys(), Ticks: true, Outline: true, Empty: textAllCommitted,
	}, t.area.shell.Keys(Kind), t.area.shell.Text())
	if t.broken == nil {
		t.list.SetGrouped(true)
		t.fill()
		t.list.Select(mark)
	}
}

func tickKeys() kit.ListKeys {
	keys := tui.ListKeys()
	keys.Toggle = tui.ActToggle
	return keys
}

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	changed := t.form != nil && t.form.changed()
	for _, draft := range t.drafts {
		changed = changed || draft != ""
	}
	return tui.Info{Target: t.at, Title: path.Base(t.at.Path), Changed: changed}
}

// Close implements tui.Tab. A commit goes on to its end.
func (t *Tab) Close() { t.stop() }

// marked is the entry under the mark.
func (t *Tab) marked() (entry, bool) {
	if t.broken != nil {
		return entry{}, false
	}
	id, ok := t.list.Selected()
	e, known := t.entries[id]
	return e, ok && known
}

// chosen are the ticked entries, or else the marked one, or all in the marked group.
func (t *Tab) chosen() []entry {
	if t.broken != nil {
		return nil
	}
	var out []entry
	for _, id := range t.list.Ticked() {
		if e, ok := t.entries[id]; ok {
			out = append(out, e)
		}
	}
	if len(out) > 0 {
		return out
	}
	if e, ok := t.marked(); ok {
		return []entry{e}
	}
	key, ok := t.list.SelectedGroup()
	if !ok {
		return nil
	}
	for _, id := range t.list.Shown() {
		// The key of a repository begins those of its groups.
		if strings.HasPrefix(string(id), key+" ") {
			out = append(out, t.entries[id])
		}
	}
	return out
}

// repo is the repository the mark stands in, or the only one.
func (t *Tab) repo() (repo, bool) {
	if t.broken != nil {
		return repo{}, false
	}
	if e, ok := t.marked(); ok {
		return t.repos[e.repo], true
	}
	if key, ok := t.list.SelectedGroup(); ok {
		n, _, _ := strings.Cut(key, " ")
		if i := number(n); i < len(t.repos) {
			return t.repos[i], true
		}
	}
	if len(t.repos) == 1 {
		return t.repos[0], true
	}
	return repo{}, false
}

func number(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

// Workplace implements tui.Worker. Commands run in the repository of the mark.
func (t *Tab) Workplace() (tui.Workplace, bool) {
	if t.files == nil {
		return tui.Workplace{}, false
	}
	out := tui.Workplace{Host: t.at.Host, Dir: t.at.Path}
	if t.form != nil {
		out.Dir = t.form.repo.root
	} else if r, ok := t.repo(); ok {
		out.Dir = r.root
	}
	if e, ok := t.marked(); ok {
		out.Selected = []string{t.subject(e).path()}
	}
	return out, true
}

// Selected implements tui.Selector: a new tab shows the marked file.
func (t *Tab) Selected() (tui.Target, bool) {
	e, ok := t.marked()
	if !ok || canEdit(t) != "" {
		return tui.Target{Host: t.at.Host, Path: t.at.Path}, true
	}
	return tui.Target{Kind: t.area.File, Host: t.at.Host, Path: t.subject(e).path()}, true
}

func (t *Tab) subject(e entry) subject {
	return subject{host: t.at.Host, root: t.repos[e.repo].root, change: e.change, staged: e.side == staged}
}

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	switch {
	case t.form != nil:
		return t.form.input()
	case t.broken != nil || t.inSide:
		return kit.InputNavigation
	}
	return t.list.Input()
}

// Hints implements tui.Tab.
func (t *Tab) Hints() []kit.Hint {
	if t.form != nil {
		return t.form.hints()
	}
	if t.broken != nil {
		return nil
	}
	var out []kit.Hint
	if t.inSide {
		out = t.side.hints()
	} else {
		out = t.list.Hints()
	}
	if t.wide {
		out = append(out, kit.Hint{Action: tui.ActNext, Label: textOther, Priority: 2})
	}
	return out
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	return tea.Batch(t.handle(msg), t.follow())
}

// follow lets the comparison show the marked entry while there is room for it.
func (t *Tab) follow() tea.Cmd {
	e, ok := t.marked()
	if !ok || !t.wide || t.files == nil {
		t.side.clear()
		return nil
	}
	return t.area.shell.For(t, t.side.show(t.files, t.subject(e)))
}

func (t *Tab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case looked:
		return t.take(msg)
	case compared:
		t.side.take(msg)
	case changedMsg:
		return t.settled(msg)
	case moved:
		return t.side.settle(msg)
	case repoChanged, tui.FoldersChanged:
		if t.concerns(msg) {
			return t.Reload()
		}
	case prepared:
		return t.edited(msg)
	case hookLines:
		return t.hear(msg)
	case committed:
		return t.finish(msg)
	case tui.LanguageChanged:
		t.build()
		if t.form != nil {
			t.form.build()
		}
	default:
		return t.input(msg)
	}
	return nil
}

// settled follows the end of a change.
func (t *Tab) settled(msg changedMsg) tea.Cmd {
	t.busy = false
	if msg.err != nil {
		t.complain(msg.err)
	} else if msg.clear && t.broken == nil {
		t.broken = t.list.SetTicked(nil)
	}
	if places := t.places; places != nil {
		t.places = nil
		return t.area.shell.Tell(tui.FoldersChanged{Places: places})
	}
	return t.Reload()
}

// concerns reports whether a change elsewhere happened in the project.
func (t *Tab) concerns(msg tea.Msg) bool {
	if msg, ok := msg.(repoChanged); ok {
		return msg.host == t.at.Host && slices.ContainsFunc(t.repos, func(r repo) bool { return r.root == msg.root })
	}
	c, _ := msg.(tui.FoldersChanged)
	for at := range c.Places {
		if at.Host == t.at.Host && (at.Path == t.at.Path || strings.HasPrefix(at.Path, strings.TrimSuffix(t.at.Path, "/")+"/")) {
			return true
		}
	}
	return false
}

func (t *Tab) take(msg looked) tea.Cmd {
	if msg.read != t.reads {
		return nil
	}
	t.loading, t.err = false, msg.err
	if msg.err != nil {
		if len(t.repos) > 0 {
			t.complain(msg.err)
		}
		return nil
	}
	t.files, t.repos = msg.files, msg.repos
	next := t.heirs()
	t.fill()
	for _, id := range next {
		if _, ok := t.entries[id]; ok && t.broken == nil {
			t.list.Select(id)
			break
		}
	}
	// The content may differ under the same mark.
	t.side.stale = true
	return nil
}

// input takes keys, clicks and pasted text.
func (t *Tab) input(msg tea.Msg) tea.Cmd {
	if t.form != nil {
		return t.formInput(msg)
	}
	if t.broken != nil {
		return nil
	}
	var opened kit.ItemID
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		opened = t.key(msg)
	case tea.PasteMsg:
		if !t.inSide {
			t.list.Paste(msg.Content)
		}
	case kit.ActionID:
		switch {
		case msg == tui.ActNext:
			t.inSide = !t.inSide
		case t.inSide:
			t.side.act(msg)
		default:
			opened, _ = t.list.Act(msg)
		}
	case kit.MouseResult:
		opened = t.mouse(msg)
	}
	if opened != "" {
		return t.openDiff()
	}
	return nil
}

func (t *Tab) key(msg tea.KeyPressMsg) kit.ItemID {
	keys := t.area.shell.Keys(Kind)
	is := func(id kit.ActionID) bool {
		return t.Input() == kit.InputNavigation && keys.Is(msg, id, kit.InputNavigation)
	}
	switch {
	case t.wide && (is(tui.ActNext) || is(tui.ActPrevious)):
		t.inSide = !t.inSide
	case !t.inSide:
		opened, _ := t.list.Update(msg)
		return opened
	case !t.side.key(keys, msg) && is(kit.ActionBack):
		t.inSide = false
	}
	return ""
}

func (t *Tab) mouse(r kit.MouseResult) kit.ItemID {
	if strings.HasPrefix(r.Item, rowItem) {
		if r.WheelSteps != 0 {
			t.side.scroll(r.WheelSteps * kit.WheelTextLines)
		} else {
			t.side.click(r.Item, !t.inSide)
			t.inSide = true
		}
		return ""
	}
	if r.WheelSteps != 0 {
		t.list.Wheel(r.WheelSteps)
		return ""
	}
	t.inSide = false
	opened, _ := t.list.Click(r)
	return opened
}

// complain shows one error in the line for messages and several as a list.
func (t *Tab) complain(err error) {
	var all []string
	var add func(error)
	add = func(err error) {
		if several, ok := err.(interface{ Unwrap() []error }); ok {
			for _, one := range several.Unwrap() {
				add(one)
			}
			return
		}
		text := strings.Join(strings.Fields(t.area.reason(err)), " ")
		var about *fileError
		if errors.As(err, &about) {
			text = about.name + ": " + text
		}
		all = append(all, text)
	}
	add(err)
	if len(all) == 1 {
		t.area.shell.Notify(kit.MessageError, all[0])
		return
	}
	_ = t.area.shell.Confirm(tui.Prompt{Title: textErrorsTitle, Question: t.text(textErrors, len(all)), Details: all, Notice: true}, nil)
}

// reason is err as a sentence, or in several lines.
func (a *area) reason(err error) string {
	for _, known := range []struct {
		kind error
		text kit.TextID
	}{{git.ErrMissing, textGitMissing}, {git.ErrBlocked, textBlocked}, {git.ErrFiltered, textFiltered}, {git.ErrNoLines, textWholeOnly}, {trash.ErrNone, textNoTrash}} {
		if errors.Is(err, known.kind) {
			return a.text(known.text)
		}
	}
	return fileinfo.Reason(a.shell.Text(), a.shell.Hosts(), err)
}

// openDiff compares the marked file in a tab of its own.
func (t *Tab) openDiff() tea.Cmd {
	e, ok := t.marked()
	if !ok || !t.subject(e).compares() {
		return nil
	}
	t.area.next = t.subject(e)
	return t.area.shell.Open(tui.Target{Kind: KindDiff, Host: t.at.Host, Path: t.area.next.path()}, tui.InNewTab)
}

func canEdit(t *Tab) kit.TextID {
	e, ok := t.marked()
	switch {
	case t.form != nil:
		return textInCommit
	case !ok:
		return textNoFile
	case e.change.Submodule || !t.subject(e).compares():
		return textIsRepo
	case e.change.Tree == git.Deleted || e.side == staged && e.change.Index == git.Deleted:
		return textIsGone
	}
	return ""
}

func (t *Tab) edit() tea.Cmd {
	e, _ := t.marked()
	return t.area.shell.Open(tui.Target{Kind: t.area.File, Host: t.at.Host, Path: t.subject(e).path()}, tui.InNewTab)
}
