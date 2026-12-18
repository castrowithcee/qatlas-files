package viewer

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// sidestep is how many columns one key moves the text sideways.
const sidestep = 8

// Tab shows one file.
type Tab struct {
	shell *tui.Shell
	opts  Options
	at    tui.Target

	// ctx ends with the tab, and stop ends it.
	ctx  context.Context
	stop context.CancelFunc

	files fsys.FS
	// info describes what the path leads to, with the target of a link. It is set once found.
	info  fsys.Info
	found bool
	// archived says that the file lies in an archive.
	archived bool
	// visited says that Visit has heard of the file.
	visited bool
	err     error

	page pager
	// pending is a match to show once the file is open, nil for none.
	pending  *excerpt.Span
	language string
	details  bool
	// bytes shows the file as bytes although it looks like text.
	bytes bool

	// asked counts the requests for a part of the file; only the last answer is of use. loading ends it, nil while
	// none runs.
	asked   int
	loading context.CancelFunc
	// follow counts up with every start and end of following, which is on while it is odd.
	follow int

	query  string
	hunt   int
	hunted float64
	// hunting ends the search, nil while none runs.
	hunting context.CancelFunc
}

// goal says where the screen goes with a new part of the file.
type goal struct {
	how goalKind
	off int64
	// match is the one to show for goalMatch.
	match excerpt.Span
}

type goalKind uint8

const (
	goalStay goalKind = iota
	goalEnd
	goalPlace
	goalMatch
)

type opened struct {
	asked int
	// path is the absolute one, "" where the host cannot be reached.
	path  string
	files fsys.FS
	info  fsys.Info
	ex    *excerpt.Excerpt
	err   error

	archived bool
}

type loaded struct {
	asked int
	ex    *excerpt.Excerpt
	goal  goal
	err   error
}

type colored struct {
	ex     *excerpt.Excerpt
	colors [][]kit.TextSpan
	name   string
}

type looked struct {
	follow   int
	from, ex *excerpt.Excerpt
	replaced bool
	err      error
}

func newTab(s *tui.Shell, o Options, at tui.Target) *Tab {
	t := &Tab{shell: s, opts: o, at: at, page: pager{numbers: true}}
	t.ctx, t.stop = context.WithCancel(context.Background())
	return t
}

func (t *Tab) text(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

func (t *Tab) source() excerpt.Source { return excerpt.Source{Files: t.files, Path: t.at.Path} }

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	return tui.Info{Target: t.at, Title: path.Base(t.at.Path), Place: t.at.Path}
}

// ReadOnly implements tui.ReadOnly.
func (t *Tab) ReadOnly() bool { return t.archived }

// Close implements tui.Tab.
func (t *Tab) Close() { t.stop() }

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus { return kit.InputNavigation }

// Hints implements tui.Tab.
func (t *Tab) Hints() []kit.Hint {
	var out []kit.Hint
	if t.loading != nil || t.hunting != nil || t.following() {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	}
	if t.page.ex != nil {
		out = append(out, kit.Hint{Action: kit.ActionSearch, Label: kit.TextKeySearch, Priority: 2})
	}
	return out
}

// begin starts a request for a part of the file, which ends the one before.
func (t *Tab) begin() (context.Context, int) {
	t.stopLoading()
	ctx, stop := context.WithCancel(t.ctx)
	t.loading = stop
	t.asked++
	return ctx, t.asked
}

func (t *Tab) stopLoading() {
	if t.loading != nil {
		t.loading()
		t.loading = nil
	}
}

// open looks what the path leads to and reads the start of a regular file. Anything else stays closed, since
// opening a device can already have an effect.
func (t *Tab) open() tea.Cmd {
	t.err = nil
	ctx, asked := t.begin()
	at, connect := t.at, t.opts.Connect
	return t.shell.For(t, func() tea.Msg {
		ctx, end := fsys.AsOne(ctx)
		defer end()
		out := opened{asked: asked}
		if out.files, out.err = connect(ctx, at.Host); out.err != nil {
			return out
		}
		if out.path, out.err = fsys.Absolute(ctx, out.files, at.Path); out.err != nil {
			return out
		}
		if out.info, out.err = describe(ctx, out.files, out.path); out.err != nil || !out.info.Mode.IsRegular() {
			return out
		}
		out.archived = fsys.ArchiveOf(ctx, out.files, out.path) != ""
		out.ex, out.err = excerpt.Source{Files: out.files, Path: out.path}.Around(ctx, 0)
		return out
	})
}

// describe is what name leads to, with the target where name is a link.
func describe(ctx context.Context, files fsys.FS, name string) (fsys.Info, error) {
	info, err := files.Lstat(ctx, name)
	if err != nil || info.Mode.Type() != fs.ModeSymlink {
		return info, err
	}
	link := info.Link
	info, err = files.Stat(ctx, name)
	info.Link = link
	return info, err
}

// load reads the part of the file where to shows.
func (t *Tab) load(to goal) tea.Cmd {
	ctx, asked := t.begin()
	s, off := t.source(), to.off
	if to.how == goalStay {
		off = t.page.top
	}
	return t.shell.For(t, func() tea.Msg {
		out := loaded{asked: asked, goal: to}
		if to.how == goalEnd {
			out.ex, out.err = s.Tail(ctx)
		} else {
			out.ex, out.err = s.Around(ctx, off)
		}
		return out
	})
}

// fill loads more where the screen comes close to the edge of what is known.
func (t *Tab) fill() tea.Cmd {
	if t.loading != nil || !t.page.wants() {
		return nil
	}
	return t.load(goal{how: goalStay})
}

// take shows a new part of the file.
func (t *Tab) take(ex *excerpt.Excerpt, to goal) tea.Cmd {
	old := t.page.ex
	t.page.show(ex)
	t.info.Size, t.info.ModTime = ex.Info.Size, ex.Info.ModTime
	switch to.how {
	case goalEnd:
		t.page.toEnd()
	case goalPlace:
		t.page.toPlace(to.off, 0)
	case goalMatch:
		t.page.toMatch(to.match)
	}
	// Only the size has changed where the new part holds the same bytes.
	if old != nil && len(old.Data) > 0 && len(ex.Data) > 0 && &old.Data[0] == &ex.Data[0] && t.page.colors != nil {
		return t.fill()
	}
	name := t.at.Path
	return tea.Batch(t.fill(), t.shell.For(t, func() tea.Msg {
		return colored{ex: ex, colors: colors.Highlight(name, string(ex.Data)), name: colors.Language(name, string(ex.Data))}
	}))
}

// jump goes to a place, at once where it is known already.
func (t *Tab) jump(to goal) tea.Cmd {
	if to.how == goalEnd || !t.page.holds(to.off) {
		return t.load(to)
	}
	if to.how == goalMatch {
		t.page.toMatch(to.match)
	} else {
		t.page.toPlace(to.off, 0)
	}
	return t.fill()
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case opened:
		return t.receiveFile(msg)
	case loaded:
		return t.receive(msg)
	case colored:
		if msg.ex == t.page.ex {
			t.page.colors = msg.colors
			// A part from the middle lacks the line that names the interpreter.
			if msg.name != "" || msg.ex.Start == 0 {
				t.language = msg.name
			}
		}
	case looked:
		return t.grown(msg)
	case progress:
		return t.hear(msg)
	case tui.Resized:
		return t.fill()
	case tea.KeyPressMsg:
		return t.key(msg)
	case kit.ActionID:
		return t.act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.page.move(msg.WheelSteps * kit.WheelTextLines)
			return t.fill()
		}
	}
	return nil
}

func (t *Tab) receiveFile(msg opened) tea.Cmd {
	if msg.asked != t.asked || t.loading == nil {
		return nil
	}
	t.stopLoading()
	if msg.path != "" {
		at := t.at
		at.Path = msg.path
		if cmd, gone := t.shell.Settle(t, at); gone {
			return cmd
		}
		t.at = at
	}
	t.files, t.err = msg.files, msg.err
	loc := fsys.Location{Host: t.at.Host, Path: t.at.Path}
	if t.err != nil {
		if errors.Is(t.err, fsys.ErrNotExist) && t.opts.Missing != nil {
			return t.opts.Missing(loc)
		}
		return nil
	}
	t.info, t.found, t.archived = msg.info, true, msg.archived
	if msg.ex == nil {
		return nil
	}
	t.page.hex = t.bytes || excerpt.Binary(msg.ex.Data)
	cmd := t.take(msg.ex, goal{})
	if !t.visited && t.opts.Visit != nil {
		t.visited = true
		cmd = tea.Batch(cmd, t.opts.Visit(loc))
	}
	if t.pending != nil {
		cmd = tea.Batch(cmd, t.ShowMatch(*t.pending))
		t.pending = nil
	}
	return cmd
}

// ShowMatch goes to a part of the file that something else has found. It may be empty.
func (t *Tab) ShowMatch(m excerpt.Span) tea.Cmd {
	if t.page.ex == nil {
		t.pending = &m
		return nil
	}
	t.page.needle = nil
	return t.jump(goal{how: goalMatch, off: m.Start, match: m})
}

func (t *Tab) receive(msg loaded) tea.Cmd {
	if msg.asked != t.asked || t.loading == nil {
		return nil
	}
	t.stopLoading()
	if msg.err != nil {
		t.complain(msg.err)
		return nil
	}
	return t.take(msg.ex, msg.goal)
}

// reload opens the file again and keeps the place.
func (t *Tab) reload() tea.Cmd {
	if t.page.ex == nil {
		return t.open()
	}
	return t.load(goal{how: goalStay})
}

// ShowBytes shows the file as bytes, at once or when it is open.
func (t *Tab) ShowBytes() tea.Cmd {
	t.bytes = true
	if t.page.ex == nil || t.page.hex {
		return nil
	}
	t.page.toggle(&t.page.hex)
	return t.fill()
}

func (t *Tab) toggleInfo() tea.Cmd { t.details = !t.details; return nil }

func (t *Tab) following() bool { return t.follow%2 == 1 }

// toggleFollow goes to the end and keeps up with it as the file grows.
func (t *Tab) toggleFollow() tea.Cmd {
	t.follow++
	if !t.following() {
		return nil
	}
	return tea.Batch(t.load(goal{how: goalEnd}), t.look())
}

// look reads what is new after a while.
func (t *Tab) look() tea.Cmd {
	ctx, s, every := fsys.Quiet(t.ctx), t.source(), t.opts.Every
	out := looked{follow: t.follow, from: t.page.ex}
	return t.shell.For(t, func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(every):
		}
		out.ex, out.replaced, out.err = s.Follow(ctx, out.from)
		// While a log is turned over, its name is gone or its content cut for a moment.
		if errors.Is(out.err, fsys.ErrNotExist) || errors.Is(out.err, fsys.ErrChanged) {
			out.err = nil
		}
		return out
	})
}

func (t *Tab) grown(msg looked) tea.Cmd {
	if msg.follow != t.follow {
		return nil
	}
	if msg.err != nil {
		t.follow++
		t.shell.Notify(kit.MessageError, t.text(textFollowEnded, strings.Join(strings.Fields(t.reason(msg.err)), " ")))
		return nil
	}
	// Another part of the file may have come meanwhile; the next look starts from that.
	if msg.ex == nil || msg.from != t.page.ex {
		return t.look()
	}
	to := goal{}
	if msg.replaced {
		t.stopHunt()
		t.page.ex, t.page.match = nil, excerpt.Span{}
		t.page.hex = excerpt.Binary(msg.ex.Data)
		t.shell.Notify(kit.MessageStatus, t.text(textReplaced))
	}
	if msg.replaced || t.page.atEnd() {
		to.how = goalEnd
	}
	// A part that still loads belongs to a place someone has gone to.
	return tea.Batch(t.take(msg.ex, to), t.look())
}

func (t *Tab) key(msg tea.KeyPressMsg) tea.Cmd {
	keys := t.shell.Keys(Kind)
	for _, id := range []kit.ActionID{tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActFirst, tui.ActLast,
		tui.ActLeft, tui.ActRight, kit.ActionSearch, kit.ActionBack} {
		if keys.Is(msg, id, kit.InputNavigation) {
			return t.act(id)
		}
	}
	return nil
}

func (t *Tab) act(id kit.ActionID) tea.Cmd {
	if id == kit.ActionBack {
		t.back()
		return nil
	}
	if t.page.ex == nil {
		return nil
	}
	switch id {
	case tui.ActUp:
		t.page.move(-1)
	case tui.ActDown:
		t.page.move(1)
	case tui.ActPageUp:
		t.page.move(1 - max(t.page.height, 2))
	case tui.ActPageDown:
		t.page.move(max(t.page.height, 2) - 1)
	case tui.ActFirst:
		t.page.left = 0
		return t.jump(goal{how: goalPlace})
	case tui.ActLast:
		return t.jump(goal{how: goalEnd})
	case tui.ActLeft:
		t.page.left = max(t.page.left-sidestep, 0)
	case tui.ActRight:
		if !t.page.wrap && !t.page.hex {
			t.page.left += sidestep
		}
	case kit.ActionSearch:
		return t.askSearch()
	}
	return t.fill()
}

// back ends what runs: the search, then the loading, then the following. After that it clears the matches.
func (t *Tab) back() {
	switch {
	case t.hunting != nil:
		t.stopHunt()
		t.shell.Notify(kit.MessageStatus, t.text(textStopped))
	case t.loading != nil:
		t.stopLoading()
		if t.page.ex == nil {
			t.err = errors.New(t.text(textStopped))
		}
	case t.following():
		t.follow++
	default:
		t.page.needle, t.page.match = nil, excerpt.Span{}
	}
}
