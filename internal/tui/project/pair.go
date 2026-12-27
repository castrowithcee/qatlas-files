package project

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/diffview"
)

const (
	// sideFrom is the width from which the comparison stands beside the list.
	sideFrom = 90
	maxList  = 80
)

// pair is a list of changes beside the comparison of the marked one, where the tab has room for both.
type pair struct {
	list *kit.List
	side compare
	// inSide says that the keys move in the comparison.
	inSide bool
	wide   bool
}

func (p *pair) input() kit.InputFocus {
	if p.inSide {
		return kit.InputNavigation
	}
	return p.list.Input()
}

func (p *pair) hints() []kit.Hint {
	var out []kit.Hint
	if p.inSide {
		out = p.side.hints()
	} else {
		out = p.list.Hints()
	}
	if p.wide {
		out = append(out, kit.Hint{Action: tui.ActNext, Label: textOther, Priority: 2})
	}
	return out
}

// update takes keys, clicks and pasted text, and returns the entry they open.
func (p *pair) update(keys *kit.Keymap, msg tea.Msg) kit.ItemID {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return p.key(keys, msg)
	case tea.PasteMsg:
		if !p.inSide {
			p.list.Paste(msg.Content)
		}
	case kit.ActionID:
		switch {
		case msg == tui.ActNext:
			p.inSide = !p.inSide
		case p.inSide:
			p.side.act(msg)
		default:
			opened, _ := p.list.Act(msg)
			return opened
		}
	case kit.MouseResult:
		return p.mouse(msg)
	}
	return ""
}

func (p *pair) key(keys *kit.Keymap, msg tea.KeyPressMsg) kit.ItemID {
	is := func(id kit.ActionID) bool {
		return p.input() == kit.InputNavigation && keys.Is(msg, id, kit.InputNavigation)
	}
	switch {
	case p.wide && (is(tui.ActNext) || is(tui.ActPrevious)):
		p.inSide = !p.inSide
	case !p.inSide:
		opened, _ := p.list.Update(msg)
		return opened
	case !p.side.key(keys, msg) && is(kit.ActionBack):
		p.inSide = false
	}
	return ""
}

func (p *pair) mouse(r kit.MouseResult) kit.ItemID {
	if diffview.IsRow(r.Item) {
		if r.WheelSteps != 0 {
			p.side.Scroll(r.WheelSteps * kit.WheelTextLines)
		} else {
			p.side.click(r.Item, !p.inSide)
			p.inSide = true
		}
		return ""
	}
	if r.WheelSteps != 0 {
		p.list.Wheel(r.WheelSteps)
		return ""
	}
	p.inSide = false
	tui.DropTicks(p.list, r)
	opened, _ := p.list.Click(r)
	return opened
}

// draw shows the list, and beside it what drawSide returns for the width and height that are left.
func (p *pair) draw(r tui.Room, drawSide func(styles kit.Styles, width, height int) ([]string, []kit.Target)) (string, []kit.Target) {
	width := r.Width
	if p.wide = width >= sideFrom; p.wide {
		width = min(width*2/5, maxList)
	} else {
		p.inSide = false
	}
	p.list.SetFocused(!p.inSide)
	view, targets := p.list.View(r.Styles, width, r.Height)
	if !p.wide {
		return view, targets
	}
	side, more := drawSide(r.Styles, r.Width-width-2, r.Height)
	rows, list := make([]string, r.Height), strings.Split(view, "\n")
	line := "│"
	if r.Styles.Charset() == kit.CharsetASCII {
		line = "|"
	}
	style := kit.StyleHint
	if p.inSide {
		style = kit.StyleActive
	}
	for i := range rows {
		left, right := "", ""
		if i < len(list) {
			left = list[i]
		}
		if i < len(side) {
			right = side[i]
		}
		rows[i] = kit.Pad(kit.Clip(left, width), width) + r.Styles.Render(style, line) + " " + right
	}
	return strings.Join(rows, "\n"), append(targets, kit.OffsetTargets(more, width+2, 0)...)
}
