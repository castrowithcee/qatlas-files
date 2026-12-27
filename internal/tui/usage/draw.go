package usage

import (
	"fmt"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	disk "github.com/castrowithcee/qatlas-files/internal/usage"
)

// barWidth is how many cells the whole of a folder has.
const barWidth = 10

// build makes the list anew, also in another language.
func (t *Tab) build() {
	keys := tui.ListKeys()
	keys.Toggle = tui.ActToggle
	old := t.list
	t.list, t.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnUsed, Right: true}, {Title: textColumnShare}, {Title: textColumnName, Flex: true}},
		Keys:    keys, Ticks: true, Menu: true, Empty: textEmpty,
	}, t.shell.Keys(Kind), t.shell.Text())
	t.fill()
	if old == nil || t.broken != nil {
		return
	}
	if id, ok := old.Selected(); ok {
		t.list.Select(id)
	}
	t.broken = t.list.SetTicked(old.Ticked())
}

func idOf(e disk.Entry) kit.ItemID {
	if e.Name == "" {
		return "smaller"
	}
	return kit.ItemID(strconv.Quote(e.Name))
}

func (t *Tab) fill() {
	if t.broken != nil {
		return
	}
	items := make([]kit.ListItem, len(t.shown.Entries))
	for i, e := range t.shown.Entries {
		name := e.Name
		switch {
		case name == "":
			name = t.text(textSmaller, e.Count)
		case e.Dir:
			name += "/"
		}
		if e.Unreadable {
			name += "  (" + t.text(textNotReadable) + ")"
		}
		items[i] = kit.ListItem{ID: idOf(e), Cells: []string{t.room(e.Used, e.Partly), t.share(e.Used), name}}
	}
	empty := textEmpty
	if t.shown.Partly {
		empty = textNotReadable
	}
	t.list.SetEmpty(t.text(empty))
	if t.broken = t.list.SetItems(items); t.broken == nil && t.mark != "" {
		if t.list.Select(kit.ItemID(strconv.Quote(t.mark))) {
			t.mark = ""
		}
	}
}

// room writes bytes, with a sign where they are only the least.
func (t *Tab) room(bytes int64, least bool) string {
	switch {
	case !least:
		return fileinfo.Size(bytes)
	case t.ascii:
		return ">= " + fileinfo.Size(bytes)
	}
	return "≥ " + fileinfo.Size(bytes)
}

// share is the part of the folder as a bar and in percent.
func (t *Tab) share(used int64) string {
	part := 0.0
	if t.shown.Used > 0 {
		part = min(max(float64(used)/float64(t.shown.Used), 0), 1)
	}
	full, empty := "█", "░"
	if t.ascii {
		full, empty = "#", "."
	}
	cells := int(part*barWidth + 0.5)
	return strings.Repeat(full, cells) + strings.Repeat(empty, barWidth-cells) + fmt.Sprintf(" %3.0f %%", 100*part)
}

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	if ascii := r.Styles.Charset() == kit.CharsetASCII; ascii != t.ascii {
		t.ascii = ascii
		t.fill()
	}
	width := max(r.Width-2, 1)
	lines := []string{" " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(t.sums()), width))}
	style, say := t.say()
	for _, line := range fileinfo.Wrap(say, width) {
		lines = append(lines, " "+r.Styles.Render(style, line))
	}
	if t.broken != nil {
		lines = append(lines, " "+kit.Escape(t.broken.Error()))
	}
	if len(lines) >= r.Height || t.broken != nil {
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), nil
	}
	view, targets := t.list.View(r.Styles, r.Width, r.Height-len(lines))
	return strings.Join(lines, "\n") + "\n" + view, kit.OffsetTargets(targets, 0, len(lines))
}

// sums are what the folder takes and what is free beside it.
func (t *Tab) sums() string {
	out := t.text(textHere, t.room(t.shown.Used, t.shown.Partly))
	if s := t.status.Space; s != (fsys.Space{}) {
		out += " · " + t.text(textFree, fileinfo.Size(s.Free), fileinfo.Size(s.Total))
	}
	return out
}

// say is how far the count is and what its sums rest on.
func (t *Tab) say() (kit.TextStyle, string) {
	style, out := kit.StyleHint, []string{}
	warn := func(text string) { style, out = kit.StyleWarn, append(out, text) }
	switch {
	case t.stop != nil:
		return style, t.text(textCounting, t.status.Entries)
	case t.err != nil:
		warn(t.text(textFailed, fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), t.err)))
	case !t.whole:
		warn(t.text(textStopped))
	default:
		out = append(out, t.text(textCounted, t.status.Entries))
	}
	if t.status.Unreadable > 0 {
		warn(t.text(textUnreadable, t.status.Unreadable))
		if t.cannotSudo() == "" {
			warn(t.text(t.rights(textOfferSudo)))
		}
	}
	if t.status.Sizes {
		out = append(out, t.text(textSizes))
	}
	if t.trashed {
		warn(t.text(textInTrash))
	}
	if t.stale {
		warn(t.text(textStale))
	}
	return style, strings.Join(out, " ")
}
