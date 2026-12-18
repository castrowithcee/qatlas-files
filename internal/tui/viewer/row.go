package viewer

import (
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
)

// Colors are the syntax colours of text by line, as the file name would show it.
func Colors(name, text string) [][]kit.TextSpan { return colors.Highlight(name, text) }

// Row draws one line of a file from the column left on in at most room cells. Nothing of it reaches the terminal
// unescaped.
func Row(styles kit.Styles, text string, colors []kit.TextSpan, left, room int) string {
	return RowWith(styles, text, colors, nil, left, room)
}

// RowWith is Row with matches of a search, from left to right, which show above the colours.
func RowWith(styles kit.Styles, text string, colors []kit.TextSpan, matches []excerpt.Span, left, room int) string {
	paint, run := painter{colors: colors, matches: matches}, segments{styles: styles}
	layout([]byte(text), 0, func(c cell) bool {
		switch col := c.col - left; {
		case col >= room:
			return false
		case col+c.width <= 0:
			return true
		case col < 0 || col+c.width > room:
			// An edge of the screen parts it.
			c.shown = strings.Repeat(" ", min(col+c.width, room)-max(col, 0))
		}
		run.add(paint.style(c.at, 0), c.shown)
		return true
	})
	return run.end()
}
