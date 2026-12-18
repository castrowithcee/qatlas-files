package document

import (
	"slices"
	"strings"
)

const (
	// around is how many equal lines show beside a change.
	around = 2
	// maxLines and maxEdits bound the work. Beyond them all that differs shows as one change.
	maxLines = 20_000
	maxEdits = 1000
)

// Op says where a line of a comparison stands.
type Op uint8

// The places of a line.
const (
	// Both is a line of both texts, with its number in the own one.
	Both Op = iota
	// Theirs is a line only the file holds, and Mine one only the own text holds.
	Theirs
	Mine
	// Gap stands for equal lines that are left out.
	Gap
)

// Line is one line of a comparison.
type Line struct {
	Op     Op
	Number int
	// Text is the line without its line feed, and Open says that it has none, as the last line of a text may.
	Text string
	Open bool
}

// Compare holds what differs between the file of c and the text that was to be saved, at most the first most lines. more
// says that there is more.
func (c *Conflict) Compare(most int) (lines []Line, more bool) {
	return Compare(c.now.raw, c.mine, most)
}

// Differences compares the document with a text in place of its own, as Conflict.Compare does.
func (d *Document) Differences(text string, most int) (lines []Line, more bool) {
	return Compare(d.Text, text, most)
}

// Compare returns what differs between two texts, as Conflict.Compare does.
func Compare(theirs, mine string, most int) (lines []Line, more bool) {
	start, end := frame(theirs, mine)
	number := strings.Count(theirs[:start], "\n")
	a, b := theirs[start:len(theirs)-end], mine[start:len(mine)-end]
	lines, ok := edits(a, b)
	if !ok {
		lines, more = replaced(a, b, most)
	}
	for i := range lines {
		lines[i].Number += number
	}
	lines = fold(lines)
	if len(lines) > most {
		lines, more = lines[:most], true
	}
	return lines, more
}

// frame is how many bytes at the start and at the end are equal, in whole lines and without those that show around a
// change.
func frame(a, b string) (start, end int) {
	n := min(len(a), len(b))
	for start < n && a[start] == b[start] {
		start++
	}
	for end < n-start && a[len(a)-1-end] == b[len(b)-1-end] {
		end++
	}
	start = strings.LastIndexByte(a[:start], '\n') + 1
	for range around {
		start = strings.LastIndexByte(a[:max(start-1, 0)], '\n') + 1
	}
	// The first equal line at the end may be only a part of one.
	for range around + 1 {
		i := strings.IndexByte(a[len(a)-end:], '\n')
		if i < 0 {
			return start, 0
		}
		end -= i + 1
	}
	return start, end
}

func split(text string, most int) []string {
	lines := strings.SplitAfterN(text, "\n", most)
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func line(op Op, number int, text string) Line {
	bare, closed := strings.CutSuffix(text, "\n")
	return Line{Op: op, Number: number, Text: bare, Open: !closed}
}

// replaced takes all of a for all of b, of which a shows at most half of the room.
func replaced(a, b string, most int) (lines []Line, more bool) {
	take := func(op Op, text string, room int) {
		all := split(text, room+1)
		for i, one := range all[:min(len(all), room)] {
			lines = append(lines, line(op, i+1, one))
		}
		more = more || len(all) > room
	}
	take(Theirs, a, most/2)
	take(Mine, b, most-len(lines))
	return lines, more
}

// edits finds the fewest changes from a to b, as Myers describes it. It gives up where there are too many.
func edits(a, b string) ([]Line, bool) {
	if strings.Count(a, "\n") > maxLines || strings.Count(b, "\n") > maxLines {
		return nil, false
	}
	x, y := split(a, -1), split(b, -1)
	// ends[k+zero] is how far the best way along the diagonal k comes in x, and rounds are those before each round.
	const zero = maxEdits + 1
	ends := make([]int, 2*zero+1)
	var rounds [][]int
	for d := 0; d <= maxEdits; d++ {
		rounds = append(rounds, slices.Clone(ends[zero-d-1:zero+d+2]))
		for k := -d; k <= d; k += 2 {
			at := ends[zero+k+1]
			if k != -d && (k == d || ends[zero+k-1] >= at) {
				at = ends[zero+k-1] + 1
			}
			for at < len(x) && at-k < len(y) && x[at] == y[at-k] {
				at++
			}
			ends[zero+k] = at
			if at >= len(x) && at-k >= len(y) {
				return trace(x, y, rounds), true
			}
		}
	}
	return nil, false
}

// trace goes the way back from the end of both texts.
func trace(a, b []string, rounds [][]int) []Line {
	var out []Line
	x, y := len(a), len(b)
	for d := len(rounds) - 1; d >= 0; d-- {
		end := func(k int) int { return rounds[d][k+d+1] }
		k := x - y
		from := k - 1
		if k == -d || k != d && end(k-1) < end(k+1) {
			from = k + 1
		}
		was := end(from)
		for x > was && y > was-from {
			out = append(out, line(Both, y, b[y-1]))
			x, y = x-1, y-1
		}
		switch {
		case d == 0:
		case x == was:
			out = append(out, line(Mine, y, b[y-1]))
			y--
		default:
			out = append(out, line(Theirs, x, a[x-1]))
			x--
		}
	}
	slices.Reverse(out)
	return out
}

// fold leaves out equal lines that stand far from every change.
func fold(lines []Line) []Line {
	var out []Line
	for i := 0; i < len(lines); {
		run := i
		for run < len(lines) && lines[run].Op == Both {
			run++
		}
		before, after := around, around
		if i == 0 {
			before = 0
		}
		if run == len(lines) {
			after = 0
		}
		if run-i > before+after {
			out = append(out, lines[i:i+before]...)
			if before > 0 && after > 0 {
				out = append(out, Line{Op: Gap})
			}
			i = run - after
		}
		out = append(out, lines[i:run]...)
		if i = run; i < len(lines) {
			out = append(out, lines[i])
			i++
		}
	}
	return out
}
