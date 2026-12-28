package project

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// end is one state of a comparison: a name that git resolves and the one shown for it.
type end struct {
	// ref is a commit ID, "HEAD" or the full name of a branch, so it is never read as an option.
	ref, label string
}

// span is what a comparison of two states is about. The tab that opens next takes it from the area.
type span struct {
	host, root string
	old, now   end
	// branches says that both are branches, which can be compared since their common base.
	branches bool
}

// rangeTab shows what differs between two states of a repository: its files, and the comparison of the marked one.
type rangeTab struct {
	pair
	area *area
	at   tui.Target
	span span
	// ctx ends with the tab.
	ctx  context.Context
	stop context.CancelFunc

	// reads counts the requests; only the answer to the last one is of use.
	reads int
	files fsys.FS
	// full says that the whole difference shows, not what the new side changed since the common base.
	full    bool
	err     error
	known   bool
	got     ranged
	entries map[kit.ItemID]entry
	broken  error
}

// ranged brings the commits of both sides and their files that differ.
type ranged struct {
	read int
	// old and now are the commits of the sides, and parent the one the new side is compared with.
	old, now, parent string
	// base is the common ancestor, or baseErr is why there is none.
	base    string
	baseErr error
	files   fsys.FS
	changes []git.Change
	lines   map[string]git.Lines
	err     error
}

func (a *area) openRange(tui.Target) (tui.Tab, tea.Cmd) {
	ctx, stop := context.WithCancel(context.Background())
	t := &rangeTab{area: a, at: tui.Target{Kind: KindRange, Host: a.span.host, Path: a.span.root}, span: a.span, ctx: ctx, stop: stop}
	// git may answer before the first drawing says how wide the tab is, so the comparison starts as if there were room.
	t.side, t.wide = a.newCompare(ctx), true
	t.build()
	return t, t.Reload()
}

func (t *rangeTab) build() {
	var mark kit.ItemID
	if t.list != nil {
		mark, _ = t.list.Selected()
	}
	shell := t.area.shell
	t.list, t.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnFile, Tone: tone}, {Title: textColumnLines, Right: true},
			{Title: textColumnWhere, Flex: true, Dimmed: true, Optional: true}},
		Keys: tui.ListKeys(), Menu: true, Empty: textRangeEmpty,
	}, shell.Keys(KindRange), shell.Text())
	t.fill()
	if t.broken == nil {
		t.list.Select(mark)
	}
}

func (t *rangeTab) fill() {
	if t.broken != nil {
		return
	}
	t.entries = map[kit.ItemID]entry{}
	items := make([]kit.ListItem, len(t.got.changes))
	for i, c := range t.got.changes {
		e := entry{side: staged, change: c}
		id := kit.ItemID(strconv.Itoa(i))
		t.entries[id] = e
		count := ""
		if n, ok := t.got.lines[c.Path]; ok {
			count = "+" + strconv.Itoa(n.Added) + " -" + strconv.Itoa(n.Removed)
		}
		items[i] = kit.ListItem{ID: id, Cells: slices.Insert(e.cells(), 1, count), SearchText: c.Path}
	}
	t.broken = t.list.SetItems(items)
}

// Reload implements tui.Worker. It resolves both sides again, since a branch may have moved.
func (t *rangeTab) Reload() tea.Cmd {
	t.reads++
	out := ranged{read: t.reads}
	span, full, connect := t.span, t.full, t.area.Connect
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(t.ctx, readTime)
		defer stop()
		if out.files, out.err = connect(ctx, span.host); out.err == nil {
			out.err = out.compare(ctx, span, full)
		}
		return out
	})
}

func (o *ranged) compare(ctx context.Context, s span, full bool) error {
	var err error
	if o.old, err = git.Resolve(ctx, o.files, s.root, s.old.ref); err != nil {
		return err
	}
	if o.now, err = git.Resolve(ctx, o.files, s.root, s.now.ref); err != nil {
		return err
	}
	o.parent = o.old
	if s.branches {
		o.base, o.baseErr = git.MergeBase(ctx, o.files, s.root, o.old, o.now)
		switch {
		case o.baseErr == nil && !full:
			o.parent = o.base
		case o.baseErr != nil && !errors.Is(o.baseErr, git.ErrNoBase) && !errors.Is(o.baseErr, git.ErrShallow):
			return o.baseErr
		}
	}
	if o.changes, err = git.Touched(ctx, o.files, s.root, o.now, o.parent); err != nil {
		return err
	}
	o.lines, err = git.CountLines(ctx, o.files, s.root, o.now, o.parent)
	return err
}

func (t *rangeTab) take(msg ranged) {
	if msg.read != t.reads {
		return
	}
	t.err, t.known, t.files = msg.err, msg.err == nil, msg.files
	t.got = msg
	t.fill()
}

// Info implements tui.Tab.
func (t *rangeTab) Info() tui.Info {
	title := kit.Escape(t.span.old.label) + ".." + kit.Escape(t.span.now.label)
	return tui.Info{Target: t.at, Title: title, Place: t.at.Path}
}

// Close implements tui.Tab.
func (t *rangeTab) Close() { t.stop() }

// Workplace implements tui.Worker.
func (t *rangeTab) Workplace() (tui.Workplace, bool) {
	return tui.Workplace{Host: t.at.Host, Dir: t.at.Path}, t.files != nil
}

// Input implements tui.Tab.
func (t *rangeTab) Input() kit.InputFocus {
	if t.broken != nil {
		return kit.InputNavigation
	}
	return t.pair.input()
}

// Hints implements tui.Tab.
func (t *rangeTab) Hints() []kit.Hint {
	if t.broken != nil {
		return nil
	}
	return t.pair.hints()
}

// marked is the marked file of the comparison.
func (t *rangeTab) marked() (subject, bool) {
	if t.broken != nil {
		return subject{}, false
	}
	id, _ := t.list.Selected()
	e, ok := t.entries[id]
	return subject{host: t.at.Host, root: t.at.Path, change: e.change, staged: true, commit: t.got.now, parent: t.got.parent, ranged: true}, ok
}

// Update implements tui.Tab.
func (t *rangeTab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case ranged:
		t.take(msg)
	case compared:
		t.side.take(msg)
	case repoChanged:
		if msg.host == t.at.Host && msg.root == t.at.Path {
			return t.Reload()
		}
	case tui.LanguageChanged:
		t.build()
	case tea.KeyPressMsg, tea.PasteMsg, kit.ActionID, kit.MouseResult:
		return tea.Batch(t.input(msg), t.follow())
	}
	return t.follow()
}

func (t *rangeTab) input(msg tea.Msg) tea.Cmd {
	if t.broken != nil || t.pair.update(t.area.shell.Keys(KindRange), msg) == "" {
		return nil
	}
	s, ok := t.marked()
	if !ok || !s.compares() {
		return nil
	}
	t.area.next = s
	return t.area.shell.Open(tui.Target{Kind: KindDiff, Host: s.host, Path: s.path()}, tui.InNewTab)
}

// follow lets the comparison show the marked file while there is room for it.
func (t *rangeTab) follow() tea.Cmd {
	s, ok := t.marked()
	if !ok || !t.wide || !t.known {
		t.side.clear()
		return nil
	}
	return t.area.shell.For(t, t.side.show(t.files, s))
}

// swap exchanges the old and the new side.
func (t *rangeTab) swap() tea.Cmd {
	t.span.old, t.span.now = t.span.now, t.span.old
	t.side.clear()
	return t.Reload()
}

// switchBase changes between what the new side changed since the common base and the full difference.
func (t *rangeTab) switchBase() tea.Cmd {
	t.full = !t.full
	t.side.clear()
	return t.Reload()
}

// named is a state with its label and commit.
func named(s end, id string) string {
	label, short := kit.Escape(s.label), id[:min(len(id), shortID)]
	if id == "" || label == short {
		return label
	}
	return label + " (" + short + ")"
}

// kind says in a line what the comparison shows.
func (t *rangeTab) kind() string {
	text := t.area.text
	switch {
	case !t.span.branches:
		return text(textRangeCommits)
	case errors.Is(t.got.baseErr, git.ErrShallow):
		return text(textRangeShallow)
	case t.got.baseErr != nil:
		return text(textRangeNoBase)
	case t.full:
		return text(textRangeAll)
	}
	return text(textRangeSince, t.got.base[:min(len(t.got.base), shortID)])
}

// Draw implements tui.Tab.
func (t *rangeTab) Draw(r tui.Room) (string, []kit.Target) {
	t.wide = r.Width >= sideFrom
	if t.broken != nil {
		return kit.Escape(t.broken.Error()), nil
	}
	line := func(style kit.TextStyle, say string) string {
		return " " + r.Styles.Render(style, r.Styles.Truncate(say, max(r.Width-2, 0)))
	}
	text := t.area.text
	head := []string{line(kit.StyleTitle, text(textRangeOld, named(t.span.old, t.got.old))), line(kit.StyleTitle, text(textRangeNew, named(t.span.now, t.got.now)))}
	if t.known {
		for _, one := range fileinfo.Wrap(t.kind(), r.Width-2) {
			head = append(head, " "+r.Styles.Render(kit.StyleHint, one))
		}
	}
	head = append(head, "")
	if !t.known {
		say := text(textComparing)
		if t.err != nil {
			say = t.area.reason(t.err)
		}
		return strings.Join(append(head, line(kit.StyleText, strings.Join(strings.Fields(kit.Escape(say)), " "))), "\n"), nil
	}
	rest := tui.Room{Styles: r.Styles, Width: r.Width, Height: max(r.Height-len(head), 1)}
	view, targets := t.pair.draw(rest, func(styles kit.Styles, width, height int) ([]string, []kit.Target) {
		return t.side.draw(styles, width, height, t.inSide)
	})
	return strings.Join(append(head, view), "\n"), kit.OffsetTargets(targets, 0, len(head))
}
