// Package diffview draws the two sides of a comparison line by line, for every kind of tab that compares something.
package diffview

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	// splitFrom is the width from which the two sides stand side by side.
	splitFrom = 100
	// sidestep is how many columns one key moves the text sideways.
	sidestep = 8

	// rowItem and the number of a row name a click on it.
	rowItem = "diff.row "
)

// View shows a diff and moves in it. It asks and changes nothing itself.
type View struct {
	// Text looks up the texts of this package, which Texts returns.
	Text func(kit.TextID, ...any) string
	Diff git.Diff
	// At is the row under the mark, and Picked are the lines marked with a star.
	At     int
	Picked git.Pick
	// Needle, where not nil, is what a search looks for. Its matches show.
	Needle *excerpt.Needle

	colors [][][]kit.TextSpan
	// rows are the lines on the screen for a width, with the sides beside each other where split is set.
	rows  []row
	split bool
	fresh bool

	top, left, height int
	// room is how wide the text of a cell was drawn last.
	room int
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

// Set takes another diff with the colours from Colors.
func (v *View) Set(d git.Diff, colors [][][]kit.TextSpan) {
	v.Diff, v.colors, v.fresh = d, colors, true
	// A key may come before the next drawing, and the rows name lines of the diff.
	v.lay()
	v.At = min(v.At, max(len(v.rows)-1, 0))
}

// Renew builds the rows again with the next drawing, such as in another language.
func (v *View) Renew() { v.fresh = false }

// Hunk is the number of the hunk of a row, or -1 outside of one. places are its lines, none for the head of the hunk.
func (v *View) Hunk(at int) (hunk int, places [][2]int) {
	if at < 0 || at >= len(v.rows) {
		return -1, nil
	}
	for _, one := range v.rows[at].cells {
		if one.line.Sign != 0 {
			places = append(places, one.place)
		}
	}
	return v.rows[at].hunk, places
}

// Colors are the syntax colours of every line of d, as the name of the file would show it. Each side of a hunk is
// coloured for itself.
func Colors(name string, d git.Diff) [][][]kit.TextSpan {
	out := make([][][]kit.TextSpan, len(d.Hunks))
	for i, h := range d.Hunks {
		side := func(without byte) [][]kit.TextSpan {
			var text strings.Builder
			for _, l := range h.Lines {
				if l.Sign != without {
					text.WriteString(l.Text + "\n")
				}
			}
			return viewer.Colors(name, text.String())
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
func (v *View) lay() {
	v.rows = nil
	if d := v.Diff; d.OldMode != "" && d.NewMode != "" && d.OldMode != d.NewMode {
		v.rows = append(v.rows, row{text: v.Text(textModes, d.OldMode, d.NewMode), hunk: -1})
	}
	for i, h := range v.Diff.Hunks {
		v.rows = append(v.rows, row{text: strings.TrimSpace(fmt.Sprintf("@@ -%d,%d +%d,%d @@ %s", h.OldStart, h.OldLines, h.NewStart, h.NewLines, h.Section)), hunk: i})
		cells := make([]cell, len(h.Lines))
		old, now := h.OldStart, h.NewStart
		for j, l := range h.Lines {
			cells[j] = cell{place: [2]int{i, j}, line: l, colors: v.colors[i][j]}
			if l.Sign != '+' {
				cells[j].old = old
				old++
			}
			if l.Sign != '-' {
				cells[j].now = now
				now++
			}
		}
		for _, r := range rowsOf(cells, v.split) {
			r.hunk = i
			v.rows = append(v.rows, r)
		}
	}
	if v.Diff.Cut {
		v.rows = append(v.rows, row{text: v.Text(textCut), hunk: -1})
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

// Scroll moves the screen, and Step the mark with the screen behind it.
func (v *View) Scroll(n int) { v.top = max(min(v.top+n, len(v.rows)-v.height), 0) }

func (v *View) Step(n int) {
	v.At = max(min(v.At+n, len(v.rows)-1), 0)
	if v.At < v.top {
		v.top = v.At
	}
	v.top = max(v.top, v.At-v.height+1)
}

// moves are the keys the view reads.
var moves = []kit.ActionID{tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActFirst, tui.ActLast, tui.ActLeft, tui.ActRight}

// Key moves in the view where msg does that, and Act does what a key would.
func (v *View) Key(keys *kit.Keymap, msg tea.KeyPressMsg) bool {
	for _, id := range moves {
		if keys.Is(msg, id, kit.InputNavigation) {
			v.Act(id)
			return true
		}
	}
	return false
}

func (v *View) Act(id kit.ActionID) {
	switch id {
	case tui.ActUp:
		v.Step(-1)
	case tui.ActDown:
		v.Step(1)
	case tui.ActPageUp:
		v.Step(1 - max(v.height, 2))
	case tui.ActPageDown:
		v.Step(max(v.height, 2) - 1)
	case tui.ActFirst:
		v.left = 0
		v.Step(-len(v.rows))
	case tui.ActLast:
		v.Step(len(v.rows))
	case tui.ActLeft:
		v.left = max(v.left-sidestep, 0)
	case tui.ActRight:
		v.left += sidestep
	}
}

// Row is the number of the row a click on item is for.
func (v *View) Row(item string) (int, bool) {
	n, ok := strings.CutPrefix(item, rowItem)
	at, err := strconv.Atoi(n)
	return at, ok && err == nil && at < len(v.rows)
}

// IsRow reports whether item belongs to a comparison.
func IsRow(item string) bool { return strings.HasPrefix(item, rowItem) }

// Draw returns at most height lines of at most width cells, and a target for each row. The mark shows with focused.
func (v *View) Draw(styles kit.Styles, width, height int, focused bool) ([]string, []kit.Target) {
	if split := width >= splitFrom; !v.fresh || split != v.split {
		v.split, v.fresh = split, true
		v.lay()
	}
	v.height = height
	v.Scroll(0)
	v.At = min(v.At, max(len(v.rows)-1, 0))
	var out []string
	var targets []kit.Target
	for i := v.top; i < min(v.top+height, len(v.rows)); i++ {
		mark := " "
		if focused && i == v.At {
			mark = styles.Render(kit.StyleActive, ">")
		}
		targets = append(targets, kit.Target{Rect: kit.Rect{Y: len(out), Width: width, Height: 1}, Zone: kit.ZoneRows, Item: rowItem + strconv.Itoa(i)})
		out = append(out, mark+v.drawRow(styles, v.rows[i], width-1))
	}
	return out, targets
}

func (v *View) drawRow(styles kit.Styles, r row, width int) string {
	digits := v.digits()
	switch {
	case len(r.cells) == 0:
		return styles.Render(kit.StyleHint, styles.Truncate(kit.Escape(r.text), width))
	case !v.split:
		numbers := styles.Render(kit.StyleHint, pad(r.cells[0].old, digits)+" "+pad(r.cells[0].now, digits)+" ")
		return numbers + v.drawCell(styles, r.cells[0], width-2*digits-2)
	}
	half := (width - 1) / 2
	left := styles.Render(kit.StyleHint, pad(r.cells[0].old, digits)+" ") + v.drawCell(styles, r.cells[0], half-digits-1)
	right := styles.Render(kit.StyleHint, pad(r.cells[1].now, digits)+" ") + v.drawCell(styles, r.cells[1], width-1-half-digits-1)
	return kit.Pad(left, half) + " " + right
}

// digits is the width of the largest number of a line.
func (v *View) digits() int {
	most := 0
	for _, h := range v.Diff.Hunks {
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

func (v *View) drawCell(styles kit.Styles, one cell, width int) string {
	if one.line.Sign == 0 {
		return ""
	}
	sign := "  "
	mark := " "
	if v.Picked[one.place] {
		mark = styles.Render(kit.StyleSelectionMark, "*")
	}
	switch one.line.Sign {
	case '-':
		sign = mark + styles.Render(kit.StyleFail, "-")
	case '+':
		sign = mark + styles.Render(kit.StyleOK, "+")
	}
	text := strings.TrimSuffix(one.line.Text, "\r")
	v.room = max(width-2, 0)
	out := sign + viewer.RowWith(styles, text, one.colors, v.Needle.All([]byte(text)), v.left, v.room)
	if one.line.NoBreak && one.line.Sign != ' ' {
		out += styles.Render(kit.StyleHint, " "+v.Text(textNoBreak))
	}
	return kit.Clip(out, width)
}
