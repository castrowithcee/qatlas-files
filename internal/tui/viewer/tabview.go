package viewer

import (
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	room := max(r.Width-2, 1)
	lines := []string{" " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(t.shell.HostName(t.at.Host)+" "+t.at.Path), room))}
	if t.found && (t.details || t.page.ex == nil) {
		for _, line := range fileinfo.Draw(r.Styles, t.shell.Text(), t.info, false, room) {
			lines = append(lines, " "+line)
		}
	}
	lines = append(lines, "")
	say := ""
	switch {
	case t.page.ex != nil:
		// The line at the bottom takes one.
		t.page.resize(r.Width, max(r.Height-len(lines)-1, 1))
		lines = append(lines, t.page.draw(r.Styles)...)
		if t.page.ex.Info.Size == 0 {
			say = t.text(textEmpty)
		}
	case t.err != nil:
		say = t.text(textFailed, t.reason(t.err))
	case t.found:
		say = t.text(textSpecial)
	default:
		say = t.text(textOpening, t.shell.HostName(t.at.Host))
	}
	if say != "" {
		for _, line := range fileinfo.Wrap(say, room-1) {
			lines = append(lines, " "+line)
		}
	}
	for len(lines) < r.Height-1 {
		lines = append(lines, "")
	}
	lines = append(lines[:r.Height-1], " "+r.Styles.Render(kit.StyleHint, r.Styles.Truncate(t.status(), room)))
	for i := range lines {
		lines[i] = kit.Clip(lines[i], r.Width)
	}
	return strings.Join(lines, "\n"), []kit.Target{{Rect: kit.Rect{Width: r.Width, Height: r.Height}, Zone: kit.ZoneRows}}
}

// reason is err as a sentence, or in several lines.
func (t *Tab) reason(err error) string {
	return fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), err)
}

// complain shows err in the one line for messages.
func (t *Tab) complain(err error) {
	t.shell.Notify(kit.MessageError, strings.Join(strings.Fields(t.reason(err)), " "))
}

// status says what shows and what still runs.
func (t *Tab) status() string {
	p := &t.page
	if p.ex == nil {
		return ""
	}
	what := t.language
	switch {
	case p.hex:
		what = t.text(textBytes)
	case what == "" || what == "none":
		what = t.text(textPlain)
	}
	parts := []string{what, fileinfo.Size(p.ex.Info.Size)}
	if size := p.ex.Info.Size; size > 0 {
		parts = append(parts, t.text(textPart, p.bottom()*100/size))
	}
	if t.hunting != nil {
		parts = append(parts, t.text(textSearching, int(t.hunted*100)))
	}
	if t.loading != nil {
		parts = append(parts, t.text(textLoading))
	}
	if t.following() {
		word := textFollowing
		if !p.atEnd() {
			word = textPaused
		}
		parts = append(parts, t.text(word))
	}
	return strings.Join(parts, "   ")
}
