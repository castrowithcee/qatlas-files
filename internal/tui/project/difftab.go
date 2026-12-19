package project

import (
	"context"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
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

// reached brings the host, and the change as git sees it now where it was compared before.
type reached struct {
	files fsys.FS
	// gone says that the change is no more.
	gone   bool
	change git.Change
	err    error
}

func (a *area) openDiff(tui.Target) (tui.Tab, tea.Cmd) {
	ctx, stop := context.WithCancel(context.Background())
	t := &diffTab{compare: a.newCompare(ctx), subject: a.next, cancel: stop}
	return t, t.load()
}

// load compares again.
func (t *diffTab) load() tea.Cmd {
	connect, ctx, s, again := t.area.Connect, t.ctx, t.subject, t.files != nil
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(ctx, readTime)
		defer stop()
		files, err := connect(ctx, s.host)
		out := reached{files: files, change: s.change, err: err}
		if err != nil || !again || s.commit != "" {
			return out
		}
		work, err := git.Look(ctx, files, s.root)
		i := slices.IndexFunc(work.Changes, func(c git.Change) bool {
			return c.Path == s.change.Path && (s.staged && c.Staged() || !s.staged && c.Open())
		})
		if out.err, out.gone = err, i < 0; i >= 0 {
			out.change = work.Changes[i]
		}
		return out
	})
}

func (t *diffTab) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: KindDiff, Host: t.subject.host, Path: t.subject.path()}, Title: path.Base(t.subject.change.Path), Place: t.subject.path()}
}

// Selected is the file itself, for a new tab.
func (t *diffTab) Selected() (tui.Target, bool) {
	return tui.Target{Kind: t.area.File, Host: t.subject.host, Path: t.subject.path()}, true
}

func (t *diffTab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case reached:
		return t.reach(msg)
	case moved:
		return t.settle(msg)
	case repoChanged:
		if msg.host == t.subject.host && msg.root == t.subject.root {
			return t.load()
		}
	case compared:
		t.take(msg)
	case tea.KeyPressMsg:
		t.key(t.area.shell.Keys(KindDiff), msg)
	case kit.ActionID:
		t.act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.Scroll(msg.WheelSteps * kit.WheelTextLines)
		} else {
			t.click(msg.Item, false)
		}
	case tui.LanguageChanged:
		t.Renew()
	}
	return nil
}

func (t *diffTab) reach(msg reached) tea.Cmd {
	if t.failed = msg.err; msg.err != nil {
		return nil
	}
	t.files = msg.files
	t.subject.change = msg.change
	if msg.gone {
		t.clear()
		t.shown, t.known = t.subject, true
		return nil
	}
	t.stale = true
	return t.area.shell.For(t, t.show(msg.files, t.subject))
}

func (t *diffTab) Draw(r tui.Room) (string, []kit.Target) {
	side := textSideTree
	switch {
	case t.subject.ranged:
		side = textSideRange
	case t.subject.commit != "":
		side = textSideCommit
	case t.subject.change.Unmerged:
		side = textSideOurs
	case t.subject.staged:
		side = textSideIndex
	}
	title := t.area.text(side, t.subject.change.Path)
	short := func(id string) string { return id[:min(len(id), shortID)] }
	switch side {
	case textSideCommit:
		title = t.area.text(side, short(t.subject.commit), t.subject.change.Path)
	case textSideRange:
		title = t.area.text(side, short(t.subject.parent), short(t.subject.commit), t.subject.change.Path)
	}
	lines := []string{" " + r.Styles.Render(kit.StyleTitle, r.Styles.Truncate(kit.Escape(title), max(r.Width-2, 0))), ""}
	targets := []kit.Target{{Rect: kit.Rect{Width: r.Width, Height: r.Height}, Zone: kit.ZoneRows}}
	if t.failed != nil {
		lines = append(lines, " "+strings.Join(strings.Fields(t.area.reason(t.failed)), " "))
	} else {
		rows, clicks := t.draw(r.Styles, r.Width-1, max(r.Height-2, 0), true)
		lines, targets = append(lines, rows...), kit.OffsetTargets(clicks, 0, len(lines))
	}
	return strings.Join(lines, "\n"), targets
}

func (t *diffTab) Input() kit.InputFocus { return kit.InputNavigation }

func (t *diffTab) Hints() []kit.Hint { return t.hints() }

func (t *diffTab) Close() { t.cancel() }
