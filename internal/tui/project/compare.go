package project

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	// splitFrom is the width from which the two sides stand side by side.
	splitFrom = 100
	// sidestep is how many columns one key moves the text sideways.
	sidestep = 8
	// pause is how long a comparison waits while someone moves through the list.
	pause = 80 * time.Millisecond

	sideItem = "project.side"
)

// compare shows how the two sides of a file differ.
type compare struct {
	area *area
	ctx  context.Context

	shown subject
	// stale says that the file may have changed since.
	stale bool
	// asked counts the requests; only the last answer is of use. stop ends one, nil while none runs.
	asked int
	stop  context.CancelFunc

	known  bool
	diff   git.Diff
	err    error
	colors [][][]kit.TextSpan

	// rows are the lines on the screen for a width, with the sides beside each other where split is set.
	rows  []row
	split bool
	fresh bool

	top, left, height int
}

type compared struct {
	asked  int
	diff   git.Diff
	colors [][][]kit.TextSpan
	err    error
}

// row is a line of the comparison: text alone, or the cells of one or both sides.
type row struct {
	text  string
	cells []cell
}

type cell struct {
	// old and now are the numbers of the line on the two sides, 0 for none.
	old, now int
	line     git.Line
	colors   []kit.TextSpan
}

func (c *compare) clear() {
	if c.stop != nil {
		c.stop()
	}
	*c = compare{area: c.area, ctx: c.ctx, asked: c.asked}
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
		d, err := git.Compare(ctx, files, s.root, s.change, s.staged)
		return compared{asked: asked, diff: d, colors: colorsOf(s.change, d), err: err}
	}
}

func (c *compare) take(msg compared) {
	if msg.asked != c.asked || c.stop == nil {
		return
	}
	c.stop()
	c.stop, c.known, c.fresh = nil, true, false
	c.diff, c.colors, c.err = msg.diff, msg.colors, msg.err
}

// colorsOf are the syntax colours of every line. Each side of a hunk is coloured for itself.
func colorsOf(change git.Change, d git.Diff) [][][]kit.TextSpan {
	out := make([][][]kit.TextSpan, len(d.Hunks))
	for i, h := range d.Hunks {
		side := func(without byte) [][]kit.TextSpan {
			var text strings.Builder
			for _, l := range h.Lines {
				if l.Sign != without {
					text.WriteString(l.Text + "\n")
				}
			}
			return viewer.Colors(change.Path, text.String())
		}
		old, now := side('+'), side('-')
		at := func(all [][]kit.TextSpan, n int) []kit.TextSpan {
			if n < len(all) {
				return all[n]
			}
			return nil
		}
		o, n := 0, 0
		for _, l := range h.Lines {
			if l.Sign == '-' {
				out[i] = append(out[i], at(old, o))
			} else {
				out[i] = append(out[i], at(now, n))
			}
			if l.Sign != '+' {
				o++
			}
			if l.Sign != '-' {
				n++
			}
		}
	}
	return out
}

// lay builds the rows.
func (c *compare) lay() {
	c.rows = nil
	if d := c.diff; d.OldMode != "" && d.NewMode != "" && d.OldMode != d.NewMode {
		c.rows = append(c.rows, row{text: c.area.text(textModes, d.OldMode, d.NewMode)})
	}
	for i, h := range c.diff.Hunks {
		c.rows = append(c.rows, row{text: strings.TrimSpace(fmt.Sprintf("@@ -%d,%d +%d,%d @@ %s", h.OldStart, h.OldLines, h.NewStart, h.NewLines, h.Section))})
		cells := make([]cell, len(h.Lines))
		old, now := h.OldStart, h.NewStart
		for j, l := range h.Lines {
			cells[j] = cell{line: l, colors: c.colors[i][j]}
			if l.Sign != '+' {
				cells[j].old = old
				old++
			}
			if l.Sign != '-' {
				cells[j].now = now
				now++
			}
		}
		c.rows = append(c.rows, rowsOf(cells, c.split)...)
	}
	if c.diff.Cut {
		c.rows = append(c.rows, row{text: c.area.text(textCut)})
	}
}

// rowsOf puts the lines of a hunk below each other, or pairs what went with what came in its place.
func rowsOf(cells []cell, split bool) []row {
	var out []row
	if !split {
		for _, one := range cells {
			out = append(out, row{cells: []cell{one}})
		}
		return out
	}
	for i := 0; i < len(cells); {
		if cells[i].line.Sign == ' ' {
			out = append(out, row{cells: []cell{cells[i], cells[i]}})
			i++
			continue
		}
		gone := i
		for i < len(cells) && cells[i].line.Sign == '-' {
			i++
		}
		came := i
		for i < len(cells) && cells[i].line.Sign == '+' {
			i++
		}
		for n := range max(came-gone, i-came) {
			pair := make([]cell, 2)
			if gone+n < came {
				pair[0] = cells[gone+n]
			}
			if came+n < i {
				pair[1] = cells[came+n]
			}
			out = append(out, row{cells: pair})
		}
	}
	return out
}

func (c *compare) move(n int) { c.top = max(min(c.top+n, len(c.rows)-c.height), 0) }

// compareKeys are the keys the comparison reads.
var compareKeys = []kit.ActionID{tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActFirst, tui.ActLast, tui.ActLeft, tui.ActRight}

func (c *compare) key(keys *kit.Keymap, msg tea.KeyPressMsg) bool {
	for _, id := range compareKeys {
		if keys.Is(msg, id, kit.InputNavigation) {
			c.act(id)
			return true
		}
	}
	return false
}

func (c *compare) act(id kit.ActionID) {
	switch id {
	case tui.ActUp:
		c.move(-1)
	case tui.ActDown:
		c.move(1)
	case tui.ActPageUp:
		c.move(1 - max(c.height, 2))
	case tui.ActPageDown:
		c.move(max(c.height, 2) - 1)
	case tui.ActFirst:
		c.top, c.left = 0, 0
	case tui.ActLast:
		c.move(len(c.rows))
	case tui.ActLeft:
		c.left = max(c.left-sidestep, 0)
	case tui.ActRight:
		c.left += sidestep
	}
}

func (c *compare) hints() []kit.Hint {
	return []kit.Hint{{Action: tui.ActUp, Label: kit.TextKeyUp, Kind: kit.HintNavigation}, {Action: tui.ActDown, Label: kit.TextKeyDown, Kind: kit.HintNavigation}}
}

// draw returns at most height lines of at most width cells.
func (c *compare) draw(styles kit.Styles, width, height int) []string {
	if say := c.say(); say != "" {
		lines := fileinfo.Wrap(say, width)
		for i := range lines {
			lines[i] = styles.Render(kit.StyleHint, lines[i])
		}
		return lines[:min(len(lines), height)]
	}
	if split := width >= splitFrom; !c.fresh || split != c.split {
		c.split, c.fresh = split, true
		c.lay()
	}
	c.height = height
	c.move(0)
	digits := c.digits()
	var out []string
	for _, r := range c.rows[c.top:min(c.top+height, len(c.rows))] {
		switch {
		case len(r.cells) == 0:
			out = append(out, styles.Render(kit.StyleHint, styles.Truncate(kit.Escape(r.text), width)))
		case !c.split:
			numbers := styles.Render(kit.StyleHint, pad(r.cells[0].old, digits)+" "+pad(r.cells[0].now, digits)+" ")
			out = append(out, numbers+c.drawCell(styles, r.cells[0], width-2*digits-2))
		default:
			half := (width - 1) / 2
			left := styles.Render(kit.StyleHint, pad(r.cells[0].old, digits)+" ") + c.drawCell(styles, r.cells[0], half-digits-1)
			right := styles.Render(kit.StyleHint, pad(r.cells[1].now, digits)+" ") + c.drawCell(styles, r.cells[1], width-1-half-digits-1)
			out = append(out, kit.Pad(left, half)+styles.Render(kit.StyleHint, " ")+right)
		}
	}
	return out
}

// say is what stands in place of a comparison.
func (c *compare) say() string {
	d := c.diff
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

// digits is the width of the largest number of a line.
func (c *compare) digits() int {
	most := 0
	for _, h := range c.diff.Hunks {
		most = max(most, h.OldStart+h.OldLines, h.NewStart+h.NewLines)
	}
	return max(len(fmt.Sprint(most)), 2)
}

func pad(n, width int) string {
	if n == 0 {
		return strings.Repeat(" ", width)
	}
	return fmt.Sprintf("%*d", width, n)
}

func (c *compare) drawCell(styles kit.Styles, one cell, width int) string {
	if one.line.Sign == 0 {
		return ""
	}
	sign := " "
	switch one.line.Sign {
	case '-':
		sign = styles.Render(kit.StyleFail, "-")
	case '+':
		sign = styles.Render(kit.StyleOK, "+")
	}
	text := strings.TrimSuffix(one.line.Text, "\r")
	out := sign + viewer.Row(styles, text, one.colors, c.left, max(width-1, 0))
	if one.line.NoBreak && one.line.Sign != ' ' {
		out += styles.Render(kit.StyleHint, " "+c.area.text(textNoBreak))
	}
	return kit.Clip(out, width)
}
