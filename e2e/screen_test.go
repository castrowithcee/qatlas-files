package e2e

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// screen is what a terminal shows of the output of a program. A program writes only the cells that change, so a text
// on the screen need not come in one piece.
type screen struct {
	columns, rows int
	cells         [][]string // "" behind a character that takes two cells
	x, y          int
	savedX        int
	savedY        int
	top, bottom   int // the first line that scrolls, and the one after the last
	noWrap        bool
	last          string // for repeating it
	parser        *ansi.Parser
	// read is how much of the output it has taken.
	read   int
	toasts []toast
	// The card that shows now, and how much of its bar is left. Only a toast whose bar has begun to shrink is settled:
	// until then the card may still hold parts of the one before it.
	card    string
	fill    int
	settled bool
}

// toast is one that has come up, with everything its card has said. end is where the output that drew it ends.
type toast struct {
	texts []string
	end   int
}

func (t toast) says(text string) bool {
	return slices.ContainsFunc(t.texts, func(said string) bool { return strings.Contains(said, text) })
}

func (t toast) String() string { return t.texts[len(t.texts)-1] }

func newScreen(columns, rows int) *screen {
	s := &screen{columns: columns, rows: rows, bottom: rows, settled: true, parser: ansi.NewParser()}
	s.cells = s.blank(rows)
	return s
}

func (s *screen) blank(rows int) [][]string {
	out := make([][]string, rows)
	for y := range out {
		out[y] = slices.Repeat([]string{" "}, s.columns)
	}
	return out
}

// take reads what output has beyond what it knows. A sequence or character that is not complete waits for the rest.
func (s *screen) take(output string) {
	for s.read < len(output) {
		rest := output[s.read:]
		seq, width, n, state := ansi.DecodeSequence(rest, ansi.NormalState, s.parser)
		if state != ansi.NormalState || n == 0 || !utf8.FullRuneInString(rest) {
			return
		}
		s.read += n
		if width > 0 {
			s.print(seq, width)
		} else {
			s.control(seq)
		}
		s.watchToast()
	}
}

func (s *screen) print(char string, width int) {
	if s.x+width > s.columns {
		if s.noWrap {
			s.x = s.columns - width
		} else {
			s.x = 0
			s.lineFeed()
		}
	}
	row := s.cells[s.y]
	row[s.x] = char
	for i := 1; i < width; i++ {
		row[s.x+i] = ""
	}
	s.x += width
	s.last = char
}

func (s *screen) control(seq string) {
	switch seq {
	case "\r":
		s.x = 0
	case "\n":
		s.lineFeed()
	case "\b":
		s.move('D', 1)
	case "\t":
		s.tab(1)
	case "\x1bM":
		if s.y == s.top {
			s.insert(s.top, 1)
		} else {
			s.y = max(s.y-1, 0)
		}
	case "\x1b7":
		s.savedX, s.savedY = s.x, s.y
	case "\x1b8":
		s.x, s.y = s.savedX, s.savedY
	default:
		if strings.HasPrefix(seq, "\x1b[") {
			s.csi(ansi.Cmd(s.parser.Command()))
		}
	}
}

func (s *screen) lineFeed() {
	if s.y == s.bottom-1 {
		s.remove(s.top, 1)
	} else {
		s.y = min(s.y+1, s.rows-1)
	}
}

// tab goes n tab stops on, or back.
func (s *screen) tab(n int) {
	if n < 0 {
		s.x = max((s.x+7)/8+n, 0) * 8
		return
	}
	s.x = min((s.x/8+n)*8, s.columns-1)
}

// insert puts n empty lines above the line at within the lines that scroll, and remove takes n away there.
func (s *screen) insert(at, n int) {
	n = min(n, s.bottom-at)
	copy(s.cells[at+n:s.bottom], slices.Clone(s.cells[at:s.bottom-n]))
	copy(s.cells[at:], s.blank(n))
}

func (s *screen) remove(at, n int) {
	n = min(n, s.bottom-at)
	copy(s.cells[at:], slices.Clone(s.cells[at+n:s.bottom]))
	copy(s.cells[s.bottom-n:], s.blank(n))
}

func (s *screen) erase(y, from, to int) {
	for x := from; x < min(to, s.columns); x++ {
		s.cells[y][x] = " "
	}
}

// param is the parameter i, where 0 and none mean def.
func (s *screen) param(i, def int) int {
	if n, _ := s.parser.Param(i, 0); n > 0 {
		return n
	}
	return def
}

func (s *screen) csi(cmd ansi.Cmd) {
	n := s.param(0, 1)
	switch {
	case cmd.Prefix() == '?' && (cmd.Final() == 'h' || cmd.Final() == 'l'):
		s.mode(s.param(0, 0), cmd.Final() == 'h')
	case cmd.Prefix() != 0 || cmd.Intermediate() != 0:
	case strings.IndexByte("JKX@PLMST", cmd.Final()) >= 0:
		s.edit(cmd.Final(), n)
	case cmd.Final() == 'b':
		for range n {
			s.print(s.last, max(ansi.StringWidth(s.last), 1))
		}
	case cmd.Final() == 'r':
		s.top, s.bottom = n-1, min(s.param(1, s.rows), s.rows)
		s.x, s.y = 0, 0
	case strings.IndexByte("HfABCDEFG`dIZ", cmd.Final()) >= 0:
		s.move(cmd.Final(), n)
	}
}

func (s *screen) mode(which int, on bool) {
	switch which {
	case 7:
		s.noWrap = !on
	case 1049: // the screen of a program that takes all of it
		s.cells = s.blank(s.rows)
	}
}

func (s *screen) move(final byte, n int) {
	s.x = min(s.x, s.columns-1) // it waits behind the last cell only for the next character
	switch final {
	case 'H', 'f':
		s.y, s.x = n-1, s.param(1, 1)-1
	case 'A':
		s.y -= n
	case 'B':
		s.y += n
	case 'C':
		s.x += n
	case 'D':
		s.x -= n
	case 'E':
		s.x, s.y = 0, s.y+n
	case 'F':
		s.x, s.y = 0, s.y-n
	case 'G', '`':
		s.x = n - 1
	case 'd':
		s.y = n - 1
	case 'I':
		s.tab(n)
	case 'Z':
		s.tab(-n)
	}
	s.x, s.y = min(max(s.x, 0), s.columns-1), min(max(s.y, 0), s.rows-1)
}

// edit takes cells away or makes room for some.
func (s *screen) edit(final byte, n int) {
	s.x = min(s.x, s.columns-1)
	row, part := s.cells[s.y], s.param(0, 0)
	switch final {
	case 'J':
		from, to := s.y+1, s.rows
		if part == 0 {
			s.erase(s.y, s.x, s.columns)
		} else {
			from = 0
		}
		if part == 1 {
			to = s.y
			s.erase(s.y, 0, s.x+1)
		}
		copy(s.cells[from:to], s.blank(to-from))
	case 'K':
		switch part {
		case 0:
			s.erase(s.y, s.x, s.columns)
		case 1:
			s.erase(s.y, 0, s.x+1)
		default:
			s.erase(s.y, 0, s.columns)
		}
	case 'X':
		s.erase(s.y, s.x, s.x+n)
	case '@':
		n = min(n, s.columns-s.x)
		copy(row[s.x+n:], slices.Clone(row[s.x:]))
		s.erase(s.y, s.x, s.x+n)
	case 'P':
		n = min(n, s.columns-s.x)
		copy(row[s.x:], slices.Clone(row[s.x+n:]))
		s.erase(s.y, s.columns-n, s.columns)
	case 'L':
		s.insert(s.y, n)
	case 'M':
		s.remove(s.y, n)
	case 'S':
		s.remove(s.top, n)
	case 'T':
		s.insert(s.top, n)
	}
}

func (s *screen) text() string {
	out := make([]string, s.rows)
	for y, row := range s.cells {
		out[y] = strings.TrimRight(strings.Join(row, ""), " ")
	}
	return strings.Join(out, "\n")
}

func (s *screen) shows(text string) bool { return strings.Contains(s.text(), text) }

// findToast reads the card of a toast, whose right edge has one free column beside it. While it is drawn there is none.
func (s *screen) findToast() (text string, fill int, ok bool) {
	right := s.columns - 2
	bottom := s.rows - 1
	for bottom > 2 && s.cells[bottom][right] != "╯" {
		bottom--
	}
	left := slices.Index(s.cells[bottom], "╰")
	top := bottom - 1
	for top > 0 && s.cells[top][right] == "│" {
		top--
	}
	if bottom-top < 3 || left < 0 || s.cells[top][right] != "╮" || s.cells[top][left] != "╭" {
		return "", 0, false
	}
	var words []string
	for y := top + 1; y < bottom; y++ {
		if s.cells[y][left] != "│" {
			return "", 0, false
		}
		words = append(words, strings.TrimSpace(strings.Join(s.cells[y][left+1:right], "")))
	}
	bar := words[len(words)-1]
	fill = strings.Count(bar, "━")
	if fill == 0 || strings.Trim(bar, "━─") != "" {
		return "", 0, false
	}
	return strings.TrimSpace(strings.Join(words[:len(words)-1], " ")), fill, true
}

// watchToast notes a new toast. One with the same text is new where its bar has grown again.
func (s *screen) watchToast() {
	text, fill, ok := s.findToast()
	if !ok || text == s.card && fill == s.fill {
		return
	}
	if text == s.card && fill < s.fill {
		s.settled = true
	} else {
		if s.settled {
			s.toasts, s.settled = append(s.toasts, toast{}), false
		}
		last := &s.toasts[len(s.toasts)-1]
		last.end = s.read
		if text != s.card || len(last.texts) == 0 {
			last.texts = append(last.texts, text)
		}
	}
	s.card, s.fill = text, fill
}

func TestScreenShowsWhatATerminalWould(t *testing.T) {
	for output, want := range map[string]string{
		"one\r\ntwo\x1b[1;2HX\x1b[K":                            "oX\ntwo\n\n",
		"\x1b[31mred\x1b[m\x1b]0;title\a\x1b[?25l!":             "red!\n\n\n",
		"abcdefgh\x1b[1;2H\x1b[2X\x1b[1;6H\x1b[2P\b\x1b[1@":     "a  d eh\n\n\n",
		"1234567890\x1b[m1":                                     "1234567890\n1\n\n",
		"12345678901":                                           "1234567890\n1\n\n",
		"\x1b[?7l12345678901\x1b[?7h":                           "1234567891\n\n\n",
		"größe\x1b[1;4H日本\x1b[2D~":                              "grö日~\n\n\n",
		"-\x1b[3b\x1b[3G\t|":                                    "----    |\n\n\n",
		"a\r\nb\r\nc\r\nd\x1b[2;3r\x1b[3;1H\ne\x1b[r":           "a\nc\ne\nd",
		"a\r\nb\r\nc\r\nd\x1b[2d\x1b[L\x1b[H\x1bM\x1b[4d\x1b[M": "\na\n\n",
		"old\x1b[?1049hnew\x1b[1J.":                             "      .\n\n\n",
	} {
		whole, bytewise := newScreen(10, 4), newScreen(10, 4)
		whole.take(output)
		for end := range len(output) + 1 {
			bytewise.take(output[:end])
		}
		if whole.text() != want || bytewise.text() != want {
			t.Errorf("%q shows\n%q in one piece and\n%q byte by byte, want\n%q", output, whole.text(), bytewise.text(), want)
		}
	}
}

// drawToast is the output for the card of a toast in the lower right of a screen of 40 by 6 cells, fill cells of its bar
// being left.
func drawToast(text string, fill int) string {
	width := ansi.StringWidth(text)
	edge := strings.Repeat("─", width+2)
	bar := strings.Repeat("━", fill) + strings.Repeat("─", width-fill)
	out := ""
	for i, line := range []string{"╭" + edge + "╮", "│ " + text + " │", "│ " + bar + " │", "╰" + edge + "╯"} {
		out += fmt.Sprintf("\x1b[%d;%dH%s", 3+i, 36-width, line)
	}
	return out
}

func TestScreenTellsToastsApart(t *testing.T) {
	s, output := newScreen(40, 6), ""
	step := func(more string, count int, settled bool, last string) {
		t.Helper()
		output += more
		s.take(output)
		if len(s.toasts) != count || s.settled != settled || count > 0 && !s.toasts[count-1].says(last) {
			t.Fatalf("toasts %q, settled %v, want %d with %q, settled %v\n%s", s.toasts, s.settled, count, last, settled, s.text())
		}
	}
	step("some page", 0, true, "")
	step(drawToast("Saved: notes", 12), 1, false, "Saved: notes")
	step(drawToast("Saved: notes", 11), 1, true, "Saved: notes")
	// The same text again is a toast of its own, and only the cells of the bar that change are written.
	step("\x1b[5;37H━", 2, false, "Saved: notes")
	step("\x1b[5;37H─", 2, true, "Saved: notes")
	// Another text of the same width shares letters with it.
	step("\x1b[4;26HMoved\x1b[5;37H━", 3, false, "Moved: notes")
	step("\x1b[5;36H──", 3, true, "Moved: notes")
	// The page is drawn anew with the toast that stands, and then without it.
	step("\x1b[2J"+drawToast("Moved: notes", 9), 3, true, "Moved: notes")
	step("\x1b[2J", 3, true, "Moved: notes")
	step(drawToast("Moved: notes", 12), 4, false, "Moved: notes")
	// One that comes before the bar has moved takes its place.
	step("\x1b[H\x1b[2J"+drawToast("Done", 4), 4, false, "Done")
	if !s.toasts[3].says("Moved: notes") {
		t.Errorf("the toast before is lost: %q", s.toasts[3])
	}
}
