package project

import (
	"context"
	"reflect"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/diffview"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	// pause is how long a comparison waits while someone moves through the list.
	pause = 80 * time.Millisecond
)

// compare shows how the two sides of a file differ.
type compare struct {
	// View picks the lines to be staged or taken back.
	diffview.View
	area *area
	ctx  context.Context

	shown subject
	// stale says that the file may have changed since.
	stale bool
	// asked counts the requests; only the last answer is of use. stop ends one, nil while none runs.
	asked int
	stop  context.CancelFunc

	known bool
	err   error
	// moving says that git changes the index for this comparison.
	moving bool
}

type compared struct {
	asked  int
	diff   git.Diff
	colors [][][]kit.TextSpan
	err    error
}

func (a *area) newCompare(ctx context.Context) compare {
	return compare{area: a, ctx: ctx, View: diffview.View{Text: a.text}}
}

func (c *compare) clear() {
	if c.stop != nil {
		c.stop()
	}
	asked := c.asked
	*c = c.area.newCompare(c.ctx)
	c.asked = asked
}

// show returns the command that compares s, or nil where that shows already.
func (c *compare) show(files fsys.FS, s subject) tea.Cmd {
	if c.shown == s && !c.stale {
		return nil
	}
	hurry := c.stop != nil
	if hurry {
		c.stop()
	}
	if c.shown != s {
		c.clear()
	}
	c.shown, c.stale = s, false
	if !s.compares() {
		return nil
	}
	ctx, stop := context.WithTimeout(c.ctx, readTime)
	c.stop = stop
	c.asked++
	asked := c.asked
	return func() tea.Msg {
		if hurry {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(pause):
			}
		}
		var d git.Diff
		var err error
		if s.commit != "" {
			d, err = git.CompareCommit(ctx, files, s.root, s.commit, s.parent, s.change)
		} else {
			d, err = git.Compare(ctx, files, s.root, s.change, s.staged)
		}
		return compared{asked: asked, diff: d, colors: diffview.Colors(s.change.Path, d), err: err}
	}
}

func (c *compare) take(msg compared) {
	if msg.asked != c.asked || c.stop == nil {
		return
	}
	c.stop()
	if !reflect.DeepEqual(c.Diff, msg.diff) {
		c.Picked = nil // it names lines of the old one
	}
	c.stop, c.known, c.err = nil, true, msg.err
	c.Set(msg.diff, msg.colors)
}

func (c *compare) key(keys *kit.Keymap, msg tea.KeyPressMsg) bool {
	if keys.Is(msg, tui.ActToggle, kit.InputNavigation) {
		c.act(tui.ActToggle)
		return true
	}
	return c.Key(keys, msg)
}

func (c *compare) act(id kit.ActionID) {
	if id == tui.ActToggle {
		c.toggle(c.At)
		return
	}
	c.Act(id)
}

// draw is View.Draw with a word where there is nothing to compare.
func (c *compare) draw(styles kit.Styles, width, height int, focused bool) ([]string, []kit.Target) {
	say := c.say()
	if say == "" {
		return c.Draw(styles, width, height, focused)
	}
	lines := fileinfo.Wrap(say, width)
	for i := range lines {
		lines[i] = styles.Render(kit.StyleHint, lines[i])
	}
	return lines[:min(len(lines), height)], nil
}

func (c *compare) hints() []kit.Hint {
	out := []kit.Hint{{Action: tui.ActUp, Label: kit.TextKeyUp, Kind: kit.HintNavigation}, {Action: tui.ActDown, Label: kit.TextKeyDown, Kind: kit.HintNavigation}}
	if c.shown.commit == "" {
		out = append(out, kit.Hint{Action: tui.ActToggle, Label: textPick, Priority: 1})
	}
	return out
}

// say is what stands in place of a comparison.
func (c *compare) say() string {
	d := c.Diff
	switch {
	case c.shown == subject{}:
		return ""
	case !c.shown.compares():
		return c.area.text(textIsRepo)
	case !c.known:
		return c.area.text(textComparing)
	case c.err != nil:
		return c.area.reason(c.err)
	case d.Binary:
		return c.area.text(textBinary)
	case len(d.Hunks) == 0 && (d.OldMode == "" || d.NewMode == ""):
		return c.area.text(textSameContent)
	}
	return ""
}
