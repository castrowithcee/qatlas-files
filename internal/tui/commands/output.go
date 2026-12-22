package commands

import (
	"cmp"
	"context"
	"errors"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actFollow kit.ActionID = "output.follow"
	actNext   kit.ActionID = "output.next"
	actPrev   kit.ActionID = "output.prev"
	actWrap   kit.ActionID = "output.wrap"
	actTimes  kit.ActionID = "output.times"
)

// pace is the least time between two drawings of new lines.
const pace = 50 * time.Millisecond

// outputKeys are the keys of the log view. Those the kit suggests belong to the frame here.
func outputKeys() []kit.Action {
	var out []kit.Action
	for _, k := range []struct {
		id            kit.ActionID
		key           string
		help, explain kit.TextID
	}{{actFollow, "L", kit.TextLogFollow, textExplainFollow}, {actNext, "]", kit.TextLogNextMatch, textExplainNext},
		{actPrev, "[", kit.TextLogPrevMatch, textExplainPrev}, {actWrap, "w", kit.TextLogWrap, textExplainWrap},
		{actTimes, "T", kit.TextLogTimestamps, textExplainTimes}} {
		out = append(out, kit.Action{ID: k.id, Level: kit.LevelLetter, DefaultKeys: []string{k.key}, Help: k.help, Explain: k.explain, Pages: []string{string(Kind)}})
	}
	return out
}

// output is the tab with the output of a command.
type output struct {
	area *area
	job  job
	view *kit.LogView
	// broken is why the view cannot be built, which is a mistake in this package.
	broken error
	// note says which lines show.
	note string
	// runs counts the starts; only what belongs to the last one is of use.
	runs int
	stop context.CancelFunc
	// lines are kept for a change of the language, which builds the view again.
	lines []kit.LogLine
	ended bool
	code  int
	err   error
	// stopped says that the person ended the command.
	stopped bool
}

// wrote brings lines of a run, and the next command to wait for more.
type wrote struct {
	run   int
	lines []string
	next  tea.Cmd
}

type ended struct {
	run, code int
	err       error
}

func (a *area) open(tui.Target) (tui.Tab, tea.Cmd) {
	o := &output{area: a, job: a.next, ended: true, stop: func() {}}
	o.build()
	if o.broken != nil {
		return o, nil
	}
	return o, o.start()
}

func (o *output) build() {
	l := tui.ListKeys()
	o.view, o.broken = kit.NewLogView(kit.LogViewSpec{Wrap: true, Keys: kit.LogViewKeys{Up: l.Up, Down: l.Down, PageUp: l.PageUp, PageDown: l.PageDown,
		First: l.First, Last: l.Last, Search: l.Search, Enter: l.Enter, Back: l.Back, Follow: actFollow, NextMatch: actNext, PrevMatch: actPrev,
		Wrap: actWrap, Timestamps: actTimes}}, o.area.shell.Keys(Kind), o.area.shell.Text())
	if o.broken == nil {
		o.view.Append(o.lines...)
	}
}

func (o *output) running() bool { return !o.ended }

// start runs the command, also once more.
func (o *output) start() tea.Cmd {
	o.stop()
	ctx, stop := context.WithCancel(context.Background())
	o.runs++
	o.stop, o.ended, o.stopped, o.code, o.err, o.lines = stop, false, false, 0, nil, nil
	o.view.Clear()
	run, job, connect, out := o.runs, o.job, o.area.Connect, command.NewOutput()
	work := func() tea.Msg {
		files, err := connect(ctx, job.host)
		if err != nil {
			return ended{run: run, err: err}
		}
		code, err := command.Run(ctx, files, job.dir, job.script, job.args, out)
		return ended{run: run, code: code, err: err}
	}
	return o.area.shell.For(o, tea.Batch(work, take(ctx, run, out)))
}

// take waits for lines until the command ends or is stopped.
func take(ctx context.Context, run int, out *command.Output) tea.Cmd {
	return func() tea.Msg {
		lines, more, ok := out.TakeUntil(ctx.Done())
		if !ok {
			return nil
		}
		msg := wrote{run: run, lines: lines}
		if more {
			next := take(ctx, run, out)
			msg.next = func() tea.Msg { time.Sleep(pace); return next() }
		}
		return msg
	}
}

func (o *output) Info() tui.Info {
	title, _, _ := strings.Cut(strings.TrimSpace(o.job.line), " ")
	return tui.Info{Target: tui.Target{Kind: Kind, Host: o.job.host, Path: o.job.dir}, Title: cmp.Or(o.job.title, path.Base(title)), Place: o.job.dir, Note: o.note}
}

// Selected is the folder the command ran in, for a new tab.
func (o *output) Selected() (tui.Target, bool) {
	return tui.Target{Host: o.job.host, Path: o.job.dir}, true
}

func (o *output) Update(msg tea.Msg) tea.Cmd {
	if o.broken != nil {
		return nil
	}
	switch msg := msg.(type) {
	case wrote:
		return o.take(msg)
	case ended:
		if msg.run == o.runs {
			o.ended, o.code, o.err = true, msg.code, msg.err
		}
	case tui.LanguageChanged:
		o.build()
	case tea.KeyPressMsg:
		o.key(msg)
	case tea.PasteMsg:
		o.view.Paste(msg.Content)
	case kit.ActionID:
		if msg != kit.ActionBack || !o.halt() {
			o.view.Act(msg)
		}
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			o.view.Wheel(msg.WheelSteps)
		} else {
			o.view.Click(msg)
		}
	}
	return nil
}

// key stops the command with the key to go back, unless that ends a search.
func (o *output) key(msg tea.KeyPressMsg) {
	if o.Input() != kit.InputText && o.area.shell.Keys(Kind).Is(msg, kit.ActionBack, o.Input()) && o.halt() {
		return
	}
	o.view.Update(msg)
}

func (o *output) take(msg wrote) tea.Cmd {
	if msg.run != o.runs {
		return nil
	}
	now := time.Now()
	lines := make([]kit.LogLine, len(msg.lines))
	for i, text := range msg.lines {
		lines[i] = kit.LogLine{Text: text, Time: now}
	}
	o.view.Append(lines...)
	o.lines = append(o.lines, lines...)
	if over := len(o.lines) - 2*kit.LogViewDefaultLines; over > 0 {
		o.lines = append([]kit.LogLine(nil), o.lines[over+kit.LogViewDefaultLines:]...)
	}
	return o.area.shell.For(o, msg.next)
}

// halt stops a command that runs and reports whether there was one.
func (o *output) halt() bool {
	if o.ended {
		return false
	}
	o.stopped = true
	o.stop()
	return true
}

func (o *output) Draw(r tui.Room) (string, []kit.Target) {
	if o.broken != nil {
		return kit.Escape(o.broken.Error()), nil
	}
	view, targets := o.drawView(r.Styles, r.Width, max(r.Height-2, 1))
	line := "  " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape("$ "+o.job.line), max(r.Width-2, 0)))
	text, style := o.state()
	state := "  " + r.Styles.Render(style, r.Styles.Truncate(kit.Escape(text), max(r.Width-2, 0)))
	rows := strings.Split(view, "\n")
	for len(rows) < r.Height-2 {
		rows = append(rows, "")
	}
	return strings.Join(append(append([]string{line}, rows...), state), "\n"), kit.OffsetTargets(targets, 0, 1)
}

// drawView draws the output without the buttons the kit puts below it: the footer names the same actions. What else
// stands in that row goes into note. While a search is on, the row holds its text, so it stays.
func (o *output) drawView(styles kit.Styles, width, height int) (string, []kit.Target) {
	o.note = ""
	if o.view.Searching() || o.view.Query() != "" {
		return o.view.View(styles, width, height)
	}
	view, targets := o.view.View(styles, width, height+1)
	body, row, _ := strings.Cut(view, "\n")
	if at := strings.LastIndexByte(view, '\n'); at >= 0 {
		body, row = view[:at], view[at+1:]
	}
	end := 0
	for _, t := range targets {
		if t.Rect.Y == height && t.Rect.Height == 1 {
			end = max(end, t.Rect.X+t.Rect.Width)
		}
	}
	follows := kit.TextLogPaused
	if o.view.Following() {
		follows = kit.TextLogFollowing
	}
	o.note = o.area.text(follows) + "  " + strings.TrimSpace(ansi.Strip(ansi.Cut(row, end, width)))
	return body, tui.CutTargets(targets, height)
}

// state says how the command stands.
func (o *output) state() (string, kit.TextStyle) {
	text := o.area.text
	switch {
	case !o.ended:
		return text(textRuns), kit.StyleActive
	case o.stopped:
		return text(textStopped), kit.StyleWarn
	case errors.Is(o.err, fsys.ErrNotExist):
		return text(textNotFound), kit.StyleFail
	case o.err != nil:
		return o.reason(), kit.StyleFail
	case o.code != 0:
		return text(textEnded, o.code), kit.StyleFail
	}
	return text(textEnded, 0), kit.StyleOK
}

func (o *output) reason() string {
	if hosts := o.area.shell.Hosts(); hosts != nil {
		if text := hosts.Explain(o.err); text != "" {
			return strings.Join(strings.Fields(text), " ")
		}
	}
	return o.area.reason(o.err)
}

func (o *output) Input() kit.InputFocus {
	if o.broken != nil {
		return kit.InputNavigation
	}
	return o.view.Input()
}

func (o *output) Hints() []kit.Hint {
	if o.broken != nil {
		return nil
	}
	var out []kit.Hint
	if !o.ended {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	}
	for _, h := range o.view.Hints() {
		if o.ended || h.Action != kit.ActionBack {
			out = append(out, h)
		}
	}
	return out
}

func (o *output) Close() { o.stop() }
