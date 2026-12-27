package search

import (
	"cmp"
	"context"
	"io/fs"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/search"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	// maxRows is how many results the list holds. Nobody goes through more; another letter helps.
	maxRows = 1000
	// refresh is how often the list takes what was read meanwhile.
	refresh = 150 * time.Millisecond
	// openTime is how long a host may take to say what a result is.
	openTime = 10 * time.Second
	// previewFrom is the width from which the preview has room.
	previewFrom = 100
)

// Tab searches below one folder.
type Tab struct {
	shell *tui.Shell
	opts  Options
	// at is the root, absolute once files is set.
	at    fsys.Location
	files fsys.FS
	err   error

	query input
	// typing says that keys go to the query and not to the list.
	typing      bool
	hidden, all bool
	list        results
	total       int

	index  *search.Index
	status search.Status
	finder *search.Finder
	// stopReading ends what opens or reads the tree, and stopFinding the matching that runs, nil for none.
	stopReading, stopFinding context.CancelFunc
	// reads counts the trees read, and stopped says that the person ended the last one early.
	reads   int
	stopped bool

	previews bool
	preview  aside
	width    int
}

func newTab(s *tui.Shell, o Options, at fsys.Location) *Tab {
	return &Tab{shell: s, opts: o, at: at, typing: true, previews: true, stopReading: func() {}}
}

func (t *Tab) text(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

// opened is the answer to open.
type opened struct {
	files fsys.FS
	root  string
	err   error
}

// found is the answer to find.
type found struct {
	reads  int
	query  string
	hits   search.Hits
	status search.Status
	ok     bool
}

// tick says that it is time to look for more.
type tick struct{ reads int }

// open connects to the host and finds the root.
func (t *Tab) open() tea.Cmd {
	ctx, stop := context.WithCancel(context.Background())
	t.stopReading, t.err = stop, nil
	return t.shell.For(t, openRoot(ctx, t.opts.Connect, t.at))
}

func openRoot(ctx context.Context, connect func(context.Context, string) (fsys.FS, error), at fsys.Location) tea.Cmd {
	return func() tea.Msg {
		files, err := connect(ctx, at.Host)
		if err == nil && !path.IsAbs(at.Path) {
			var home string
			home, err = files.Home(ctx)
			at.Path = path.Join(home, at.Path)
		}
		return opened{files, at.Path, err}
	}
}

// again reads the tree anew.
func (t *Tab) again() tea.Cmd {
	if t.files == nil {
		return t.open()
	}
	return t.read()
}

// read starts to read the tree. The results so far stay until the first new ones come.
func (t *Tab) read() tea.Cmd {
	if t.files == nil {
		return nil
	}
	t.stopReading()
	ctx, stop := context.WithCancel(context.Background())
	t.stopReading, t.stopped, t.status = stop, false, search.Status{}
	t.reads++
	t.index = search.Read(ctx, search.Tree{Files: t.files, Root: t.at.Path, Remote: t.at.Host != "", Hidden: t.hidden, All: t.all})
	t.finder = search.NewFinder(t.index, maxRows)
	return t.find()
}

// find matches the query in the background, one run at a time, since a Finder is for one.
func (t *Tab) find() tea.Cmd {
	if t.stopFinding != nil {
		t.stopFinding() // its answer starts the next one
		return nil
	}
	ctx, stop := context.WithCancel(context.Background())
	t.stopFinding = stop
	index, finder, answer := t.index, t.finder, found{reads: t.reads, query: t.query.String()}
	return t.shell.For(t, func() tea.Msg {
		answer.status = index.Status() // before the look, so that the end of the tree means that all of it was seen
		answer.hits, answer.ok = finder.Find(ctx, answer.query)
		return answer
	})
}

func (t *Tab) found(msg found) tea.Cmd {
	t.stopFinding()
	t.stopFinding = nil
	if !msg.ok || msg.reads != t.reads || msg.query != t.query.String() {
		return t.find()
	}
	rows := make([]row, len(msg.hits.Best))
	for i, h := range msg.hits.Best {
		rows[i] = row{path: h.Path, dir: h.Dir, text: h.Path, marks: search.Marks(h.Path, msg.query)}
		if h.Dir {
			rows[i].text += "/"
		}
	}
	t.list.set(rows)
	t.total, t.status = msg.hits.Total, msg.status
	if t.status.Done {
		return nil
	}
	reads := t.reads
	return t.shell.For(t, tea.Tick(refresh, func(time.Time) tea.Msg { return tick{reads} }))
}

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	name := path.Base(t.at.Path)
	if t.at.Path == "" {
		name = "~"
	}
	return tui.Info{Target: tui.Target{Kind: Kind, Host: t.at.Host, Path: t.at.Path}, Title: t.text(textTitle, name), Place: cmp.Or(t.at.Path, "~")}
}

// Selected implements tui.Selector.
func (t *Tab) Selected() (tui.Target, bool) {
	r, ok := t.list.marked()
	return t.target(r), ok
}

// Close implements tui.Tab.
func (t *Tab) Close() {
	t.stopReading()
	if t.stopFinding != nil {
		t.stopFinding()
	}
	t.preview.Clear()
}

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	if t.typing {
		return kit.InputText
	}
	return kit.InputNavigation
}

// Hints implements tui.Tab.
func (t *Tab) Hints() []kit.Hint {
	out := []kit.Hint{{Action: tui.ActEnter, Label: textOpen, Priority: 1}}
	if t.reading() {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	}
	if t.typing {
		return append(out, kit.Hint{Action: tui.ActNext, Label: textToList})
	}
	return append(out, kit.Hint{Action: kit.ActionSearch, Label: textToQuery})
}

// reading reports whether the tree is still read.
func (t *Tab) reading() bool { return t.err == nil && !t.stopped && !t.status.Done }

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd { return tea.Batch(t.handle(msg), t.look()) }

func (t *Tab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case opened:
		if msg.err != nil {
			t.err = msg.err
			return nil
		}
		t.files, t.at.Path = msg.files, msg.root
		return t.read()
	case found:
		return t.found(msg)
	case tick:
		if msg.reads == t.reads && t.stopFinding == nil {
			return t.find()
		}
	case leads:
		if msg.folder {
			msg.to.Kind = t.opts.Folder
		}
		return t.shell.Open(msg.to, tui.Here)
	case viewer.Previewed:
		t.preview.Take(msg)
	case tea.KeyPressMsg:
		return t.key(msg)
	case tea.PasteMsg:
		if t.typing {
			t.query.insert(msg.Content)
			return t.changed()
		}
	case kit.ActionID:
		return t.act(msg)
	case kit.MouseResult:
		return t.mouse(msg)
	}
	return nil
}

// changed follows an edit of the query.
func (t *Tab) changed() tea.Cmd {
	t.list.chosen = false
	if t.index == nil {
		return nil
	}
	return t.find()
}

// listKeys are the keys that move in the list. Those in the second group edit the query while it is typed.
var (
	listKeys    = []kit.ActionID{tui.ActEnter, tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActNext, tui.ActPrevious, kit.ActionBack}
	listOnlyKey = []kit.ActionID{tui.ActFirst, tui.ActLast, kit.ActionSearch}
)

func (t *Tab) key(msg tea.KeyPressMsg) tea.Cmd {
	keys := t.shell.Keys(Kind)
	for _, id := range listKeys {
		if keys.Is(msg, id, t.Input()) {
			return t.act(id)
		}
	}
	if !t.typing {
		for _, id := range listOnlyKey {
			if keys.Is(msg, id, t.Input()) {
				return t.act(id)
			}
		}
		return nil
	}
	before := t.query.String()
	var cmds []tea.Cmd
	if copied := t.query.key(msg, t.shell.Copied); copied != "" {
		cmds = append(cmds, t.shell.Copy(copied))
	}
	if t.query.String() != before {
		cmds = append(cmds, t.changed())
	}
	return tea.Batch(cmds...)
}

func (t *Tab) act(id kit.ActionID) tea.Cmd {
	switch id {
	case tui.ActEnter:
		return t.openMarked()
	case tui.ActNext, tui.ActPrevious:
		t.typing = !t.typing
	case kit.ActionSearch:
		t.typing = true
	case kit.ActionBack:
		if t.reading() {
			t.stopReading()
			t.stopped = true
			return nil
		}
		t.typing = false
	default:
		t.list.act(id)
	}
	return nil
}

// leads says what a result turned out to be.
type leads struct {
	to     tui.Target
	folder bool
}

// openMarked opens the marked result. Only the host knows whether a link leads to a folder.
func (t *Tab) openMarked() tea.Cmd {
	r, ok := t.list.marked()
	if !ok {
		if t.list.lost != "" {
			t.shell.Notify(kit.MessageWarning, t.text(textGone))
		}
		return nil
	}
	to, files := t.target(r), t.files
	if r.dir {
		return t.shell.Open(to, tui.Here)
	}
	return t.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), openTime)
		defer stop()
		info, err := files.Stat(ctx, to.Path)
		return leads{to, err == nil && info.Mode.IsDir()}
	})
}

// PointAt implements tui.EntryPointer.
func (t *Tab) PointAt(r kit.MouseResult) (tui.Pointed, bool) { return t.list.pointAt(r, t.at) }

func (t *Tab) mouse(r kit.MouseResult) tea.Cmd {
	if r.WheelSteps != 0 {
		t.list.move(r.WheelSteps)
		return nil
	}
	if r.Action == kit.ActionSearch {
		t.typing = true
		return nil
	}
	i, ok := t.list.clicked(r)
	if !ok {
		return nil
	}
	t.typing = false
	t.list.move(i - t.list.mark)
	if r.Double {
		return t.act(tui.ActEnter)
	}
	return nil
}

// columns are the widths of the list and of the preview, 0 where it does not show.
func columns(width int, previews bool) (list, preview int) {
	if previews && width >= previewFrom {
		preview = width * 2 / 5
		return width - preview - 1, preview
	}
	return width, 0
}

// look lets the preview follow the marked result.
func (t *Tab) look() tea.Cmd {
	r, ok := t.list.marked()
	if _, width := columns(t.width, t.previews); !ok || width == 0 {
		t.preview.Clear()
		return nil
	}
	loc := fsys.Location{Host: t.at.Host, Path: path.Join(t.at.Path, r.path)}
	// The search knows no more than the name, and what may be a link is looked at first.
	return t.shell.For(t, t.preview.Show(t.files, loc, fsys.Info{Mode: fs.ModeSymlink}))
}

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	t.width = r.Width
	label := " " + t.text(textQuery) + " "
	field := max(r.Width-ansi.StringWidth(label)-1, 1)
	lines := []string{r.Styles.Render(kit.StyleTitle, label) + t.query.draw(r.Styles, field, t.typing), t.state(r.Styles, r.Width), ""}
	targets := []kit.Target{{Rect: kit.Rect{Width: r.Width, Height: 1}, Action: kit.ActionSearch, Item: "query"}}
	if t.err != nil {
		for _, line := range fileinfo.Wrap(t.text(textFailed, fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), t.err)), max(r.Width-2, 1)) {
			lines = append(lines, " "+line)
		}
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), targets
	}
	width, preview := columns(r.Width, t.previews)
	height := max(r.Height-len(lines), 1)
	rows, inner := t.list.draw(r.Styles, width, height)
	targets = append(targets, kit.OffsetTargets(inner, 0, len(lines))...)
	return strings.Join(append(lines, t.preview.beside(r.Styles, t.shell, rows, width, preview, height)...), "\n"), targets
}

// aside is the preview beside the rows of a list.
type aside struct{ viewer.Preview }

// beside puts the preview in width cells, 0 for none, next to rows of the width list.
func (a *aside) beside(styles kit.Styles, s *tui.Shell, rows []string, list, width, height int) []string {
	if width == 0 {
		return rows
	}
	beside := a.Draw(s, styles, s.Text(), s.Hosts(), width-1, height)
	border := "│"
	if styles.Charset() == kit.CharsetASCII {
		border = "|"
	}
	lines := make([]string, height)
	for y := range lines {
		left, right := "", ""
		if y < len(rows) {
			left = rows[y]
		}
		if y < len(beside) {
			right = beside[y]
		}
		lines[y] = kit.Pad(left, list) + styles.Render(kit.StyleHint, border) + " " + right
	}
	return lines
}

// state is the line under the query: how many results there are and how much of the tree was read.
func (t *Tab) state(styles kit.Styles, width int) string {
	var parts []string
	switch {
	case t.err != nil:
		return ""
	case t.files == nil:
		parts = append(parts, t.text(textOpening, t.shell.HostName(t.at.Host)))
	default:
		parts = append(parts, t.text(textCount, t.total, t.status.Entries))
	}
	if t.total > maxRows {
		parts = append(parts, t.text(textFirst, maxRows))
	}
	for _, with := range []struct {
		on   bool
		text kit.TextID
	}{{t.hidden, textWithHidden}, {t.all, textWithAll}} {
		if with.on {
			parts = append(parts, t.text(with.text))
		}
	}
	style := kit.StyleHint
	warn := func(text string) { style, parts = kit.StyleWarn, append(parts, text) }
	switch {
	case t.status.Cut:
		warn(t.text(textCut))
	case t.status.Err != nil && !t.stopped:
		warn(t.text(textBroken, fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), t.status.Err)))
	case t.stopped:
		warn(t.text(textStopped))
	case t.files != nil && !t.status.Done:
		parts = append(parts, t.text(textReading))
	}
	if t.status.Unreadable > 0 {
		parts = append(parts, t.text(textUnreadable, t.status.Unreadable))
	}
	return " " + styles.Render(style, styles.Truncate(kit.Escape(strings.Join(parts, " · ")), max(width-1, 0)))
}
