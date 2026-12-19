package compare

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/filediff"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/diffview"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// Tab compares two files.
type Tab struct {
	shell    *tui.Shell
	connect  func(ctx context.Context, host string) (fsys.FS, error)
	old, now fsys.Location

	// ctx ends with the tab, and end ends it.
	ctx context.Context
	end context.CancelFunc

	// asked counts the comparisons; only the last one is of use. stop ends it, nil while none runs.
	asked int
	stop  context.CancelFunc
	// share is how much of the files is read.
	share *atomic.Int64

	known  bool
	result filediff.Result
	err    error
	query  string
	view   diffview.View
}

type compared struct {
	asked  int
	result filediff.Result
	colors [][][]kit.TextSpan
	err    error
}

// tick draws the tab again while it compares.
type tick struct{ asked int }

// where is the file an error is about.
type where struct {
	at  fsys.Location
	err error
}

func (w *where) Error() string { return w.err.Error() }
func (w *where) Unwrap() error { return w.err }

func (t *Tab) text(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

// load compares the files, also once more. What shows stays until then.
func (t *Tab) load() tea.Cmd {
	t.halt()
	ctx, stop := context.WithCancel(t.ctx)
	t.stop, t.share, t.err = stop, &atomic.Int64{}, nil
	t.asked++
	asked, connect, old, now, share := t.asked, t.connect, t.old, t.now, t.share
	return tea.Batch(t.shell.For(t, func() tea.Msg {
		out := compared{asked: asked}
		out.result, out.err = read(ctx, connect, old, now, func(part float64) { share.Store(int64(100 * part)) })
		if out.err == nil {
			out.colors = diffview.Colors(now.Path, out.result.Diff)
		}
		return out
	}), t.wait())
}

func read(ctx context.Context, connect func(context.Context, string) (fsys.FS, error), old, now fsys.Location, progress func(float64)) (filediff.Result, error) {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	var sides [2]filediff.Side
	for i, at := range []fsys.Location{old, now} {
		files, err := connect(ctx, at.Host)
		if err != nil {
			return filediff.Result{}, &where{at, err}
		}
		sides[i] = filediff.Side{Files: files, Path: at.Path}
	}
	out, err := filediff.Compare(ctx, sides[0], sides[1], progress)
	if failed := (*filediff.Error)(nil); errors.As(err, &failed) {
		at := old
		if failed.New {
			at = now
		}
		return out, &where{at, failed.Err}
	}
	return out, err
}

func (t *Tab) wait() tea.Cmd {
	asked := t.asked
	return t.shell.For(t, tea.Tick(refresh, func(time.Time) tea.Msg { return tick{asked} }))
}

func (t *Tab) halt() {
	if t.stop != nil {
		t.stop()
		t.stop = nil
	}
}

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	title, other := path.Base(t.old.Path), path.Base(t.now.Path)
	if other != title {
		title += ", " + other
	}
	return tui.Info{Target: tui.Target{Kind: Kind, Host: t.old.Host, Path: t.old.Path}, Title: title}
}

// Selected is the second file itself, for a new tab.
func (t *Tab) Selected() (tui.Target, bool) {
	return tui.Target{Kind: viewer.Kind, Host: t.now.Host, Path: t.now.Path}, true
}

// Close implements tui.Tab.
func (t *Tab) Close() { t.end() }

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus { return kit.InputNavigation }

// Hints implements tui.Tab.
func (t *Tab) Hints() []kit.Hint {
	var out []kit.Hint
	switch {
	case t.stop != nil:
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	case t.view.Needle != nil:
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textEndSearch, Priority: 3})
	}
	if len(t.view.Diff.Hunks) > 0 {
		out = append(out, kit.Hint{Action: tui.ActUp, Label: kit.TextKeyUp, Kind: kit.HintNavigation}, kit.Hint{Action: tui.ActDown, Label: kit.TextKeyDown, Kind: kit.HintNavigation},
			kit.Hint{Action: kit.ActionSearch, Label: kit.TextKeySearch, Priority: 2})
	}
	return out
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case compared:
		t.take(msg)
	case tick:
		if msg.asked == t.asked && t.stop != nil {
			return t.wait()
		}
	case tea.KeyPressMsg:
		keys := t.shell.Keys(Kind)
		for _, id := range []kit.ActionID{kit.ActionBack, kit.ActionSearch} {
			if keys.Is(msg, id, kit.InputNavigation) {
				return t.act(id)
			}
		}
		t.view.Key(keys, msg)
	case kit.ActionID:
		return t.act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.view.Scroll(msg.WheelSteps * kit.WheelTextLines)
		} else if at, ok := t.view.Row(msg.Item); ok {
			t.view.At = at
		}
	case tui.LanguageChanged:
		t.view.Renew()
	}
	return nil
}

func (t *Tab) take(msg compared) {
	if msg.asked != t.asked || t.stop == nil {
		return
	}
	t.halt()
	t.known, t.result, t.err = msg.err == nil, msg.result, msg.err
	again := len(t.view.Diff.Hunks) > 0
	t.view.Set(msg.result.Diff, msg.colors)
	if !again {
		t.view.At = 0
		t.view.NextChange(false)
	}
}

func (t *Tab) act(id kit.ActionID) tea.Cmd {
	switch id {
	case kit.ActionBack:
		switch {
		case t.stop != nil:
			t.halt()
			t.shell.Notify(kit.MessageStatus, t.text(textStopped))
		default:
			t.view.Needle = nil
		}
	case kit.ActionSearch:
		return t.search()
	default:
		t.view.Act(id)
	}
	return nil
}

func (t *Tab) search() tea.Cmd {
	if len(t.view.Diff.Hunks) == 0 {
		t.shell.Notify(kit.MessageWarning, t.text(textNoLines))
		return nil
	}
	return t.shell.AskForm(tui.FormPrompt{
		Screen: "compare/search", Title: textSearchTitle, Yes: kit.TextKeySearch,
		Fields: []kit.FormField{{ID: fieldSearch, Kind: kit.FieldText, Label: textSearchField, Value: kit.FormValue{Text: t.query}}},
		// The first typed text replaces what was searched before.
		Replace: len([]rune(t.query)),
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			t.query = values[fieldSearch].Text
			if t.view.Needle = excerpt.NewNeedle(t.query); t.view.Needle != nil {
				t.move(false)
			}
			return nil
		},
	})
}

// move goes to the next match of the search, or to the next difference without one.
func (t *Tab) move(back bool) {
	if t.view.Needle == nil {
		t.view.NextChange(back)
	} else if !t.view.NextMatch(back) {
		t.shell.Notify(kit.MessageStatus, t.text(textNoMatch, kit.Escape(t.query)))
	}
}

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	line := func(style kit.TextStyle, text string) string {
		return " " + r.Styles.Render(style, r.Styles.Truncate(kit.Escape(text), max(r.Width-2, 0)))
	}
	out := []string{line(kit.StyleFail, "- "+t.side(t.old, t.result.Old)), line(kit.StyleOK, "+ "+t.side(t.now, t.result.New))}
	for _, say := range t.say() {
		for _, one := range fileinfo.Wrap(say, r.Width-2) {
			out = append(out, " "+r.Styles.Render(kit.StyleHint, one))
		}
	}
	out = append(out[:min(len(out), max(r.Height-1, 0))], "")
	rows, targets := t.view.Draw(r.Styles, r.Width-1, max(r.Height-len(out), 0), true)
	area := kit.Target{Rect: kit.Rect{Width: r.Width, Height: r.Height}, Zone: kit.ZoneRows}
	return strings.Join(append(out, rows...), "\n"), append([]kit.Target{area}, kit.OffsetTargets(targets, 0, len(out))...)
}

// side names a file, with its size and time once they are known.
func (t *Tab) side(at fsys.Location, f filediff.File) string {
	out := t.shell.HostName(at.Host) + ": " + fsys.Native(at.Host, at.Path)
	if t.known {
		out += fmt.Sprintf("  (%s, %s)", fileinfo.Size(f.Info.Size), f.Info.ModTime.Local().Format(time.DateTime))
	}
	return out
}

var endsTexts = map[filediff.Ends]string{filediff.LF: "LF", filediff.CRLF: "CRLF"}

func (t *Tab) ends(e filediff.Ends) string {
	if name := endsTexts[e]; name != "" {
		return name
	}
	return t.text(textMixed)
}

// say is everything there is to say beside the lines.
func (t *Tab) say() []string {
	res := t.result
	switch {
	case t.stop != nil:
		return []string{t.text(textComparing, t.share.Load())}
	case t.err != nil:
		return []string{t.reason()}
	case !t.known:
		return []string{t.text(textNothing)}
	case res.Same:
		return []string{t.text(textSame)}
	case !res.Text:
		return []string{t.text(textNoText, res.First, fmt.Sprintf("0x%x", res.First))}
	}
	var out []string
	if len(res.Diff.Hunks) == 0 {
		out = append(out, t.text(textSameLines))
	}
	if res.OtherEnds() {
		out = append(out, t.text(textEnds, t.ends(res.Old.Ends), t.ends(res.New.Ends)))
	}
	if res.Old.BOM != res.New.BOM {
		id := textBOMNew
		if res.Old.BOM {
			id = textBOMOld
		}
		out = append(out, t.text(id))
	}
	return out
}

func (t *Tab) reason() string {
	why := fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), t.err)
	if errors.Is(t.err, document.ErrSpecial) {
		why = t.text(textSpecial)
	}
	if at := (*where)(nil); errors.As(t.err, &at) {
		why = t.shell.HostName(at.at.Host) + ": " + fsys.Native(at.at.Host, at.at.Path) + ": " + why
	}
	return t.text(textFailed, why)
}
