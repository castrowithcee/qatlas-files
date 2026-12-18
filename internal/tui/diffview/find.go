package diffview

import (
	"github.com/charmbracelet/x/ansi"
)

// NextMatch moves the mark to the next row with a match of the Needle, or with back to the one before, and goes on at
// the other end. It returns false where nothing matches.
func (v *View) NextMatch(back bool) bool {
	return v.next(back, func(at int) bool { _, found := v.match(at); return found })
}

// NextChange moves the mark to the first row of the next lines that differ, or with back of those before, and goes on at
// the other end. It returns false where no line differs.
func (v *View) NextChange(back bool) bool {
	return v.next(back, func(at int) bool { return v.changed(at) && !v.changed(at-1) })
}

func (v *View) next(back bool, fits func(int) bool) bool {
	step, n := 1, len(v.rows)
	if back {
		step = -1
	}
	for i := 1; i <= n; i++ {
		at := ((v.At+i*step)%n + n) % n
		if !fits(at) {
			continue
		}
		if v.height == 0 {
			v.At = at // nothing is drawn yet, so there is nothing to scroll
			return true
		}
		v.Step(at - v.At)
		// Some of what follows shows as well.
		if below := at - v.top; below > v.height*2/3 {
			v.Scroll(below - v.height/3)
		}
		v.reveal()
		return true
	}
	return false
}

func (v *View) changed(at int) bool {
	if at < 0 {
		return false
	}
	for _, one := range v.rows[at].cells {
		if one.line.Sign == '-' || one.line.Sign == '+' {
			return true
		}
	}
	return false
}

// match is the column of the first match in a row.
func (v *View) match(at int) (col int, found bool) {
	for _, one := range v.rows[at].cells {
		if all := v.Needle.All([]byte(one.line.Text)); len(all) > 0 {
			return ansi.StringWidth(one.line.Text[:all[0].Start]), true
		}
	}
	return 0, false
}

// reveal moves the text sideways where the match in the marked row is beside the screen.
func (v *View) reveal() {
	col, found := v.match(v.At)
	if found && (col < v.left || col >= v.left+v.room-sidestep) {
		v.left = max(col-v.room/2, 0)
	}
}
