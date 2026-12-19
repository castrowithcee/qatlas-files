package project

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	// blameRow and the number of a line name a click on it.
	blameRow = "blame.row "
	// blameAuthor is how wide the name of the author is, and blameDate the width of a date.
	blameAuthor = 12
	blameDate   = 10
	// The widths from which a line shows the author, and the date.
	blameAuthorFrom = 80
	blameDateFrom   = 50
)

// blameCols says which details of the commit a line of the width has room for.
type blameCols struct {
	author, date bool
	// width is that of the details, and digits that of the number of a line.
	width, digits int
}

func (t *blameTab) cols(width int, v *blameView) blameCols {
	c := blameCols{width: shortID, digits: max(len(strconv.Itoa(len(v.lines))), 2)}
	if width >= blameDateFrom {
		c.date, c.width = true, c.width+1+blameDate
	}
	if width >= blameAuthorFrom {
		c.author, c.width = true, c.width+1+blameAuthor
	}
	return c
}

// reason says why there is nothing to show, in one line.
func (t *blameTab) reason(err error) string {
	for _, known := range []struct {
		kind error
		text kit.TextID
	}{{errBlameNotFile, textBlameNotFile}, {errBlameNoRepo, textBlameNoRepo}, {errBlameBinary, textBlameBinary}, {errBlameEmpty, textBlameEmpty},
		{git.ErrNotTracked, textBlameNotTracked}, {git.ErrNoCommits, textBlameNoCommits}} {
		if errors.Is(err, known.kind) {
			return t.text(known.text)
		}
	}
	return t.area.reason(err)
}

// status is the line below the name of the file.
func (t *blameTab) status(v *blameView) string {
	var parts []string
	switch v.phase {
	case blameReading:
		parts = append(parts, t.text(textBlameReading))
	case blameLoading:
		parts = append(parts, t.text(textBlameLoading))
	case blameStopped:
		parts = append(parts, t.text(textBlameStopped))
	}
	if v.cut && len(v.lines) > 0 {
		parts = append(parts, t.text(textBlameCut, len(v.lines)))
	}
	if v.shallow {
		parts = append(parts, t.text(textBlameShallow))
	}
	return strings.Join(parts, " ")
}

// head is the name of the file with its version, and the status.
func (t *blameTab) head(r tui.Room, v *blameView) []string {
	version := t.text(textBlameTree)
	if v.rev != "" {
		version = t.text(textBlameAt, v.rev[:min(len(v.rev), shortID)])
	}
	name := v.name
	if name == "" {
		name = t.at.Path
	}
	line := func(style kit.TextStyle, say string) string {
		return " " + r.Styles.Render(style, r.Styles.Truncate(kit.Escape(say), max(r.Width-2, 0)))
	}
	return []string{line(kit.StyleTitle, name+"  "+version), line(kit.StyleHint, t.status(v))}
}

// Draw implements tui.Tab.
func (t *blameTab) Draw(r tui.Room) (string, []kit.Target) {
	v := t.view()
	head := t.head(r, v)
	t.height = max(r.Height-len(head), 1)
	if len(v.lines) == 0 || v.phase == blameFailed {
		say := t.text(textBlameReading)
		switch {
		case v.err != nil:
			say = t.reason(v.err)
		case v.phase == blameStopped:
			say = t.text(textBlameStopped)
		}
		out := head
		for _, one := range fileinfo.Wrap(say, r.Width-2) {
			out = append(out, " "+one)
		}
		return strings.Join(out, "\n"), nil
	}
	rows, targets := t.rows(r.Styles, v, r.Width, t.height)
	return strings.Join(append(head, rows...), "\n"), kit.OffsetTargets(targets, 0, len(head))
}

// rows draws the lines from the first one on the screen.
func (t *blameTab) rows(styles kit.Styles, v *blameView, width, height int) ([]string, []kit.Target) {
	c := t.cols(width, v)
	room := max(width-1-c.width-1-c.digits-1, 0)
	v.top = max(min(v.top, len(v.lines)-height), 0)
	var out []string
	var targets []kit.Target
	for i := v.top; i < min(v.top+height, len(v.lines)); i++ {
		mark := " "
		if i == v.at {
			mark = styles.Render(kit.StyleActive, ">")
		}
		var colors []kit.TextSpan
		if i < len(v.colors) {
			colors = v.colors[i]
		}
		number := styles.Render(kit.StyleHint, fmt.Sprintf("%*d", c.digits, i+1))
		text := viewer.RowWith(styles, v.lines[i], colors, t.needle.All([]byte(v.lines[i])), v.left, room)
		// A commit shows with its first line, and again at the top of the screen.
		var info *git.BlameCommit
		if i < len(v.info) && (i == v.top || v.info[i] != v.info[i-1]) {
			info = v.info[i]
		}
		targets = append(targets, kit.Target{Rect: kit.Rect{Y: len(out), Width: width, Height: 1}, Zone: kit.ZoneRows, Item: blameRow + strconv.Itoa(i)})
		out = append(out, mark+t.details(styles, info, c)+" "+number+" "+text)
	}
	return out, targets
}

// details are the id, the author and the date of a commit, or blanks, in the width of c.
func (t *blameTab) details(styles kit.Styles, c *git.BlameCommit, cols blameCols) string {
	switch {
	case c == nil:
		return strings.Repeat(" ", cols.width)
	case c.Uncommitted():
		return kit.Pad(styles.Render(kit.StyleWarn, styles.Truncate(kit.Escape(t.text(textBlameNotCommitted)), cols.width)), cols.width)
	}
	out := styles.Render(kit.StyleSyntaxType, c.ID[:min(len(c.ID), shortID)])
	if cols.author {
		out += " " + kit.Pad(styles.Truncate(kit.Escape(c.Author), blameAuthor), blameAuthor)
	}
	if cols.date {
		out += " " + styles.Render(kit.StyleHint, c.When.Local().Format("2006-01-02"))
	}
	return out
}

// matchAt reports whether line i holds a match of the search.
func (t *blameTab) matchAt(v *blameView, i int) bool {
	return len(t.needle.All([]byte(v.lines[i]))) > 0
}

// column is where the first match of line i begins, in cells.
func (t *blameTab) column(v *blameView, i int) int {
	all := t.needle.All([]byte(v.lines[i]))
	if len(all) == 0 {
		return 0
	}
	return len([]rune(kit.Escape(v.lines[i][:all[0].Start])))
}
