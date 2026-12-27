package compare

import (
	"cmp"
	"context"
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/treediff"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
)

const (
	actContents kit.ActionID = "compare.contents"

	// maxRows is how many entries the list holds. Another filter shows the others.
	maxRows = 20_000
)

// FolderTab compares two folders.
type FolderTab struct {
	shell *tui.Shell
	all   *Comparisons
	// at are the folders, left and right.
	at [2]fsys.Location

	// ctx ends with the tab, and end ends it.
	ctx context.Context
	end context.CancelFunc

	// asked counts what the tab has started; only answers to the last one are of use. stop ends it, nil while nothing
	// runs.
	asked int
	stop  context.CancelFunc
	// looks counts those started, and seen is the last one whose answer was taken. An older one tells less.
	looks, seen int
	// compared is nil until both hosts are reached. whole says that all folders were read, and checks that the work that
	// runs or ended last compares the content.
	compared      *treediff.Comparison
	whole, checks bool
	// stale says that qfiles has changed something in the folders since.
	stale bool
	err   error

	status treediff.Status
	filter int
	rows   []treediff.Entry
	total  int
	list   *kit.List
	// broken is why there is no list, which is a mistake in this package.
	broken error

	details bool
	about   facts
}

// filters are what the list can show. The first one is where it starts.
var filters = []struct {
	text kit.TextID
	of   []treediff.State
}{
	{textDifferences, []treediff.State{treediff.Maybe, treediff.Different, treediff.OnlyLeft, treediff.OnlyRight, treediff.Unread}},
	{textOnlyLeft, []treediff.State{treediff.OnlyLeft}},
	{textOnlyRight, []treediff.State{treediff.OnlyRight}},
	{textDifferent, []treediff.State{treediff.Maybe, treediff.Different}},
	{textUnread, []treediff.State{treediff.Unread}},
	{textEqual, []treediff.State{treediff.Same}},
}

// connected brings a comparison of hosts that were reached, and ended says that the work is over.
type (
	connected struct {
		asked    int
		compared *treediff.Comparison
	}
	ended struct {
		asked int
		err   error
	}
)

// looked is how far the comparison is. again says that the tab looks once more after a moment while it works.
type looked struct {
	asked, look, filter int
	again               bool
	status              treediff.Status
	rows                []treediff.Entry
	total               int
	took                time.Duration
}

func (c *Comparisons) openFolders(tui.Target) (tui.Tab, tea.Cmd) {
	t := &FolderTab{shell: c.shell, all: c, at: [2]fsys.Location{c.old, c.now}}
	t.ctx, t.end = context.WithCancel(context.Background())
	t.build()
	return t, t.load()
}

func folderActions() []tui.Action {
	on := func(a kit.Action, command string, priority int, explain kit.TextID, run func(*FolderTab) tea.Cmd) tui.Action {
		a.Pages, a.Explain = []string{string(KindFolders)}, explain
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Priority: priority, Run: func(t tui.Tab) tea.Cmd { return run(t.(*FolderTab)) }}
	}
	contents := on(kit.Action{ID: actContents, Level: kit.LevelLetter, DefaultKeys: []string{"="}, Help: textContents}, "compare contents", 1, textExplainContents, (*FolderTab).check)
	contents.Ready = func(t tui.Tab) kit.TextID { return t.(*FolderTab).cannotCheck() }
	take := on(tui.Standard(kit.ActionCopy), "copy from comparison", 2, textExplainCopy, (*FolderTab).copy)
	take.OnEntry = tui.EachEntry
	take.Ready = func(t tui.Tab) kit.TextID {
		if len(t.(*FolderTab).chosen()) == 0 {
			return textNoEntry
		}
		return ""
	}
	return []tui.Action{
		contents, take,
		on(tui.Standard(kit.ActionFilter), "next filter", 2, textExplainFilter, func(t *FolderTab) tea.Cmd { return t.show((t.filter + 1) % len(filters)) }),
		on(tui.Standard(kit.ActionInfo), "info", 3, textExplainDetails, func(t *FolderTab) tea.Cmd { t.details = !t.details; return t.describe() }),
		on(tui.Standard(kit.ActionReload), "compare folders again", 6, textExplainAgain, (*FolderTab).load),
	}
}

func (t *FolderTab) text(id kit.TextID, args ...any) string {
	return t.shell.Text().Lookup(id, args...)
}

// begin ends what runs and returns the context for what comes instead.
func (t *FolderTab) begin(checks bool) context.Context {
	t.halt()
	ctx, stop := context.WithCancel(t.ctx)
	t.stop, t.checks, t.err = stop, checks, nil
	t.asked++
	return ctx
}

func (t *FolderTab) halt() {
	if t.stop != nil {
		t.stop()
		t.stop = nil
	}
}

// load compares the folders, also once more.
func (t *FolderTab) load() tea.Cmd {
	ctx := t.begin(false)
	t.whole, t.stale, t.status = false, false, treediff.Status{}
	asked, connect, at := t.asked, t.all.connect, t.at
	return t.shell.For(t, func() tea.Msg {
		var sides [2]treediff.Side
		for i, one := range at {
			files, err := connect(ctx, one.Host)
			if err != nil {
				return ended{asked, &treediff.Error{Side: i, Err: err}}
			}
			sides[i] = treediff.Side{Files: files, Root: one.Path, Remote: !one.Local()}
		}
		return connected{asked, treediff.New(sides[treediff.Left], sides[treediff.Right])}
	})
}

// cannotCheck says why the content cannot be compared now, or "".
func (t *FolderTab) cannotCheck() kit.TextID {
	switch {
	case t.stop != nil:
		return textBusy
	case !t.whole:
		return textNotWhole
	case t.status.Open == 0:
		return textNoContent
	}
	return ""
}

func (t *FolderTab) check() tea.Cmd { return t.work(t.begin(true), t.compared.Check) }

// work runs one half of the comparison and shows meanwhile how far it is.
func (t *FolderTab) work(ctx context.Context, run func(context.Context) error) tea.Cmd {
	asked := t.asked
	return tea.Batch(t.shell.For(t, func() tea.Msg { return ended{asked, run(ctx)} }), t.look(true))
}

// look takes what is known by now. Sorting a large comparison takes time, so it happens beside the event loop.
func (t *FolderTab) look(again bool) tea.Cmd {
	if t.compared == nil {
		return nil
	}
	t.looks++
	compared, out := t.compared, looked{asked: t.asked, look: t.looks, filter: t.filter, again: again}
	return t.shell.For(t, func() tea.Msg {
		start := time.Now()
		out.status = compared.Status()
		out.rows, out.total = compared.Entries(maxRows, filters[out.filter].of...)
		out.took = time.Since(start)
		return out
	})
}

// show changes the filter.
func (t *FolderTab) show(filter int) tea.Cmd {
	t.filter = filter
	return t.look(false)
}

// Info implements tui.Tab.
func (t *FolderTab) Info() tui.Info {
	title, other := path.Base(t.at[treediff.Left].Path), path.Base(t.at[treediff.Right].Path)
	if other != title {
		title += ", " + other
	}
	return tui.Info{Target: tui.Target{Kind: KindFolders, Host: t.at[treediff.Left].Host, Path: t.at[treediff.Left].Path}, Title: title}
}

// Close implements tui.Tab.
func (t *FolderTab) Close() { t.end() }

// Input implements tui.Tab.
func (t *FolderTab) Input() kit.InputFocus {
	if t.broken != nil {
		return kit.InputNavigation
	}
	return t.list.Input()
}

// Hints implements tui.Tab.
func (t *FolderTab) Hints() []kit.Hint {
	var out []kit.Hint
	if t.stop != nil {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	}
	if t.broken != nil {
		return out
	}
	for _, h := range t.list.Hints() {
		if t.stop != nil && h.Action == kit.ActionBack {
			continue
		}
		if h.Action == tui.ActEnter && !t.list.Searching() {
			h.Label = textOpen
		}
		out = append(out, h)
	}
	return out
}

// Update implements tui.Tab.
func (t *FolderTab) Update(msg tea.Msg) tea.Cmd { return tea.Batch(t.handle(msg), t.describe()) }

func (t *FolderTab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case facts:
		if msg.path == t.about.path {
			t.about = msg
		}
	case tui.FoldersChanged:
		t.stale = t.stale || t.touched(msg)
	case tui.LanguageChanged:
		t.build()
	case tea.KeyPressMsg:
		if t.stop != nil && t.shell.Keys(KindFolders).Is(msg, kit.ActionBack, t.Input()) {
			return t.act(kit.ActionBack)
		}
		if t.broken == nil {
			return t.opened(t.list.Update(msg))
		}
	case tea.PasteMsg:
		if t.broken == nil {
			t.list.Paste(msg.Content)
		}
	case kit.ActionID:
		return t.act(msg)
	case kit.MouseResult:
		return t.mouse(msg)
	default:
		return t.follow(msg)
	}
	return nil
}

// follow takes what the work tells.
func (t *FolderTab) follow(msg tea.Msg) tea.Cmd {
	running := func(asked int) bool { return asked == t.asked && t.stop != nil }
	switch msg := msg.(type) {
	case connected:
		if running(msg.asked) {
			t.compared, t.about = msg.compared, facts{}
			return t.work(t.begin(false), msg.compared.Read)
		}
	case ended:
		if running(msg.asked) {
			t.halt()
			t.err, t.whole = msg.err, t.whole || msg.err == nil
			return t.look(false)
		}
	case tick:
		if running(msg.asked) {
			return t.look(true)
		}
	case looked:
		return t.take(msg)
	}
	return nil
}

func (t *FolderTab) take(msg looked) tea.Cmd {
	if msg.asked != t.asked {
		return nil
	}
	if msg.filter == t.filter && msg.look > t.seen {
		t.seen = msg.look
		t.status, t.rows, t.total = msg.status, msg.rows, msg.total
		t.fill()
	}
	if !msg.again || t.stop == nil {
		return nil
	}
	// A look at a large comparison costs more than one at a small one, and must not become all there is to do.
	return t.shell.For(t, tea.Tick(max(refresh, 10*msg.took), func(time.Time) tea.Msg { return tick{msg.asked} }))
}

func (t *FolderTab) act(id kit.ActionID) tea.Cmd {
	if id == kit.ActionBack && t.stop != nil {
		t.halt()
		return t.look(false)
	}
	if t.broken != nil {
		return nil
	}
	return t.opened(t.list.Act(id))
}

func (t *FolderTab) mouse(r kit.MouseResult) tea.Cmd {
	if n, ok := strings.CutPrefix(r.Item, filterItem); ok {
		if i, err := strconv.Atoi(n); err == nil {
			return t.show(i)
		}
		return nil
	}
	if t.broken != nil {
		return nil
	}
	if r.WheelSteps != 0 {
		t.list.Wheel(r.WheelSteps)
		return nil
	}
	tui.DropTicks(t.list, r)
	return t.opened(t.list.Click(r))
}

// PointAt implements tui.EntryPointer. A side that no longer has the entry makes it another one, since a copy would then
// take what lies on the other side.
func (t *FolderTab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	return tui.PointInList(t.list, r, func(id kit.ItemID) string {
		e, ok := t.entry(id)
		if !ok {
			return ""
		}
		return fmt.Sprintf("%q %q %t %t", t.on(treediff.Left, e), t.on(treediff.Right, e), e.State == treediff.OnlyLeft, e.State == treediff.OnlyRight)
	})
}

// touched reports whether the folders of c lie in one of the two that are compared.
func (t *FolderTab) touched(c tui.FoldersChanged) bool {
	for _, at := range t.at {
		if c.Has(at) {
			return true
		}
		below := tui.FoldersChanged{Below: &at}
		for place := range c.Places {
			if below.Has(place) {
				return true
			}
		}
	}
	return false
}

func idOf(e treediff.Entry) kit.ItemID { return kit.ItemID(strconv.Quote(e.Path)) }

// entry is the one with the ID.
func (t *FolderTab) entry(id kit.ItemID) (treediff.Entry, bool) {
	name, err := strconv.Unquote(string(id))
	if err != nil {
		return treediff.Entry{}, false
	}
	i, ok := slices.BinarySearchFunc(t.rows, name, func(e treediff.Entry, name string) int { return cmp.Compare(e.Path, name) })
	if !ok {
		return treediff.Entry{}, false
	}
	return t.rows[i], true
}

func (t *FolderTab) marked() (treediff.Entry, bool) {
	if t.broken != nil {
		return treediff.Entry{}, false
	}
	id, ok := t.list.Selected()
	if !ok {
		return treediff.Entry{}, false
	}
	return t.entry(id)
}

// chosen are the ticked entries, or the marked one.
func (t *FolderTab) chosen() []treediff.Entry {
	if t.broken != nil {
		return nil
	}
	var out []treediff.Entry
	for _, id := range t.list.Ticked() {
		if e, ok := t.entry(id); ok {
			out = append(out, e)
		}
	}
	if e, ok := t.marked(); ok && len(out) == 0 {
		out = append(out, e)
	}
	return out
}

// on is the place of an entry on one side.
func (t *FolderTab) on(side int, e treediff.Entry) fsys.Location {
	return fsys.Location{Host: t.at[side].Host, Path: path.Join(t.at[side].Path, e.Path)}
}

// opened opens the entry the list has chosen: how two files differ, or the folder an entry lies in.
func (t *FolderTab) opened(id kit.ItemID, _ bool) tea.Cmd {
	e, ok := t.entry(id)
	if !ok {
		return nil
	}
	if e.Files() && (e.State == treediff.Different || e.State == treediff.Maybe) {
		return t.all.Files(t.on(treediff.Left, e), t.on(treediff.Right, e))
	}
	side := treediff.Left
	if e.State == treediff.OnlyRight {
		side = treediff.Right
	}
	to := t.on(side, e)
	if !e.Modes[side].IsRegular() {
		// The path of a folder would open the folder itself.
		to.Path = path.Dir(to.Path)
	}
	return t.shell.Open(tui.Target{Kind: folder.Kind, Host: to.Host, Path: to.Path}, tui.InNewTab)
}

// copy holds the chosen entries for a folder. Where both sides have all of them, the person says which ones.
func (t *FolderTab) copy() tea.Cmd {
	chosen := t.chosen()
	has := func(side int, lacks treediff.State) bool {
		return !slices.ContainsFunc(chosen, func(e treediff.Entry) bool { return e.State == lacks })
	}
	left, right := has(treediff.Left, treediff.OnlyRight), has(treediff.Right, treediff.OnlyLeft)
	hold := func(side int) tea.Cmd {
		var paths []string
		for _, e := range chosen {
			paths = append(paths, t.on(side, e).Path)
		}
		t.all.shelf.Copy(t.shell, t.at[side].Host, paths)
		return nil
	}
	switch {
	case left && right:
		return t.shell.Pick(tui.Pick{Screen: "comparefolders/side", Title: textWhichSide, Empty: textNothingHere, Columns: []kit.Column{{Title: textSide}, {Title: textFolder, Flex: true}},
			Items: []kit.ListItem{{ID: "left", Cells: []string{t.text(textLeft), t.place(treediff.Left)}}, {ID: "right", Cells: []string{t.text(textRight), t.place(treediff.Right)}}},
			Open: func(id kit.ItemID) tea.Cmd {
				if id == "left" {
					return hold(treediff.Left)
				}
				return hold(treediff.Right)
			}})
	case left:
		return hold(treediff.Left)
	case right:
		return hold(treediff.Right)
	}
	t.shell.Notify(kit.MessageWarning, t.text(textBothSides))
	return nil
}
