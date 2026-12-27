package search

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/grep"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// row is one result. Path is relative to the root of the search.
type row struct {
	path string
	dir  bool
	// text is what shows, and marks are the bytes of it that match.
	text  string
	marks [][2]int
	// match is the line of a file that text is from, nil for an entry.
	match *grep.Match
}

// item names the row by what was found, never by its place, which changes while others come.
func (r row) item() string {
	if r.match == nil {
		return "entry " + r.path
	}
	return fmt.Sprintf("match %d %d %s", r.match.Line, r.match.Start, r.path)
}

// results is the list of what was found.
type results struct {
	rows []row
	// mark is the marked row, -1 while lost, the path of the one the person marked, is not among the rows, and top is the
	// first one on the screen.
	mark, top int
	lost      string
	// chosen says that the person moved the mark, which then stays on its result while others come.
	chosen bool
	height int
}

// set shows other rows.
func (l *results) set(rows []row) {
	was, ok := l.marked()
	if l.lost != "" {
		was.path, ok = l.lost, true
	}
	l.rows, l.lost = rows, ""
	if !ok || !l.chosen {
		l.mark, l.top, l.chosen = 0, 0, false
		return
	}
	l.mark = slices.IndexFunc(rows, func(r row) bool { return r.path == was.path })
	if l.mark < 0 {
		l.lost = was.path
	}
	l.follow()
}

func (l *results) marked() (row, bool) {
	if l.mark < 0 || l.mark >= len(l.rows) {
		return row{}, false
	}
	return l.rows[l.mark], true
}

func (l *results) move(by int) {
	l.mark = min(max(l.mark+by, 0), max(len(l.rows)-1, 0))
	l.chosen, l.lost = true, ""
	l.follow()
}

// act moves the mark as the key of id does.
func (l *results) act(id kit.ActionID) {
	page := max(l.height-1, 1)
	by, ok := map[kit.ActionID]int{tui.ActUp: -1, tui.ActDown: 1, tui.ActPageUp: -page, tui.ActPageDown: page,
		tui.ActFirst: -len(l.rows), tui.ActLast: len(l.rows)}[id]
	if ok {
		l.move(by)
	}
}

// follow keeps the mark on the screen.
func (l *results) follow() {
	l.top = max(min(l.top, l.mark), l.mark-max(l.height, 1)+1)
}

func (l *results) draw(styles kit.Styles, width, height int) ([]string, []kit.Target) {
	l.height = height
	l.follow()
	l.top = max(min(l.top, len(l.rows)-height), 0)
	var lines []string
	targets := []kit.Target{{Rect: kit.Rect{Width: width, Height: height}, Zone: kit.ZoneRows}}
	for i := l.top; i < min(len(l.rows), l.top+height); i++ {
		targets = append(targets, kit.Target{Rect: kit.Rect{Y: len(lines), Width: width, Height: 1}, Zone: kit.ZoneRows, Item: l.rows[i].item(),
			Menu: true, MenuHold: true})
		lines = append(lines, styles.Row(l.rows[i].draw(styles, max(width-2, 0)), width, i == l.mark))
	}
	return lines, targets
}

// clicked is the row a click hit.
func (l *results) clicked(r kit.MouseResult) (int, bool) {
	i := slices.IndexFunc(l.rows, func(row row) bool { return row.item() == r.Item })
	return i, i >= 0
}

// pointAt is tui.EntryPointer.PointAt for a search below root.
func (l *results) pointAt(r kit.MouseResult, root fsys.Location) (tui.Pointed, bool) {
	i, ok := l.clicked(r)
	if !ok || !r.Menu {
		return tui.Pointed{}, false
	}
	l.move(i - l.mark)
	return tui.Pointed{ID: fmt.Sprintf("%q %q %s", root.Host, root.Path, r.Item)}, true
}

// cell is a character of a row.
type cell struct {
	text   string
	marked bool
	width  int
}

// cells are the characters of the row and their width.
func (r row) cells() (cells []cell, total int) {
	next := 0
	for at, c := range r.text {
		for next < len(r.marks) && at >= r.marks[next][1] {
			next++
		}
		text := string(c)
		if c == unicode.ReplacementChar || !unicode.IsPrint(c) {
			text = kit.Escape(text)
		}
		one := cell{text, next < len(r.marks) && at >= r.marks[next][0], ansi.StringWidth(text)}
		cells = append(cells, one)
		total += one.width
	}
	return cells, total
}

// draw writes the row in at most width cells. A long path loses its beginning, since the name stands at its end.
func (r row) draw(styles kit.Styles, width int) string {
	if r.match != nil {
		return r.drawMatch(styles, width)
	}
	cells, total := r.cells()
	var b strings.Builder
	if total > width {
		for len(cells) > 0 && total > width-1 {
			total -= cells[0].width
			cells = cells[1:]
		}
		b.WriteString(styles.Render(kit.StyleHint, styles.Glyph(kit.GlyphEllipsis)))
	}
	b.WriteString(paint(styles, cells))
	return b.String()
}

// drawMatch writes the number of the line and the line from its beginning, or from close to the first mark where that
// would not show.
func (r row) drawMatch(styles kit.Styles, width int) string {
	number := fmt.Sprintf("%6d ", r.match.Line)
	width = max(width-len(number), 0)
	cells, total := r.cells()
	cut := r.match.Skipped
	if first := slices.IndexFunc(cells, func(c cell) bool { return c.marked }); first >= 0 && total > width {
		at := 0
		for _, c := range cells[:first+1] {
			at += c.width
		}
		for at > max(width*2/3, 1) && first > 0 {
			at -= cells[0].width
			cells, first, cut = cells[1:], first-1, true
		}
	}
	text := paint(styles, cells)
	if cut {
		text = styles.Render(kit.StyleHint, styles.Glyph(kit.GlyphEllipsis)) + text
	}
	return styles.Render(kit.StyleHint, number) + styles.Truncate(text, width)
}

// paint writes cells and gives the marked ones a colour of their own.
func paint(styles kit.Styles, cells []cell) string {
	var b strings.Builder
	for i := 0; i < len(cells); {
		part, marked := "", cells[i].marked
		for ; i < len(cells) && cells[i].marked == marked; i++ {
			part += cells[i].text
		}
		if marked {
			part = styles.Render(kit.StyleActive, part)
		}
		b.WriteString(part)
	}
	return b.String()
}
