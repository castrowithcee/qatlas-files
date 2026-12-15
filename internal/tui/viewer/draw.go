package viewer

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
)

const tabWidth = 4

// cell is a character as the screen shows it.
type cell struct {
	// at and size are its bytes in the line.
	at, size int
	// shown takes width columns from col on in a row of the wrapped line.
	shown           string
	row, col, width int
}

// layout visits the characters of a line until visit returns false, wrapped at width, or in one row for 0. Nothing
// a file holds reaches the terminal unescaped.
func layout(line []byte, width int, visit func(cell) bool) {
	c := cell{}
	for c.at < len(line) {
		c.shown, c.size, c.width = character(line[c.at:], c.col)
		if width > 0 && c.col > 0 && c.col+c.width > width {
			c.row, c.col = c.row+1, 0
		}
		if !visit(c) {
			return
		}
		c.at += c.size
		c.col += c.width
	}
}

const ascii = " !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstuvwxyz{|}~"

// character is the first one of text, which a tab at the column col makes wider.
func character(text []byte, col int) (shown string, size, width int) {
	switch b := text[0]; {
	case b >= ' ' && b <= '~':
		return ascii[b-' ' : b-' '+1], 1, 1
	case b == '\t':
		width = tabWidth - col%tabWidth
		return "    "[:width], 1, width
	}
	r, size := utf8.DecodeRune(text)
	if r == utf8.RuneError && size == 1 {
		return fmt.Sprintf(`\x%02x`, text[0]), 1, 4
	}
	shown = kit.Escape(string(r))
	return shown, size, ansi.StringWidth(shown)
}

func (p *pager) draw(styles kit.Styles) []string {
	if p.hex {
		return p.drawHex(styles)
	}
	out := make([]string, 0, p.height)
	if len(p.ex.Lines) == 0 {
		return out
	}
	gutter := p.gutter()
	at := p.here()
	for len(out) < p.height && at.line < len(p.ex.Lines) {
		for _, text := range p.drawLine(styles, at, p.height-len(out)) {
			number := ""
			if gutter > 0 {
				if n := p.ex.Number(p.ex.Lines[at.line]); n > 0 && at.part == 0 {
					number = strconv.FormatInt(n, 10)
				}
				number = styles.Render(kit.StyleHint, fmt.Sprintf("%*s  ", gutter-2, number))
			}
			out = append(out, number+text)
			at.part++
		}
		at = row{at.line + 1, 0}
	}
	return out
}

// drawLine draws at most rows rows of a line from a part of it on.
func (p *pager) drawLine(styles kit.Styles, at row, rows int) []string {
	line, text, room, width := p.ex.Lines[at.line], p.text(at.line), p.room(), 0
	if p.wrap {
		width = room
	}
	start := p.ex.Start + int64(line.Start)
	paint := p.painter(text, start)
	if int(line.Row) < len(p.colors) {
		paint.colors = p.colors[line.Row]
	}
	out := []string{}
	run := segments{styles: styles}
	part := at.part
	layout(text, width, func(c cell) bool {
		if c.row > part {
			out = append(out, run.end())
			part = c.row
		}
		col := c.col
		if !p.wrap {
			col -= p.left
		}
		switch {
		case len(out) == rows || col >= room:
			return false
		case c.row < part || col+c.width <= 0:
			return true
		case col < 0 || col+c.width > room:
			// An edge of the screen parts it.
			c.shown = strings.Repeat(" ", min(col+c.width, room)-max(col, 0))
		}
		run.add(paint.style(c.at, int(line.Col)), c.shown)
		return true
	})
	if len(out) < rows {
		out = append(out, run.end())
	}
	return out
}

// painter finds the style of the characters of a line from left to right.
type painter struct {
	colors  []kit.TextSpan
	matches []excerpt.Span
	current excerpt.Span
}

// style is that of the byte at of a piece that begins col bytes into its line.
func (p *painter) style(at, col int) kit.TextStyle {
	for len(p.matches) > 0 && p.matches[0].End <= int64(at) {
		p.matches = p.matches[1:]
	}
	if len(p.matches) > 0 && p.matches[0].Start <= int64(at) {
		if p.matches[0] == p.current {
			return kit.StyleActiveRow
		}
		return kit.StyleActive
	}
	for len(p.colors) > 0 && p.colors[0].End <= at+col {
		p.colors = p.colors[1:]
	}
	if len(p.colors) > 0 && p.colors[0].Start <= at+col {
		return syntax[p.colors[0].Role]
	}
	return kit.StyleText
}

var syntax = map[kit.TextRole]kit.TextStyle{
	kit.TextRoleKey: kit.StyleSyntaxKey, kit.TextRoleString: kit.StyleSyntaxString, kit.TextRoleNumber: kit.StyleSyntaxNumber,
	kit.TextRoleComment: kit.StyleSyntaxComment, kit.TextRoleKeyword: kit.StyleSyntaxKeyword, kit.TextRoleType: kit.StyleSyntaxType,
	kit.TextRoleFunction: kit.StyleSyntaxFunction,
}

// segments joins neighbours of one style, so that a row holds few escape sequences.
type segments struct {
	styles   kit.Styles
	style    kit.TextStyle
	out, run strings.Builder
}

func (s *segments) add(style kit.TextStyle, text string) {
	if style != s.style {
		s.flush()
		s.style = style
	}
	s.run.WriteString(text)
}

func (s *segments) flush() {
	if s.run.Len() > 0 {
		s.out.WriteString(s.styles.Render(s.style, s.run.String()))
		s.run.Reset()
	}
}

// end returns the row and begins the next one.
func (s *segments) end() string {
	s.flush()
	out := s.out.String()
	s.out.Reset()
	return out
}

// hexWidth is the width of a row with n bytes: the address, the bytes in groups of eight and the characters.
func hexWidth(n int64, address int) int { return address + 1 + int(3*n+(n+7)/8) + 1 + int(n) }

func (p *pager) drawHex(styles kit.Styles) []string {
	per, address := p.perRow(), p.addressWidth()
	var out []string
	for at := p.top; at < p.ex.End() && len(out) < p.height; at += per {
		data := p.ex.Data[at-p.ex.Start : min(at+per, p.ex.End())-p.ex.Start]
		// A match may begin in a row above and end in one below.
		reach := int64(p.needle.Reach())
		from, to := max(at-p.ex.Start-reach, 0), min(at+per-p.ex.Start+reach, int64(len(p.ex.Data)))
		begin := p.ex.Start + from
		paint := p.painter(p.ex.Data[from:to], begin)
		bytes, chars := segments{styles: styles}, segments{styles: styles}
		for i, b := range data {
			style := paint.style(int(at-begin)+i, 0)
			if i%8 == 0 {
				bytes.add(kit.StyleText, " ")
			}
			bytes.add(style, fmt.Sprintf("%02x", b))
			bytes.add(kit.StyleText, " ")
			shown := "."
			if b >= ' ' && b <= '~' {
				shown = string(rune(b))
			} else if style == kit.StyleText {
				style = kit.StyleHint
			}
			chars.add(style, shown)
		}
		line := styles.Render(kit.StyleHint, fmt.Sprintf("%0*x", address, at)) + " " + bytes.end()
		out = append(out, kit.Pad(line, hexWidth(per, address)-int(per))+chars.end())
	}
	return out
}

// painter is for data that begins at start in the file. A match that came from elsewhere shows without a needle.
func (p *pager) painter(data []byte, start int64) painter {
	out := painter{matches: p.needle.All(data), current: excerpt.Span{Start: p.match.Start - start, End: p.match.End - start}}
	if p.needle == nil && p.match.End > p.match.Start && out.current.End > 0 && out.current.Start < int64(len(data)) {
		out.matches = []excerpt.Span{out.current}
	}
	return out
}
