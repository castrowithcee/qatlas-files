package viewer

import (
	"slices"
	"strconv"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
)

// pager shows a part of a file as text or as bytes and knows where in it the screen begins.
type pager struct {
	ex     *excerpt.Excerpt
	colors [][]kit.TextSpan
	needle *excerpt.Needle
	// match is the match the search went to last, empty for none.
	match excerpt.Span

	hex, wrap, numbers bool
	width, height      int

	// top is the place in the file the screen begins with, and skip how many wrapped rows of its line are above.
	top  int64
	skip int
	// left is how many columns are beyond the left edge.
	left int
	// unplaced says that match came before the size of the screen, which decides where it shows.
	unplaced bool
}

// row is one row of text: a wrapped part of the line at an index.
type row struct{ line, part int }

// show takes a new excerpt and keeps the place in the file.
func (p *pager) show(ex *excerpt.Excerpt) {
	ex.NumberFrom(p.ex)
	// The colours of a file that only grew fit until the new ones come.
	if p.ex == nil || p.ex.Start != ex.Start {
		p.colors = nil
	}
	p.ex = ex
	p.clamp()
}

func (p *pager) resize(width, height int) {
	if p.width == width && p.height == height {
		return
	}
	end := p.resting()
	p.width, p.height = width, height
	if p.unplaced {
		p.unplaced = false
		p.toMatch(p.match)
		return
	}
	if end {
		p.toEnd()
	}
	p.clamp()
}

// gutter is the width of the line numbers, 0 where none show.
func (p *pager) gutter() int {
	if p.hex || !p.numbers || p.ex.First == 0 {
		return 0
	}
	last := p.ex.First
	if n := len(p.ex.Lines); n > 0 {
		last += int64(p.ex.Lines[n-1].Row)
	}
	return max(len(strconv.FormatInt(last, 10)), 3) + 2
}

// room is the width of the text.
func (p *pager) room() int { return max(p.width-p.gutter(), 1) }

// perRow is how many bytes a row of the hex view shows.
func (p *pager) perRow() int64 {
	for _, n := range []int64{16, 8} {
		if hexWidth(n, p.addressWidth()) <= p.width {
			return n
		}
	}
	return 4
}

func (p *pager) addressWidth() int { return max(len(strconv.FormatInt(p.ex.Info.Size, 16)), 8) }

// text is the content of a line.
func (p *pager) text(i int) []byte {
	l := p.ex.Lines[i]
	return p.ex.Data[l.Start:l.End]
}

// parts is how many rows the line i takes.
func (p *pager) parts(i int) int {
	if !p.wrap {
		return 1
	}
	last := 0
	layout(p.text(i), p.room(), func(c cell) bool { last = c.row; return true })
	return last + 1
}

// lineAt is the index of the line that holds off.
func (p *pager) lineAt(off int64) int {
	at := off - p.ex.Start
	i, found := slices.BinarySearchFunc(p.ex.Lines, at, func(l excerpt.Line, at int64) int { return int(int64(l.Start) - at) })
	if !found {
		i--
	}
	return max(i, 0)
}

func (p *pager) here() row { return row{p.lineAt(p.top), p.skip} }

func (p *pager) goTo(r row) {
	p.top, p.skip = p.ex.Start+int64(p.ex.Lines[r.line].Start), r.part
}

// step goes n rows from r, as far as the excerpt has them.
func (p *pager) step(r row, n int) row {
	for ; n > 0; n-- {
		switch {
		case r.part+1 < p.parts(r.line):
			r.part++
		case r.line+1 < len(p.ex.Lines):
			r = row{r.line + 1, 0}
		default:
			return r
		}
	}
	for ; n < 0; n++ {
		switch {
		case r.part > 0:
			r.part--
		case r.line > 0:
			r = row{r.line - 1, p.parts(r.line-1) - 1}
		default:
			return r
		}
	}
	return r
}

// last is where the screen begins when it ends with the excerpt.
func (p *pager) last() row {
	end := len(p.ex.Lines) - 1
	return p.step(row{end, p.parts(end) - 1}, 1-p.height)
}

// lastHex is last for the hex view.
func (p *pager) lastHex() int64 {
	per := p.perRow()
	rows := (p.ex.End() + per - 1) / per
	return max((rows-int64(p.height))*per, p.firstHex())
}

func (p *pager) firstHex() int64 {
	per := p.perRow()
	return (p.ex.Start + per - 1) / per * per
}

func (r row) after(o row) bool { return r.line > o.line || r.line == o.line && r.part > o.part }

// clamp keeps the screen inside the excerpt and full where there is enough to show.
func (p *pager) clamp() {
	switch {
	case p.ex == nil:
	case p.hex:
		per := p.perRow()
		p.top, p.skip = min(max(p.top/per*per, p.firstHex()), p.lastHex()), 0
	case len(p.ex.Lines) == 0:
		p.top, p.skip = p.ex.Start, 0
	default:
		at := p.here()
		at.part = min(at.part, p.parts(at.line)-1)
		if last := p.last(); at.after(last) {
			at = last
		}
		p.goTo(at)
	}
}

// move scrolls by rows.
func (p *pager) move(n int) {
	switch {
	case p.ex == nil:
	case p.hex:
		p.top += int64(n) * p.perRow()
		p.clamp()
	case len(p.ex.Lines) > 0:
		p.goTo(p.step(p.here(), n))
		p.clamp()
	}
}

func (p *pager) toEnd() {
	if p.ex != nil {
		p.top, p.skip = p.ex.End(), 0
		if n := len(p.ex.Lines); n > 0 && !p.hex {
			p.goTo(p.last())
		}
		p.clamp()
	}
}

// atEnd reports whether the end of the file shows.
func (p *pager) atEnd() bool {
	switch {
	case p.ex == nil || !p.ex.AtEnd():
		return false
	case p.hex:
		return p.top >= p.lastHex()
	case len(p.ex.Lines) == 0:
		return true
	}
	return !p.last().after(p.here())
}

// resting reports whether the screen stands at the end and not also at the start, so that it stays there when its
// rows change.
func (p *pager) resting() bool { return p.atEnd() && (p.top > 0 || p.skip > 0) }

// holds reports whether the excerpt has the place off.
func (p *pager) holds(off int64) bool { return p.ex != nil && off >= p.ex.Start && off < p.ex.End() }

// toPlace shows the place off, which the excerpt holds, below rows above it.
func (p *pager) toPlace(off int64, above int) {
	p.top, p.skip = off, 0
	if !p.hex && p.wrap && len(p.ex.Lines) > 0 {
		at := p.lineAt(off)
		start := p.ex.Start + int64(p.ex.Lines[at].Start)
		layout(p.text(at), p.room(), func(c cell) bool { p.skip = c.row; return start+int64(c.at+c.size) <= off })
	}
	// What is above counts from the place itself: at the end of the file the screen begins earlier anyway.
	p.move(-above)
}

// toMatch shows a match, also where it is beyond the left or right edge.
func (p *pager) toMatch(m excerpt.Span) {
	p.match = m
	if p.width == 0 {
		p.top, p.skip, p.unplaced = m.Start, 0, true
		return
	}
	p.toPlace(m.Start, p.height/3)
	if p.hex || p.wrap || len(p.ex.Lines) == 0 {
		return
	}
	at := p.lineAt(m.Start)
	start := p.ex.Start + int64(p.ex.Lines[at].Start)
	from, to := 0, 0
	layout(p.text(at), 0, func(c cell) bool {
		if start+int64(c.at) <= m.Start {
			from = c.col
		}
		to = c.col + c.width
		return start+int64(c.at+c.size) < m.End
	})
	if room := p.room(); from < p.left || to > p.left+room {
		p.left = max(from-room/3, 0)
		if to <= room {
			p.left = 0
		}
	}
}

// toggle changes a switch and keeps the place.
func (p *pager) toggle(on *bool) {
	end := p.resting()
	*on = !*on
	p.skip, p.left = 0, 0
	if end {
		p.toEnd()
	}
	p.clamp()
}

// bottom is the place in the file behind the last row of the screen.
func (p *pager) bottom() int64 {
	switch {
	case p.hex:
		return min(p.top+int64(p.height)*p.perRow(), p.ex.End())
	case len(p.ex.Lines) == 0:
		return p.ex.End()
	}
	if next := p.step(p.here(), p.height-1).line + 1; next < len(p.ex.Lines) {
		return p.ex.Start + int64(p.ex.Lines[next].Start)
	}
	return p.ex.End()
}

// wants reports whether the pager comes close to an edge of the excerpt behind which the file goes on.
func (p *pager) wants() bool {
	return p.ex != nil && !(p.ex.Suits(p.top) && p.ex.Suits(p.bottom()))
}
