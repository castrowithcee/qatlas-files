package project

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// commitView shows a commit of the history: its message, the files it changes and the comparison of the marked one.
type commitView struct {
	pair
	tab   *historyTab
	entry git.LogEntry
	// stop ends what still loads.
	stop context.CancelFunc

	known   bool
	err     error
	changes []git.Change
	entries map[kit.ItemID]entry
	broken  error
}

// touched brings the files a commit changes.
type touched struct {
	id      string
	changes []git.Change
	err     error
}

// show opens a commit in place of the list.
func (t *historyTab) show(e git.LogEntry) tea.Cmd {
	ctx, stop := context.WithCancel(t.ctx)
	t.open = &commitView{tab: t, entry: e, stop: stop, pair: pair{side: t.area.newCompare(ctx), wide: t.wide}}
	t.open.build()
	files, root := t.files, t.at.Path
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(ctx, readTime)
		defer stop()
		out := touched{id: e.ID}
		out.changes, out.err = git.Touched(ctx, files, root, e.ID, e.Parent)
		return out
	})
}

func (v *commitView) build() {
	var mark kit.ItemID
	if v.list != nil {
		mark, _ = v.list.Selected()
	}
	shell := v.tab.area.shell
	v.list, v.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnFile, Tone: tone}, {Title: textColumnWhere, Flex: true, Dimmed: true, Optional: true}},
		Keys:    tui.ListKeys(), Menu: true, Empty: textEmptyCommit,
	}, shell.Keys(KindHistory), shell.Text())
	v.fill()
	if v.broken == nil {
		v.list.Select(mark)
	}
}

func (v *commitView) fill() {
	if v.broken != nil {
		return
	}
	v.entries = map[kit.ItemID]entry{}
	items := make([]kit.ListItem, len(v.changes))
	for i, c := range v.changes {
		e := entry{side: staged, change: c}
		id := kit.ItemID(strconv.Itoa(i))
		v.entries[id] = e
		items[i] = kit.ListItem{ID: id, Cells: e.cells(), SearchText: c.Path}
	}
	v.broken = v.list.SetItems(items)
}

func (v *commitView) take(msg touched) {
	v.known, v.err, v.changes = true, msg.err, msg.changes
	v.fill()
}

// marked is the marked file in this commit.
func (v *commitView) marked() (subject, bool) {
	if v.broken != nil {
		return subject{}, false
	}
	id, _ := v.list.Selected()
	e, ok := v.entries[id]
	return subject{host: v.tab.at.Host, root: v.tab.at.Path, change: e.change, staged: true, commit: v.entry.ID, parent: v.entry.Parent}, ok
}

// follow lets the comparison show the marked file while there is room for it.
func (v *commitView) follow() tea.Cmd {
	s, ok := v.marked()
	if !ok || !v.wide {
		v.side.clear()
		return nil
	}
	return v.tab.area.shell.For(v.tab, v.side.show(v.tab.files, s))
}

// leaves reports whether msg goes back to the history: not from the comparison, and not while the list is filtered.
func (v *commitView) leaves(msg tea.Msg) bool {
	if v.broken == nil && (v.inSide || v.list.Searching() || v.list.Query() != "") {
		return false
	}
	key, ok := msg.(tea.KeyPressMsg)
	return msg == tea.Msg(kit.ActionBack) || ok && v.tab.area.shell.Keys(KindHistory).Is(key, kit.ActionBack, kit.InputNavigation)
}

func (v *commitView) update(msg tea.Msg) tea.Cmd {
	if v.broken != nil || v.pair.update(v.tab.area.shell.Keys(KindHistory), msg) == "" {
		return nil
	}
	s, ok := v.marked()
	if !ok || !s.compares() {
		return nil
	}
	a := v.tab.area
	a.next = s
	return a.shell.Open(tui.Target{Kind: KindDiff, Host: s.host, Path: s.path()}, tui.InNewTab)
}

// about are the lines below the subject.
func (v *commitView) about() []string {
	e, text := v.entry, v.tab.area.text
	out := []string{text(textCommitBy, e.ID[:min(len(e.ID), shortID)], e.Author, when(e.When))}
	if e.Refs != "" {
		out = append(out, e.Refs)
	}
	if e.Merge {
		out = append(out, text(textIsMerge))
	}
	return out
}

func (v *commitView) draw(r tui.Room) (string, []kit.Target) {
	if v.broken != nil {
		return kit.Escape(v.broken.Error()), nil
	}
	line := func(style kit.TextStyle, say string) string {
		return " " + r.Styles.Render(style, r.Styles.Truncate(kit.Escape(say), max(r.Width-2, 0)))
	}
	head := []string{line(kit.StyleTitle, v.entry.Subject)}
	for _, one := range v.about() {
		head = append(head, line(kit.StyleHint, one))
	}
	if v.entry.Body != "" {
		body, room := fileinfo.Wrap(v.entry.Body, r.Width-2), max(r.Height/4, 1)
		cut := len(body) > room
		head = append(head, "")
		for _, one := range body[:min(len(body), room)] {
			head = append(head, " "+one)
		}
		if cut {
			head = append(head, " "+r.Styles.Render(kit.StyleHint, r.Styles.Truncate(v.tab.area.text(textMoreMessage), max(r.Width-2, 0))))
		}
	}
	head = append(head, "")
	rest := tui.Room{Styles: r.Styles, Width: r.Width, Height: max(r.Height-len(head), 1)}
	if !v.known || v.err != nil {
		say := v.tab.area.text(textComparing)
		if v.err != nil {
			say = v.tab.area.reason(v.err)
		}
		return strings.Join(append(head, line(kit.StyleText, strings.Join(strings.Fields(say), " "))), "\n"), nil
	}
	view, targets := v.pair.draw(rest, func(styles kit.Styles, width, height int) ([]string, []kit.Target) {
		return v.side.draw(styles, width, height, v.inSide)
	})
	return strings.Join(append(head, view), "\n"), kit.OffsetTargets(targets, 0, len(head))
}

func hasMessage(t *historyTab) kit.TextID {
	if t.open == nil {
		return textNoOpenCommit
	}
	return ""
}

// message shows the whole message of the open commit.
func (t *historyTab) message() tea.Cmd {
	e := t.open.entry
	details := []string{e.ID}
	if e.Body != "" {
		details = append(append(details, ""), strings.Split(e.Body, "\n")...)
	}
	return t.area.shell.Confirm(tui.Prompt{Screen: "history/message", Title: textColumnCommit, Question: e.Subject, Details: details, Notice: true}, nil)
}
