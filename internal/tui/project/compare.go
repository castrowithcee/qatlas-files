package project

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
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

	// rowItem and the number of a row name a click on it.
	rowItem = "project.row "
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
	// at is the row under the mark, and picked are the lines chosen to be staged or taken back.
	at     int
	picked git.Pick
	// moving says that git changes the index for this comparison.
	moving bool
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
	// hunk is the number of the hunk, or -1 outside of one.
	hunk int
}

type cell struct {
	// old and now are the numbers of the line on the two sides, 0 for none.
	old, now int
	// place is the number of the hunk and that of the line in it.
	place  [2]int
	line   git.Line
	colors []kit.TextSpan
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
		var d git.Diff
		var err error
		if s.commit != "" {
			d, err = git.CompareCommit(ctx, files, s.root, s.commit, s.parent, s.change)
		} else {
			d, err = git.Compare(ctx, files, s.root, s.change, s.staged)
		}
		return compared{asked: asked, diff: d, colors: colorsOf(s.change, d), err: err}
	}
}

func (c *compare) take(msg compared) {
	if msg.asked != c.asked || c.stop == nil {
		return
	}
	c.stop()
	if !reflect.DeepEqual(c.diff, msg.diff) {
		c.picked = nil // it names lines of the old one
	}
	c.stop, c.known, c.fresh = nil, true, true
	c.diff, c.colors, c.err = msg.diff, msg.colors, msg.err
	// A key may come before the next drawing, and the rows name lines of the diff.
	c.lay()
	c.at = min(c.at, max(len(c.rows)-1, 0))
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
		c.rows = append(c.rows, row{text: c.area.text(textModes, d.OldMode, d.NewMode), hunk: -1})
	}
	for i, h := range c.diff.Hunks {
		c.rows = append(c.rows, row{text: strings.TrimSpace(fmt.Sprintf("@@ -%d,%d +%d,%d @@ %s", h.OldStart, h.OldLines, h.NewStart, h.NewLines, h.Section)), hunk: i})
		cells := make([]cell, len(h.Lines))
		old, now := h.OldStart, h.NewStart
		for j, l := range h.Lines {
			cells[j] = cell{place: [2]int{i, j}, line: l, colors: c.colors[i][j]}
			if l.Sign != '+' {
				cells[j].old = old
				old++
			}
			if l.Sign != '-' {
				cells[j].now = now
				now++
			}
		}
		for _, r := range rowsOf(cells, c.split) {
			r.hunk = i
			c.rows = append(c.rows, r)
		}
	}
	if c.diff.Cut {
		c.rows = append(c.rows, row{text: c.area.text(textCut), hunk: -1})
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

// scroll moves the screen, and step the mark with the screen behind it.
func (c *compare) scroll(n int) { c.top = max(min(c.top+n, len(c.rows)-c.height), 0) }

func (c *compare) step(n int) {
	c.at = max(min(c.at+n, len(c.rows)-1), 0)
	if c.at < c.top {
		c.top = c.at
	}
	c.top = max(c.top, c.at-c.height+1)
}

// compareKeys are the keys the comparison reads.
var compareKeys = []kit.ActionID{tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActFirst, tui.ActLast, tui.ActLeft, tui.ActRight, tui.ActToggle}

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
		c.step(-1)
	case tui.ActDown:
		c.step(1)
	case tui.ActPageUp:
		c.step(1 - max(c.height, 2))
	case tui.ActPageDown:
		c.step(max(c.height, 2) - 1)
	case tui.ActFirst:
		c.left = 0
		c.step(-len(c.rows))
	case tui.ActLast:
		c.step(len(c.rows))
	case tui.ActLeft:
		c.left = max(c.left-sidestep, 0)
	case tui.ActRight:
		c.left += sidestep
	case tui.ActToggle:
		c.toggle(c.at)
	}
}

func (c *compare) hints() []kit.Hint {
	out := []kit.Hint{{Action: tui.ActUp, Label: kit.TextKeyUp, Kind: kit.HintNavigation}, {Action: tui.ActDown, Label: kit.TextKeyDown, Kind: kit.HintNavigation}}
	if c.shown.commit == "" {
		out = append(out, kit.Hint{Action: tui.ActToggle, Label: textPick, Priority: 1})
	}
	return out
}

// draw returns at most height lines of at most width cells, and a target for each row. The mark shows with focused.
func (c *compare) draw(styles kit.Styles, width, height int, focused bool) ([]string, []kit.Target) {
	if say := c.say(); say != "" {
		lines := fileinfo.Wrap(say, width)
		for i := range lines {
			lines[i] = styles.Render(kit.StyleHint, lines[i])
		}
		return lines[:min(len(lines), height)], nil
	}
	if split := width >= splitFrom; !c.fresh || split != c.split {
		c.split, c.fresh = split, true
		c.lay()
	}
	c.height = height
	c.scroll(0)
	c.at = min(c.at, max(len(c.rows)-1, 0))
	var out []string
	var targets []kit.Target
	for i := c.top; i < min(c.top+height, len(c.rows)); i++ {
		mark := " "
		if focused && i == c.at {
			mark = styles.Render(kit.StyleActive, ">")
		}
		targets = append(targets, kit.Target{Rect: kit.Rect{Y: len(out), Width: width, Height: 1}, Zone: kit.ZoneRows, Item: rowItem + strconv.Itoa(i)})
		out = append(out, mark+c.drawRow(styles, c.rows[i], width-1))
	}
	return out, targets
}

func (c *compare) drawRow(styles kit.Styles, r row, width int) string {
	digits := c.digits()
	switch {
	case len(r.cells) == 0:
		return styles.Render(kit.StyleHint, styles.Truncate(kit.Escape(r.text), width))
	case !c.split:
		numbers := styles.Render(kit.StyleHint, pad(r.cells[0].old, digits)+" "+pad(r.cells[0].now, digits)+" ")
		return numbers + c.drawCell(styles, r.cells[0], width-2*digits-2)
	}
	half := (width - 1) / 2
	left := styles.Render(kit.StyleHint, pad(r.cells[0].old, digits)+" ") + c.drawCell(styles, r.cells[0], half-digits-1)
	right := styles.Render(kit.StyleHint, pad(r.cells[1].now, digits)+" ") + c.drawCell(styles, r.cells[1], width-1-half-digits-1)
	return kit.Pad(left, half) + " " + right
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
	sign := "  "
	mark := " "
	if c.picked[one.place] {
		mark = styles.Render(kit.StyleSelectionMark, "*")
	}
	switch one.line.Sign {
	case '-':
		sign = mark + styles.Render(kit.StyleFail, "-")
	case '+':
		sign = mark + styles.Render(kit.StyleOK, "+")
	}
	text := strings.TrimSuffix(one.line.Text, "\r")
	out := sign + viewer.Row(styles, text, one.colors, c.left, max(width-2, 0))
	if one.line.NoBreak && one.line.Sign != ' ' {
		out += styles.Render(kit.StyleHint, " "+c.area.text(textNoBreak))
	}
	return kit.Clip(out, width)
}
