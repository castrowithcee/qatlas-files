package usage

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	disk "github.com/castrowithcee/qatlas-files/internal/usage"
)

// refresh is how often the tab shows how far it is.
const refresh = 250 * time.Millisecond

// Tab shows what takes the room below one folder.
type Tab struct {
	shell *tui.Shell
	opts  Options
	// root is what was counted, absolute once files is set, and at the folder that shows, relative to it.
	root  fsys.Location
	at    string
	files fsys.FS

	// ctx ends with the tab, and end ends it.
	ctx context.Context
	end context.CancelFunc
	// asked counts the counts; only answers to the last one are of use. stop ends it, nil while none runs.
	asked int
	stop  context.CancelFunc
	// usage is nil until the host is reached. whole says that it came to its end, and sudo that it may read everything.
	usage       *disk.Usage
	whole, sudo bool
	err         error
	// looks counts those started, and seen is the last one whose answer was taken.
	looks, seen int

	status disk.Status
	shown  disk.Folder
	list   *kit.List
	// mark is the entry that gets the mark with the next answer.
	mark string
	// broken is why there is no list, which is a mistake in this package.
	broken error
	ascii  bool
	// trashed says that something went to the trash, and stale that something else changed here. telling is set while the
	// tab itself tells of a change.
	trashed, stale, telling bool
}

func newTab(s *tui.Shell, o Options, at fsys.Location) *Tab {
	t := &Tab{shell: s, opts: o, root: at}
	t.ctx, t.end = context.WithCancel(context.Background())
	t.build()
	return t
}

func (t *Tab) text(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

type (
	// reached brings the way to the host, and ended says that a count is over.
	reached struct {
		asked int
		files fsys.FS
		root  string
	}
	ended struct {
		asked int
		err   error
	}
	// tick says that it is time to look again.
	tick struct{ asked int }
)

// looked is what one folder holds by now. again says that the tab looks once more after a moment while it counts.
type looked struct {
	asked, look int
	again       bool
	at          string
	found       bool
	folder      disk.Folder
	status      disk.Status
	took        time.Duration
}

// count counts everything, also once more. What shows stays until the first answer.
func (t *Tab) count(sudo bool) tea.Cmd {
	t.halt()
	ctx, stop := context.WithCancel(t.ctx)
	t.stop, t.sudo, t.err, t.whole, t.trashed, t.stale = stop, sudo, nil, false, false, false
	t.asked++
	asked, connect, root := t.asked, t.opts.Connect, t.root
	return t.shell.For(t, func() tea.Msg {
		files, err := connect(ctx, root.Host)
		if err == nil {
			root.Path, err = fsys.Absolute(ctx, files, root.Path)
		}
		if err != nil {
			return ended{asked, err}
		}
		return reached{asked, files, root.Path}
	})
}

func (t *Tab) halt() {
	if t.stop != nil {
		t.stop()
		t.stop = nil
	}
}

func (t *Tab) running(asked int) bool { return asked == t.asked && t.stop != nil }

// start counts on a host that was reached.
func (t *Tab) start(msg reached) tea.Cmd {
	ctx, stop := context.WithCancel(t.ctx)
	t.halt()
	t.stop, t.files, t.root.Path, t.usage = stop, msg.files, msg.root, disk.New()
	u, tree := t.usage, disk.Tree{Files: msg.files, Root: msg.root, Remote: !t.root.Local(), All: t.sudo}
	return tea.Batch(t.shell.For(t, func() tea.Msg { return ended{msg.asked, u.Read(ctx, tree)} }), t.look(true))
}

// look takes what is known by now of the folder that shows. Sorting a large one takes time, so it happens beside the event
// loop.
func (t *Tab) look(again bool) tea.Cmd {
	if t.usage == nil {
		return nil
	}
	t.looks++
	u, out := t.usage, looked{asked: t.asked, look: t.looks, again: again, at: t.at}
	return t.shell.For(t, func() tea.Msg {
		start := time.Now()
		out.status = u.Status()
		out.folder, out.found = u.Folder(out.at)
		out.took = time.Since(start)
		return out
	})
}

func (t *Tab) take(msg looked) tea.Cmd {
	if msg.asked != t.asked {
		return nil
	}
	if msg.at == t.at && msg.look > t.seen {
		t.seen, t.status = msg.look, msg.status
		if !msg.found && !t.running(msg.asked) && t.at != "" {
			// What showed is gone since the last count.
			return t.enter("", "")
		}
		t.shown = msg.folder
		t.fill()
	}
	if !msg.again || !t.running(msg.asked) {
		return nil
	}
	return t.shell.For(t, tea.Tick(max(refresh, 10*msg.took), func(time.Time) tea.Msg { return tick{msg.asked} }))
}

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	name := path.Base(t.root.Path)
	if t.root.Path == "" {
		name = "~"
	}
	return tui.Info{Target: tui.Target{Kind: Kind, Host: t.root.Host, Path: t.root.Path}, Title: t.text(textTitle, name), Place: t.place("")}
}

// place is the path of an entry of the folder that shows, or that of the folder for "".
func (t *Tab) place(name string) string {
	if t.files == nil {
		return t.root.Path
	}
	return path.Join(t.root.Path, t.at, name)
}

// Close implements tui.Tab.
func (t *Tab) Close() { t.end() }

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	if t.broken != nil {
		return kit.InputNavigation
	}
	return t.list.Input()
}

// Hints implements tui.Tab.
func (t *Tab) Hints() []kit.Hint {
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
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case reached:
		if t.running(msg.asked) {
			return t.start(msg)
		}
	case ended:
		if t.running(msg.asked) {
			t.halt()
			t.err, t.whole = msg.err, msg.err == nil
			return t.look(false)
		}
	case tick:
		if t.running(msg.asked) {
			return t.look(true)
		}
	case looked:
		return t.take(msg)
	case tui.FoldersChanged:
		t.stale = t.stale || !t.telling && t.touched(msg)
	case tui.LanguageChanged:
		t.build()
	default:
		return t.input(msg)
	}
	return nil
}

func (t *Tab) input(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok && t.stop != nil && t.shell.Keys(Kind).Is(key, kit.ActionBack, t.Input()) {
		msg = kit.ActionBack
	}
	if msg == tea.Msg(kit.ActionBack) && t.stop != nil {
		t.halt()
		return t.look(false)
	}
	if t.broken != nil {
		return nil
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return t.opened(t.list.Update(msg))
	case tea.PasteMsg:
		t.list.Paste(msg.Content)
	case kit.ActionID:
		return t.opened(t.list.Act(msg))
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.list.Wheel(msg.WheelSteps)
			return nil
		}
		tui.DropTicks(t.list, msg)
		return t.opened(t.list.Click(msg))
	}
	return nil
}

// PointAt implements tui.EntryPointer. The sum of the smaller entries is none.
func (t *Tab) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	return tui.PointInList(t.list, r, func(id kit.ItemID) string {
		e, ok := t.entry(id)
		if !ok {
			return ""
		}
		return fmt.Sprintf("%q %q", t.root.Host, t.place(e.Name))
	})
}

// touched reports whether c is about a folder below the root.
func (t *Tab) touched(c tui.FoldersChanged) bool {
	below := tui.FoldersChanged{Below: &t.root}
	for at := range c.Places {
		if below.Has(at) {
			return true
		}
	}
	return c.Has(t.root)
}

// entry is the one with the ID. The sum of the smaller ones is none.
func (t *Tab) entry(id kit.ItemID) (disk.Entry, bool) {
	name, err := strconv.Unquote(string(id))
	i := slices.IndexFunc(t.shown.Entries, func(e disk.Entry) bool { return e.Name == name })
	if err != nil || name == "" || i < 0 {
		return disk.Entry{}, false
	}
	return t.shown.Entries[i], true
}

// opened goes into a folder, or shows a file in its folder.
func (t *Tab) opened(id kit.ItemID, _ bool) tea.Cmd {
	if id == "" {
		return nil
	}
	e, ok := t.entry(id)
	switch {
	case !ok:
		t.shell.Notify(kit.MessageStatus, t.text(textOnlySum))
	case e.Dir:
		return t.enter(path.Join(t.at, e.Name), "")
	default:
		return t.shell.Open(tui.Target{Kind: folder.Kind, Host: t.root.Host, Path: t.place(e.Name)}, tui.InNewTab)
	}
	return nil
}

// enter shows another folder of the count and marks an entry there.
func (t *Tab) enter(at, mark string) tea.Cmd {
	// The names of the folder before must not stand for entries of this one, such as for a key that comes first.
	t.at, t.mark, t.shown = at, mark, disk.Folder{}
	t.list.SetFilter("")
	t.fill()
	if err := t.list.SetTicked(nil); err != nil {
		t.broken = err
	}
	return t.look(false)
}

func (t *Tab) cannotLeave() kit.TextID {
	if t.at == "" {
		return textTop
	}
	return ""
}

func (t *Tab) leave() tea.Cmd {
	up := path.Dir(t.at)
	if up == "." {
		up = ""
	}
	return t.enter(up, path.Base(t.at))
}

func (t *Tab) cannotSudo() kit.TextID {
	switch {
	case t.stop != nil:
		return textBusy
	case t.status.Unreadable == 0 || t.sudo || t.files == nil || !t.files.Can(fsys.CanRoot):
		return t.rights(textNoSudo)
	}
	return ""
}

// rights is the text id for the rights the host has beyond those of the user.
func (t *Tab) rights(id kit.TextID) kit.TextID {
	return tui.RightsText(t.files != nil && t.files.Can(fsys.WindowsNames), id)
}

// chosen are the names of the ticked entries, or of the marked one.
func (t *Tab) chosen() []string {
	if t.broken != nil {
		return nil
	}
	ids := t.list.Ticked()
	if len(ids) == 0 {
		if id, ok := t.list.Selected(); ok {
			ids = append(ids, id)
		}
	}
	var out []string
	for _, id := range ids {
		if e, ok := t.entry(id); ok {
			out = append(out, e.Name)
		}
	}
	return out
}

func (t *Tab) cannotDelete() kit.TextID {
	switch {
	case t.stop != nil:
		return textBusy
	case len(t.chosen()) == 0:
		return textNoEntry
	}
	return ""
}

// delete puts the chosen entries into the trash and takes them out of the sums once they are there.
func (t *Tab) delete() tea.Cmd {
	at, shell, names := t.at, t.shell, t.chosen()
	var paths []string
	for _, name := range names {
		paths = append(paths, t.place(name))
	}
	dir := fsys.Location{Host: t.root.Host, Path: t.place("")}
	work := fileops.NewDeletion(fileops.DeleteSpec{Host: t.root.Host, Paths: paths, Connect: t.opts.Connect, Journal: t.opts.Journal, Ask: folder.AskNoTrash(shell)})
	t.opts.Jobs.Add(jobs.Spec{
		Title: func() string { return folder.DeleteTitle(shell, paths) }, Hosts: []string{t.root.Host}, Run: work.Run,
		Ended: func(jobs.Status) {
			gone, trashed := work.Gone()
			shell.Post(func() tea.Cmd { return t.removed(at, dir, gone, trashed) })
		},
	})
	if err := t.list.SetTicked(nil); err != nil {
		t.broken = err
	}
	return nil
}

func (t *Tab) removed(at string, dir fsys.Location, gone []string, trashed bool) tea.Cmd {
	for _, name := range gone {
		t.usage.Remove(path.Join(at, path.Base(name)))
	}
	t.trashed = t.trashed || trashed
	t.telling = true
	told := t.shell.Tell(tui.FoldersChanged{Places: map[fsys.Location]bool{dir: true}})
	t.telling = false
	return tea.Batch(told, t.look(false))
}
