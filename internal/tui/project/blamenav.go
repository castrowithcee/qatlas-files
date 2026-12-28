package project

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	// blameStep is how many columns one key moves the text sideways.
	blameStep   = 8
	fieldSearch = "search"
)

// blameMoves are the keys that move in the lines.
var blameMoves = []kit.ActionID{tui.ActUp, tui.ActDown, tui.ActPageUp, tui.ActPageDown, tui.ActFirst, tui.ActLast, tui.ActLeft, tui.ActRight,
	tui.ActEnter, kit.ActionSearch, kit.ActionBack}

// Hints implements tui.Tab.
func (t *blameTab) Hints() []kit.Hint {
	v := t.view()
	var out []kit.Hint
	switch {
	case v.running():
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	case t.needle != nil:
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textBlameEndSearch, Priority: 3})
	}
	if len(v.lines) > 0 {
		out = append(out, kit.Hint{Action: tui.ActEnter, Label: textBlameShow, Priority: 1}, kit.Hint{Action: kit.ActionSearch, Label: kit.TextKeySearch, Priority: 2})
	}
	return out
}

func (t *blameTab) key(msg tea.KeyPressMsg) tea.Cmd {
	keys := t.area.shell.Keys(KindBlame)
	for _, id := range blameMoves {
		if keys.Is(msg, id, kit.InputNavigation) {
			return t.act(id)
		}
	}
	return nil
}

func (t *blameTab) act(id kit.ActionID) tea.Cmd {
	v := t.view()
	if id == kit.ActionBack {
		return t.leave()
	}
	if len(v.lines) == 0 {
		return nil
	}
	switch id {
	case tui.ActUp:
		t.step(-1)
	case tui.ActDown:
		t.step(1)
	case tui.ActPageUp:
		t.step(1 - max(t.height, 2))
	case tui.ActPageDown:
		t.step(max(t.height, 2) - 1)
	case tui.ActFirst:
		v.left = 0
		t.step(-len(v.lines))
	case tui.ActLast:
		t.step(len(v.lines))
	case tui.ActLeft:
		v.left = max(v.left-blameStep, 0)
	case tui.ActRight:
		v.left += blameStep
	case tui.ActEnter:
		return t.showCommit()
	case kit.ActionSearch:
		return t.askSearch()
	}
	return nil
}

func (t *blameTab) mouse(r kit.MouseResult) tea.Cmd {
	v := t.view()
	if r.WheelSteps != 0 {
		v.top = max(min(v.top+r.WheelSteps*kit.WheelTextLines, len(v.lines)-t.height), 0)
		return nil
	}
	if n, ok := strings.CutPrefix(r.Item, blameRow); ok {
		if at, err := strconv.Atoi(n); err == nil && at < len(v.lines) {
			t.step(at - v.at)
			if r.Double {
				return t.act(tui.ActEnter)
			}
		}
	}
	return nil
}

// step moves the mark by n lines, and the screen with it.
func (t *blameTab) step(n int) {
	v := t.view()
	v.at = max(min(v.at+n, len(v.lines)-1), 0)
	v.top = max(min(v.top, v.at), v.at-max(t.height, 1)+1)
}

// leave goes back by one step: it ends what loads, then the search, and then returns to the newer version.
func (t *blameTab) leave() tea.Cmd {
	v := t.view()
	switch {
	case v.running():
		v.halt()
		v.phase = blameStopped
		t.area.shell.Notify(kit.MessageStatus, t.text(textBlameStopped))
	case t.needle != nil:
		t.needle, t.query = nil, ""
	case t.cur > 0:
		return t.newer()
	}
	return nil
}

// marked is the commit of the line under the mark, or why there is none.
func (t *blameTab) marked() (*git.BlameCommit, kit.TextID) {
	v := t.view()
	switch {
	case v.phase != blameDone || v.at >= len(v.info):
		return nil, textBlameWait
	case v.info[v.at].Uncommitted():
		return nil, textBlameUncommitted
	}
	return v.info[v.at], ""
}

// canOlder says why no older version of the file can be shown for the marked line.
func (t *blameTab) canOlder() kit.TextID {
	c, why := t.marked()
	switch {
	case why != "":
		return why
	case c.Previous != "":
		return ""
	case t.view().shallow && c.Boundary:
		return textBlameShallowEnd
	}
	return textBlameFirst
}

func (t *blameTab) canNewer() kit.TextID {
	if t.cur == 0 {
		return textBlameNewest
	}
	return ""
}

// older shows the file as it was before the commit of the marked line.
func (t *blameTab) older() tea.Cmd {
	c, _ := t.marked()
	v := t.view()
	if t.cur+1 < len(t.views) && t.views[t.cur+1].rev == c.Previous && t.views[t.cur+1].name == c.PreviousFile {
		t.cur++
		t.view().at = max(min(v.at, len(t.view().lines)-1), 0)
		return nil
	}
	for _, gone := range t.views[t.cur+1:] {
		gone.halt()
	}
	next := &blameView{rev: c.Previous, name: c.PreviousFile, at: v.at, top: v.top}
	t.views = append(t.views[:t.cur+1], next)
	t.cur++
	return t.load(next)
}

// newer returns to the version the person came from.
func (t *blameTab) newer() tea.Cmd {
	t.cur--
	return nil
}

// askSearch asks for a text to look for in the lines.
func (t *blameTab) askSearch() tea.Cmd {
	return t.area.shell.AskForm(tui.FormPrompt{
		Screen: "blame/search", Title: textBlameSearch, Yes: kit.TextKeySearch,
		Fields: []kit.FormField{{ID: fieldSearch, Kind: kit.FieldText, Label: textBlameSearchIn, Value: kit.FormValue{Text: t.query}}},
		// The first typed text replaces what was searched before.
		Replace: len([]rune(t.query)),
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			t.query = values[fieldSearch].Text
			if t.needle = excerpt.NewNeedle(t.query); t.needle != nil {
				t.search(false, true)
			}
			return nil
		},
	})
}

// search goes to the next line with a match, or to the one before, and goes on at the other end. The line under the mark
// counts where first is set.
func (t *blameTab) search(back, first bool) {
	v := t.view()
	n, step := len(v.lines), 1
	if back {
		step = -1
	}
	for i := 0; i <= n; i++ {
		if i == 0 && !first {
			continue
		}
		at := ((v.at+i*step)%n + n) % n
		if !t.matchAt(v, at) {
			continue
		}
		t.step(at - v.at)
		if col := t.column(v, at); col < v.left || col >= v.left+blameStep*4 {
			v.left = max(col-blameStep, 0)
		}
		return
	}
	t.area.shell.Notify(kit.MessageStatus, t.text(textBlameNoMatch, kit.Escape(t.query)))
}

// next goes to the next match of the search, or the previous one.
func (t *blameTab) next(back bool) tea.Cmd {
	if len(t.view().lines) > 0 && t.needle != nil {
		t.search(back, false)
	}
	return nil
}

func (t *blameTab) canSearch() kit.TextID {
	if t.needle == nil {
		return textBlameNoSearch
	}
	return ""
}

// blameCommit brings the commit of a line.
type blameCommit struct {
	host, root string
	entry      git.LogEntry
	err        error
}

// showCommit shows the commit of the marked line with its changes, in the history of the repository.
func (t *blameTab) showCommit() tea.Cmd {
	c, why := t.marked()
	if why != "" {
		t.area.shell.Notify(kit.MessageWarning, t.text(why))
		return nil
	}
	files, root, host, ctx := t.files, t.root, t.at.Host, t.ctx
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(ctx, readTime)
		defer stop()
		out := blameCommit{host: host, root: root}
		all, err := git.Log(ctx, files, root, c.ID, 0, 1)
		if out.err = err; err == nil && len(all) == 1 {
			out.entry = all[0]
		} else if err == nil {
			out.err = &git.Error{Text: "no commit is named " + strconv.Quote(c.ID)}
		}
		return out
	})
}

func (t *blameTab) openCommit(msg blameCommit) tea.Cmd {
	if msg.err != nil {
		t.area.shell.Notify(kit.MessageError, strings.Join(strings.Fields(t.area.reason(msg.err)), " "))
		return nil
	}
	open := t.area.shell.Open(tui.Target{Kind: KindHistory, Host: msg.host, Path: msg.root}, tui.InNewTab)
	return tea.Batch(open, t.area.shell.Tell(showCommit(msg)))
}

// showCommit tells the history of a repository to show a commit.
type showCommit blameCommit

// reveal shows the commit, or as soon as the history has read the repository.
func (t *historyTab) reveal(msg showCommit) tea.Cmd {
	if msg.host != t.at.Host || msg.root != t.at.Path {
		return nil
	}
	if t.files == nil {
		t.pending = &msg.entry
		return nil
	}
	if t.open != nil {
		t.open.stop()
	}
	return t.show(msg.entry)
}
