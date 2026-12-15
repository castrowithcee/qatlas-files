package project

import (
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	// sideFrom is the width from which the comparison stands beside the list.
	sideFrom = 90
	maxList  = 80
)

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	if t.broken != nil {
		return kit.Escape(t.broken.Error()), nil
	}
	if t.form != nil {
		return t.form.draw(r)
	}
	if say := t.say(); say != "" {
		lines := []string{" " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(t.area.shell.HostName(t.at.Host)+" "+t.at.Path), max(r.Width-2, 0))), ""}
		for _, line := range fileinfo.Wrap(say, r.Width-2) {
			lines = append(lines, " "+line)
		}
		return strings.Join(lines, "\n"), nil
	}
	width := r.Width
	if t.wide = width >= sideFrom; t.wide {
		width = min(width*2/5, maxList)
	} else {
		t.inSide = false
	}
	t.list.SetFocused(!t.inSide)
	view, targets := t.list.View(r.Styles, width, r.Height)
	if !t.wide {
		return view, targets
	}
	rest := r.Width - width - 2
	side := t.drawSide(r.Styles, rest, r.Height)
	rows, list := make([]string, r.Height), strings.Split(view, "\n")
	line := "│"
	if r.Styles.Charset() == kit.CharsetASCII {
		line = "|"
	}
	style := kit.StyleHint
	if t.inSide {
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
	return strings.Join(rows, "\n"), append(targets, kit.Target{Rect: kit.Rect{X: width + 1, Width: rest + 1, Height: r.Height}, Zone: kit.ZoneRows, Item: sideItem})
}

// say is what stands in place of the list.
func (t *Tab) say() string {
	switch {
	case len(t.repos) > 0:
		return ""
	case t.err != nil:
		return t.text(textFailed, t.area.reason(t.err))
	case t.loading:
		return t.text(textOpening, t.area.shell.HostName(t.at.Host))
	}
	return t.text(textNoRepo)
}

// drawSide shows the marked file, or why git says nothing about the marked repository.
func (t *Tab) drawSide(styles kit.Styles, width, height int) []string {
	if _, ok := t.marked(); ok {
		return t.side.draw(styles, width, height)
	}
	r, ok := t.repo()
	if !ok || r.err == nil {
		return nil
	}
	lines := fileinfo.Wrap(t.area.reason(r.err), width)
	for i := range lines {
		lines[i] = styles.Render(kit.StyleHint, lines[i])
	}
	return lines[:min(len(lines), height)]
}

func (f *form) draw(r tui.Room) (string, []kit.Target) {
	if f.broken != nil {
		return kit.Escape(f.broken.Error()), nil
	}
	title := textFormCommit
	if f.amend {
		title = textFormAmend
	}
	n := 0
	for _, c := range f.repo.work.Changes {
		if c.Staged() {
			n++
		}
	}
	text := f.tab.text
	line := func(style kit.TextStyle, say string) string {
		return " " + r.Styles.Render(style, r.Styles.Truncate(kit.Escape(say), max(r.Width-2, 0)))
	}
	head := []string{line(kit.StyleTitle, text(title, f.repo.name, f.repo.work.Branch)), line(kit.StyleHint, text(textStaged, n)), ""}
	said := f.lines[max(len(f.lines)-r.Height/3, 0):]
	foot := make([]string, 0, len(said)+1)
	for _, one := range said {
		foot = append(foot, line(kit.StyleText, one))
	}
	if f.stop != nil {
		foot = append(foot, line(kit.StyleActive, text(textRunning)))
	}
	view, targets := f.editor.View(r.Styles, r.Width, max(r.Height-len(head)-len(foot), 3))
	return strings.Join(append(append(head, strings.Split(view, "\n")...), foot...), "\n"), kit.OffsetTargets(targets, 0, len(head))
}
