package project

import (
	"context"
	"path"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// diffTab compares one file over the whole width.
type diffTab struct {
	compare
	subject subject
	cancel  context.CancelFunc
	// files are those of the host once it is reached, and failed is why it is not.
	files  fsys.FS
	failed error
}

type reached struct {
	files fsys.FS
	err   error
}

func (a *area) openDiff(tui.Target) (tui.Tab, tea.Cmd) {
	ctx, stop := context.WithCancel(context.Background())
	t := &diffTab{compare: compare{area: a, ctx: ctx}, subject: a.next, cancel: stop}
	return t, t.load()
}

// load compares again.
func (t *diffTab) load() tea.Cmd {
	connect, ctx, host := t.area.Connect, t.ctx, t.subject.host
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(ctx, readTime)
		defer stop()
		files, err := connect(ctx, host)
		return reached{files, err}
	})
}

func (t *diffTab) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: KindDiff, Host: t.subject.host, Path: t.subject.path()}, Title: path.Base(t.subject.change.Path)}
}

// Selected is the file itself, for a new tab.
func (t *diffTab) Selected() (tui.Target, bool) {
	return tui.Target{Kind: t.area.File, Host: t.subject.host, Path: t.subject.path()}, true
}

func (t *diffTab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case reached:
		if t.failed = msg.err; msg.err == nil {
			t.files, t.stale = msg.files, true
			return t.area.shell.For(t, t.show(msg.files, t.subject))
		}
	case compared:
		t.take(msg)
	case tea.KeyPressMsg:
		t.key(t.area.shell.Keys(KindDiff), msg)
	case kit.ActionID:
		t.act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.move(msg.WheelSteps * kit.WheelTextLines)
		}
	case tui.LanguageChanged:
		t.fresh = false
	}
	return nil
}

func (t *diffTab) Draw(r tui.Room) (string, []kit.Target) {
	side := textSideTree
	switch {
	case t.subject.change.Unmerged:
		side = textSideOurs
	case t.subject.staged:
		side = textSideIndex
	}
	title := t.area.text(side, t.subject.change.Path)
	lines := []string{" " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(title), max(r.Width-2, 0))), ""}
	if t.failed != nil {
		lines = append(lines, " "+strings.Join(strings.Fields(t.area.reason(t.failed)), " "))
	} else {
		for _, line := range t.draw(r.Styles, r.Width-2, max(r.Height-2, 0)) {
			lines = append(lines, " "+line)
		}
	}
	return strings.Join(lines, "\n"), []kit.Target{{Rect: kit.Rect{Width: r.Width, Height: r.Height}, Zone: kit.ZoneRows}}
}

func (t *diffTab) Input() kit.InputFocus { return kit.InputNavigation }

func (t *diffTab) Hints() []kit.Hint { return t.hints() }

func (t *diffTab) Close() { t.cancel() }
