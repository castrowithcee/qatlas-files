package project

import (
	"context"
	"errors"
	"slices"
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
	hunk, places := c.Hunk(at)
	if c.shown.commit != "" || hunk < 0 {
		return nil
	}
	if len(places) == 0 {
		return c.hunkLines(hunk)
	}
	return slices.DeleteFunc(places, func(p [2]int) bool { return c.Diff.Hunks[p[0]].Lines[p[1]].Sign == ' ' })
}

func (c *compare) hunkLines(hunk int) [][2]int {
	var out [][2]int
	for j, l := range c.Diff.Hunks[hunk].Lines {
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
		all = all && c.Picked[place]
	}
	if c.Picked == nil {
		c.Picked = git.Pick{}
	}
	for _, place := range lines {
		if all {
			delete(c.Picked, place)
		} else {
			c.Picked[place] = true
		}
	}
}

// click puts the mark on the row of a target, and toggles its lines unless the click only brings the focus.
func (c *compare) click(item string, only bool) {
	at, ok := c.Row(item)
	if !ok {
		return
	}
	if c.At = at; !only {
		c.toggle(at)
	}
}

// canMove says why no line can be staged, or be taken back where the staged side shows.
func (c *compare) canMove() kit.TextID {
	d, staged := c.Diff, c.shown.staged
	hunk, _ := c.Hunk(c.At)
	switch {
	case c.moving:
		return textBusy
	case c.shown.commit != "":
		return textInHistory
	case !c.known || c.err != nil || len(d.Hunks) == 0 && !d.Binary:
		if staged {
			return textNothingStaged
		}
		return textNothingToStage
	case !c.shown.change.HasLines(staged) || d.Binary || d.Cut:
		return textWholeOnly
	case len(c.Picked) == 0 && hunk < 0:
		return textNoLine
	}
	return ""
}

// moveLines stages the picked lines or takes them back, or those of the hunk under the mark where none is picked.
func (c *compare) moveLines(files fsys.FS) tea.Cmd {
	from, shown, pick := c.shown, c.Diff, git.Pick{}
	for place := range c.Picked {
		pick[place] = true
	}
	if len(pick) == 0 {
		hunk, _ := c.Hunk(c.At)
		for _, place := range c.hunkLines(hunk) {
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
		c.Picked = nil
	}
	return c.area.shell.Tell(repoChanged{msg.from.host, msg.from.root})
}

// lineActions work on the lines of a comparison in a tab of its own.
func (a *area) lineActions() []tui.Action {
	act := letter(actStage, "s", textStage, textExplainStageLines)
	act.Pages = []string{string(KindDiff)}
	return []tui.Action{{Action: act, Command: "stage", Aliases: []string{"unstage"}, Does: kit.CommandDo, Priority: 1,
		Label: func(t tui.Tab) kit.TextID { return stageLabel(t.(*diffTab).shown.staged) },
		Ready: func(t tui.Tab) kit.TextID { return t.(*diffTab).canMove() },
		Run: func(t tui.Tab) tea.Cmd {
			d := t.(*diffTab)
			return a.shell.For(d, d.moveLines(d.files))
		}}}
}
