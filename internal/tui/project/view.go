package project

import (
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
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
	return t.pair.draw(r, t.drawSide)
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
func (t *Tab) drawSide(styles kit.Styles, width, height int) ([]string, []kit.Target) {
	if _, ok := t.marked(); ok {
		return t.side.draw(styles, width, height, t.inSide)
	}
	r, ok := t.repo()
	if !ok || r.err == nil {
		return nil, nil
	}
	lines := fileinfo.Wrap(t.area.reason(r.err), width)
	for i := range lines {
		lines[i] = styles.Render(kit.StyleHint, lines[i])
	}
	return lines[:min(len(lines), height)], nil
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
