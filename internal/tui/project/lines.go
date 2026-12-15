package project

import (
	"context"
	"errors"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// moved says that lines have changed sides, or why not.
type moved struct {
	from subject
	err  error
}

// repoChanged tells every tab that the index of a repository has changed.
type repoChanged struct{ host, root string }

// changedLines are the places of the lines that differ in the row at, or in its whole hunk where the row is the head of
// one.
func (c *compare) changedLines(at int) [][2]int {
	if c.shown.commit != "" || at < 0 || at >= len(c.rows) || c.rows[at].hunk < 0 {
		return nil
	}
	if len(c.rows[at].cells) == 0 {
		return c.hunkLines(c.rows[at].hunk)
	}
	var out [][2]int
	for _, one := range c.rows[at].cells {
		if one.line.Sign == '-' || one.line.Sign == '+' {
			out = append(out, one.place)
		}
	}
	return out
}

func (c *compare) hunkLines(hunk int) [][2]int {
	var out [][2]int
	for j, l := range c.diff.Hunks[hunk].Lines {
		if l.Sign != ' ' {
			out = append(out, [2]int{hunk, j})
		}
	}
	return out
}

// toggle picks the lines of a row, or drops them where all of them are picked.
func (c *compare) toggle(at int) {
	lines := c.changedLines(at)
	all := true
	for _, place := range lines {
		all = all && c.picked[place]
	}
	if c.picked == nil {
		c.picked = git.Pick{}
	}
	for _, place := range lines {
		if all {
			delete(c.picked, place)
		} else {
			c.picked[place] = true
		}
	}
}

// click puts the mark on the row of a target, and toggles its lines unless the click only brings the focus.
func (c *compare) click(item string, only bool) {
	n, ok := strings.CutPrefix(item, rowItem)
	at, err := strconv.Atoi(n)
	if !ok || err != nil || at >= len(c.rows) {
		return
	}
	if c.at = at; !only {
		c.toggle(at)
	}
}

// canMove says why no line can be staged, or be taken back with staged.
func (c *compare) canMove(staged bool) kit.TextID {
	d := c.diff
	switch {
	case c.moving:
		return textBusy
	case c.shown.commit != "":
		return textInHistory
	case !c.known || c.err != nil || c.shown.staged != staged || len(d.Hunks) == 0 && !d.Binary:
		if staged {
			return textNothingStaged
		}
		return textNothingToStage
	case !c.shown.change.HasLines(staged) || d.Binary || d.Cut:
		return textWholeOnly
	case len(c.picked) == 0 && (c.at >= len(c.rows) || c.rows[c.at].hunk < 0):
		return textNoLine
	}
	return ""
}

// moveLines stages the picked lines or takes them back, or those of the hunk under the mark where none is picked.
func (c *compare) moveLines(files fsys.FS) tea.Cmd {
	from, shown, pick := c.shown, c.diff, git.Pick{}
	for place := range c.picked {
		pick[place] = true
	}
	if len(pick) == 0 {
		for _, place := range c.hunkLines(c.rows[c.at].hunk) {
			pick[place] = true
		}
	}
	c.moving = true
	return func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		return moved{from: from, err: git.MoveLines(ctx, files, from.root, from.change, from.staged, shown, pick)}
	}
}

// settle follows the end of moveLines. Every tab that shows the repository then reads it again.
func (c *compare) settle(msg moved) tea.Cmd {
	c.moving = false
	switch {
	case errors.Is(msg.err, git.ErrStale):
		c.area.shell.Notify(kit.MessageWarning, c.area.text(textStale))
	case msg.err != nil:
		c.area.shell.Notify(kit.MessageError, strings.Join(strings.Fields(c.area.reason(msg.err)), " "))
	default:
		c.picked = nil
	}
	return c.area.shell.Tell(repoChanged{msg.from.host, msg.from.root})
}

// lineActions work on the lines of a comparison in a tab of its own.
func (a *area) lineActions() []tui.Action {
	on := func(id kit.ActionID, key string, help, explain kit.TextID, command string, button int, staged bool) tui.Action {
		return tui.Action{Action: kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(KindDiff)}},
			Command: command, Does: kit.CommandDo, Button: button, Priority: 1,
			Ready: func(t tui.Tab) kit.TextID { return t.(*diffTab).canMove(staged) },
			Run: func(t tui.Tab) tea.Cmd {
				d := t.(*diffTab)
				return a.shell.For(d, d.moveLines(d.files))
			}}
	}
	return []tui.Action{on(actStage, "s", textStage, textExplainStageLines, "stage", 9, false),
		on(actUnstage, "u", textUnstage, textExplainUnstageLines, "unstage", 8, true)}
}
