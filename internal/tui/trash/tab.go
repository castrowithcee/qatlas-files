package trash

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// Tab is the trash of one host.
type Tab struct {
	shell *tui.Shell
	opts  Options
	host  string
	// items are those that show, and all holds the ones of root as well while those do not.
	items, all []trash.Item
	list       *kit.List
	// root says that those of root show.
	root bool
	// err is why the trash cannot be read, and broken why there is no list, which is a mistake in this package.
	err, broken error
	loading     bool
	// reads counts the loads; only the last one is of use.
	reads int
	stop  context.CancelFunc
}

func (t *Tab) text(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

func (t *Tab) build() {
	t.list, t.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnName}, {Title: textColumnFrom, Flex: true}, {Title: textColumnDeleted, Optional: true},
			{Title: kit.TextFileColSize, Right: true, Optional: true}},
		Keys: keys(), Ticks: true, Menu: true, Empty: textNothing,
	}, t.shell.Keys(Kind), t.shell.Text())
	t.show()
}

func keys() kit.ListKeys {
	k := tui.ListKeys()
	k.Toggle = tui.ActToggle
	return k
}

// idOf names what was deleted. The path alone would also stand for what takes its place in the trash later.
func idOf(i trash.Item) kit.ItemID {
	return kit.ItemID(fmt.Sprintf("%q %q %d %d %d", i.Path, i.From, i.Deleted.UnixNano(), i.State.ModTime.UnixNano(), i.State.Size))
}

func (t *Tab) show() {
	if t.broken != nil {
		return
	}
	t.root = t.opts.Root == nil || t.opts.Root(t.host)
	t.items = slices.DeleteFunc(slices.Clone(t.all), func(i trash.Item) bool { return i.Root && !t.root })
	items := make([]kit.ListItem, len(t.items))
	for n, i := range t.items {
		from, deleted, size := t.text(textUnknown), "", ""
		if i.From != "" {
			from = path.Dir(i.From)
		}
		if !i.Deleted.IsZero() {
			deleted = i.Deleted.Local().Format("2006-01-02 15:04")
		}
		name := nameOf(i)
		switch {
		case i.State.Mode.IsDir():
			name += "/"
		case i.State.Mode.IsRegular():
			size = fileinfo.Size(i.State.Size)
		}
		items[n] = kit.ListItem{ID: idOf(i), Cells: []string{name, from, deleted, size}}
	}
	t.broken = t.list.SetItems(items)
}

// loaded is the answer to load.
type loaded struct {
	reads int
	items []trash.Item
	err   error
}

// load reads the trash. What shows until then stays.
func (t *Tab) load() tea.Cmd {
	t.end()
	ctx, stop := context.WithCancel(context.Background())
	t.stop, t.loading = stop, true
	t.reads++
	reads, host, connect := t.reads, t.host, t.opts.Connect
	return t.shell.For(t, func() tea.Msg {
		files, err := connect(ctx, host)
		if err != nil {
			return loaded{reads: reads, err: err}
		}
		items, err := fileops.Trashed(ctx, files, host == "")
		return loaded{reads, items, err}
	})
}

func (t *Tab) end() {
	if t.stop != nil {
		t.stop()
	}
}

// marked is the item under the mark.
func (t *Tab) marked() (trash.Item, bool) {
	if t.broken != nil {
		return trash.Item{}, false
	}
	id, ok := t.list.Selected()
	i := slices.IndexFunc(t.items, func(i trash.Item) bool { return idOf(i) == id })
	if !ok || i < 0 {
		return trash.Item{}, false
	}
	return t.items[i], true
}

// chosen are the ticked items, or the marked one.
func (t *Tab) chosen() []trash.Item {
	if t.broken != nil {
		return nil
	}
	ticked := map[kit.ItemID]bool{}
	for _, id := range t.list.Ticked() {
		ticked[id] = true
	}
	var out []trash.Item
	for _, i := range t.items {
		if ticked[idOf(i)] {
			out = append(out, i)
		}
	}
	if i, ok := t.marked(); ok && len(out) == 0 {
		out = append(out, i)
	}
	return out
}

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: Kind, Host: t.host}, Title: t.text(textName)}
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case loaded:
		if msg.reads == t.reads {
			t.loading, t.all, t.err = false, msg.items, msg.err
			t.show()
		}
		return nil
	case tui.FoldersChanged:
		if msg.On(t.host) {
			return t.load()
		}
		return nil
	case tui.LanguageChanged:
		t.build()
		return nil
	}
	if t.broken != nil {
		return nil
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		t.list.Update(msg)
	case tea.PasteMsg:
		t.list.Paste(msg.Content)
	case kit.ActionID:
		t.list.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.list.Wheel(msg.WheelSteps)
		} else {
			tui.DropTicks(t.list, msg)
			t.list.Click(msg)
		}
	}
	return nil
}

// PointAt implements tui.EntryPointer.
func (t *Tab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	return tui.PointInList(t.list, r, func(id kit.ItemID) string { return strconv.Quote(t.host) + " " + string(id) })
}

// Draw implements tui.Tab. The first line names the host.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	place := "  " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(t.text(textPlace, t.shell.HostName(t.host))), max(r.Width-2, 0)))
	r.Height = max(r.Height-1, 1)
	view, targets := t.drawItems(r)
	return place + "\n" + view, kit.OffsetTargets(targets, 0, 1)
}

func (t *Tab) drawItems(r tui.Room) (string, []kit.Target) {
	if t.opts.Root != nil && t.opts.Root(t.host) != t.root {
		t.show()
	}
	say := ""
	switch {
	case t.broken != nil:
		say = t.broken.Error()
	case t.err != nil:
		say = t.text(textFailed, t.reason())
	case t.loading && len(t.items) == 0:
		say = t.text(textLoading)
	}
	if say != "" {
		lines := fileinfo.Wrap(say, max(r.Width-4, 1))
		return "  " + strings.Join(lines[:min(len(lines), max(r.Height, 1))], "\n  "), nil
	}
	detail := t.detail(r.Styles, r.Width)
	if len(detail) >= r.Height/2 {
		detail = nil
	}
	view, targets := t.list.View(r.Styles, r.Width, r.Height-len(detail))
	for i := range targets {
		if targets[i].Action == tui.ActEnter {
			targets[i].Action = "" // a click only marks, since nothing in the trash opens
		}
	}
	lines := strings.Split(view, "\n")
	for len(lines) < r.Height-len(detail) {
		lines = append(lines, "")
	}
	return strings.Join(append(lines, detail...), "\n"), targets
}

func (t *Tab) reason() string { return fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), t.err) }

// detail says more about the marked item.
func (t *Tab) detail(styles kit.Styles, width int) []string {
	i, ok := t.marked()
	if !ok {
		return nil
	}
	from := t.text(textUnknown)
	if i.From != "" {
		from = i.From
	}
	facts := [][2]string{{t.text(textColumnFrom), from}, {t.text(textIn), i.Dir},
		{t.text(kit.TextFileColRights), fileinfo.Rights(i.State.Mode) + "  " + fileinfo.Owner(i.State) + ":" + fileinfo.Group(i.State)}}
	if !i.Deleted.IsZero() {
		facts = append(facts, [2]string{t.text(textColumnDeleted), i.Deleted.Local().Format(time.DateTime)})
	}
	out := []string{""}
	for _, f := range facts {
		out = append(out, "  "+styles.Render(kit.StyleHint, kit.Pad(f[0], 11))+" "+styles.Truncate(kit.Escape(f[1]), max(width-14, 0)))
	}
	return out
}

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	if t.broken != nil {
		return kit.InputNavigation
	}
	return t.list.Input()
}

// Hints implements tui.Tab.
func (t *Tab) Hints() []kit.Hint {
	if t.broken != nil {
		return nil
	}
	return slices.DeleteFunc(t.list.Hints(), func(h kit.Hint) bool { return h.Action == tui.ActEnter })
}

// Close implements tui.Tab.
func (t *Tab) Close() { t.end() }

var _ tui.Tab = (*Tab)(nil)

// Back implements tui.Backer.
func (t *Tab) Back() bool {
	if t.broken != nil {
		return false
	}
	_, done := t.list.Act(kit.ActionBack)
	return done
}
