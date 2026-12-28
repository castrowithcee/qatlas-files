package compare

import (
	"context"
	"errors"
	"path"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/treediff"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// filterItem starts the target of a filter, followed by its place.
const filterItem = "filter:"

// factsTime is how long a host may take to describe the marked entry.
const factsTime = 10 * time.Second

// facts describe the entry at path on both sides.
type facts struct {
	path  string
	known bool
	infos [2]fsys.Info
	errs  [2]error
}

var stateTexts = map[treediff.State]kit.TextID{treediff.Same: textSameEntry, treediff.Maybe: textMaybe, treediff.Different: textDifferent,
	treediff.OnlyLeft: textOnlyLeft, treediff.OnlyRight: textOnlyRight, treediff.Unread: textUnread}

var whyTexts = map[treediff.Why]kit.TextID{treediff.ByKind: textByKind, treediff.BySize: textBySize, treediff.ByContent: textByContent, treediff.ByLink: textByLink}

// build makes the list anew, also in another language.
func (t *FolderTab) build() {
	tones := map[string]kit.TextStyle{t.text(textSameEntry): kit.StyleHint, t.text(textMaybe): kit.StyleWarn, t.text(textUnread): kit.StyleWarn,
		t.text(textOnlyLeft): kit.StyleFail, t.text(textOnlyRight): kit.StyleOK}
	keys := tui.ListKeys()
	keys.Toggle = tui.ActToggle
	old := t.list
	t.list, t.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnName}, {Title: textColumnState, Tone: func(cell string) kit.TextStyle { return tones[cell] }},
			{Title: textColumnWhy, Optional: true}, {Title: textFolder, Flex: true, Dimmed: true}},
		Keys: keys, Ticks: true, Menu: true, Empty: textNothingHere,
	}, t.shell.Keys(KindFolders), t.shell.Text())
	t.fill()
	if old == nil || t.broken != nil {
		return
	}
	if id, ok := old.Selected(); ok {
		t.list.Select(id)
	}
	t.broken = t.list.SetTicked(old.Ticked())
}

func (t *FolderTab) fill() {
	if t.broken != nil {
		return
	}
	items := make([]kit.ListItem, len(t.rows))
	for i, e := range t.rows {
		name, in := path.Base(e.Path), path.Dir(e.Path)
		if side := t.sideOf(e); e.Modes[side].IsDir() {
			name += "/"
		}
		if in == "." {
			in = ""
		}
		items[i] = kit.ListItem{ID: idOf(e), Cells: []string{name, t.text(stateTexts[e.State]), t.why(e), in}}
	}
	t.broken = t.list.SetItems(items)
}

// sideOf is a side that has the entry.
func (t *FolderTab) sideOf(e treediff.Entry) int {
	if e.State == treediff.OnlyRight {
		return treediff.Right
	}
	return treediff.Left
}

// why says in what an entry differs, or what both sides have alike.
func (t *FolderTab) why(e treediff.Entry) string {
	switch {
	case errors.Is(e.Errs[treediff.Left], treediff.ErrSpecial):
		return t.text(textNoFile)
	case e.State == treediff.Unread:
		return t.text(textNotReadable)
	case e.State == treediff.Maybe:
		return t.text(textByTime)
	case e.State == treediff.Same && e.Checked:
		return t.text(textSameContent)
	case e.State == treediff.Same && e.Files():
		return t.text(textSameFacts)
	}
	if id := whyTexts[e.Why]; id != "" {
		return t.text(id)
	}
	return ""
}

func (t *FolderTab) place(side int) string {
	return t.shell.HostName(t.at[side].Host) + ": " + t.at[side].Path
}

// Draw implements tui.Tab.
func (t *FolderTab) Draw(r tui.Room) (string, []kit.Target) {
	width := max(r.Width-2, 1)
	sides := [2]kit.TextID{textLeft, textRight}
	label := max(len([]rune(t.text(textLeft))), len([]rune(t.text(textRight)))) + 2
	var lines []string
	for i, id := range sides {
		lines = append(lines, " "+r.Styles.Render(kit.StyleHint, kit.Pad(t.text(id), label))+r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(t.place(i)), max(width-label, 0))))
	}
	style, say := t.say()
	for _, line := range fileinfo.Wrap(say, width) {
		lines = append(lines, " "+r.Styles.Render(style, line))
	}
	strip, targets := t.strip(r.Styles, width)
	targets = kit.OffsetTargets(targets, 1, len(lines))
	lines = append(lines, " "+strip)
	if len(lines) >= r.Height || t.broken != nil {
		if t.broken != nil {
			lines = append(lines, " "+kit.Escape(t.broken.Error()))
		}
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), nil
	}
	room := r.Height - len(lines)
	below := t.aboutMarked(r.Styles, width, label)
	if len(below) > room/2 {
		below = below[:room/2]
	}
	view, rows := t.list.View(r.Styles, r.Width, room-len(below))
	targets = append(targets, kit.OffsetTargets(rows, 0, len(lines))...)
	lines = append(lines, strings.Split(view, "\n")...)
	for len(lines) < r.Height-len(below) {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, below...), "\n"), targets
}

// strip is the line with the filters. Where they do not fit, it is the one in force, and a click leads to the next.
func (t *FolderTab) strip(styles kit.Styles, width int) (string, []kit.Target) {
	words := make([]string, len(filters))
	for i, f := range filters {
		n := 0
		for _, state := range f.of {
			n += t.status.Counts[state]
		}
		words[i] = t.text(f.text) + " " + strconv.Itoa(n)
	}
	line, spans := styles.TabStrip(words, t.filter, true)
	if last := spans[len(spans)-1]; last.End > width {
		line, spans = styles.TabStrip(words[t.filter:t.filter+1], 0, true)
		next := filterItem + strconv.Itoa((t.filter+1)%len(filters))
		return styles.Truncate(line, width), []kit.Target{{Rect: kit.Rect{Width: min(spans[0].End, width), Height: 1}, Item: next}}
	}
	var targets []kit.Target
	for i, s := range spans {
		targets = append(targets, kit.Target{Rect: kit.Rect{X: s.Start, Width: s.End - s.Start, Height: 1}, Item: filterItem + strconv.Itoa(i)})
	}
	return line, targets
}

// say is how far the comparison is and what its result rests on.
func (t *FolderTab) say() (kit.TextStyle, string) {
	s := t.status
	found := 0
	for _, n := range s.Counts {
		found += n
	}
	var out string
	style := kit.StyleHint
	switch {
	case t.stop != nil && t.checks:
		out = t.text(textCheckingContent, int(100*s.Share))
	case t.stop != nil:
		out = t.text(textReading, found)
	case t.err != nil:
		style, out = kit.StyleWarn, t.reason()
	case !t.whole:
		style, out = kit.StyleWarn, t.text(textPartly)
	case s.Open > 0 && s.Checked > 0:
		style, out = kit.StyleWarn, t.text(textSomeOpen, s.Checked, s.Open)
	case s.Open > 0:
		style, out = kit.StyleWarn, t.text(textQuick, s.Open)
	case s.Checked > 0:
		out = t.text(textChecked, s.Checked)
	default:
		out = t.text(textNoneAlike)
	}
	if t.total > len(t.rows) {
		out += " " + t.text(textFirstRows, len(t.rows))
	}
	if t.stale && t.stop == nil {
		style, out = kit.StyleWarn, out+" "+t.text(textStale)
	}
	return style, out
}

func (t *FolderTab) reason() string {
	if errors.Is(t.err, treediff.ErrTooMany) {
		return t.text(textTooMany)
	}
	why := fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), t.err)
	if at := (*treediff.Error)(nil); errors.As(t.err, &at) {
		why = t.place(at.Side) + ": " + why
	}
	return t.text(textFoldersFailed, why)
}

// describe asks both hosts about the marked entry while its details show.
func (t *FolderTab) describe() tea.Cmd {
	e, ok := t.marked()
	if !ok || !t.details || t.about.path == e.Path {
		return nil
	}
	t.about = facts{path: e.Path}
	out, connect, at := t.about, t.all.connect, [2]fsys.Location{t.on(treediff.Left, e), t.on(treediff.Right, e)}
	parent := t.ctx
	return t.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(fsys.Quiet(parent), factsTime)
		defer stop()
		for i, one := range at {
			files, err := connect(ctx, one.Host)
			if err == nil {
				out.infos[i], err = files.Lstat(ctx, one.Path)
			}
			out.errs[i] = err
		}
		out.known = true
		return out
	})
}

// aboutMarked describes the marked entry on both sides.
func (t *FolderTab) aboutMarked(styles kit.Styles, width, label int) []string {
	e, ok := t.marked()
	if !ok || !t.details {
		return nil
	}
	out := []string{"", " " + styles.Render(kit.StyleTitle, styles.Truncate(kit.Escape(e.Path), width))}
	for i, id := range [2]kit.TextID{textLeft, textRight} {
		for n, line := range fileinfo.Wrap(t.fact(i, e), max(width-label, 1)) {
			head := ""
			if n == 0 {
				head = t.text(id)
			}
			out = append(out, " "+styles.Render(kit.StyleHint, kit.Pad(head, label))+line)
		}
	}
	return out
}

// fact is what is known of an entry on one side, and why it could not be compared.
func (t *FolderTab) fact(side int, e treediff.Entry) string {
	text, hosts := t.shell.Text(), t.shell.Hosts()
	switch {
	case e.State == treediff.OnlyLeft && side == treediff.Right, e.State == treediff.OnlyRight && side == treediff.Left:
		return t.text(textNotThere)
	case errors.Is(e.Errs[side], treediff.ErrSpecial):
		return t.text(textNothingToRead)
	case e.Errs[side] != nil:
		return fileinfo.Reason(text, hosts, e.Errs[side])
	case t.about.path != e.Path || !t.about.known:
		return "…"
	case t.about.errs[side] != nil:
		return fileinfo.Reason(text, hosts, t.about.errs[side])
	}
	return fileinfo.Line(text, t.about.infos[side])
}
