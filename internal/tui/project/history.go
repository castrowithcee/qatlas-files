package project

import (
	"context"
	"path"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	// logPart is how many commits load at once, and logAhead how near the end of them the mark loads the next ones.
	logPart  = 200
	logAhead = 50
	// shortID is how many digits name a commit.
	shortID = 8
)

// historyTab lists the commits of a repository, and shows one of them in their place.
type historyTab struct {
	area *area
	at   tui.Target
	// ctx ends with the tab.
	ctx  context.Context
	stop context.CancelFunc

	// reads counts the requests; only the answer to the last one is of use.
	reads   int
	loading bool
	files   fsys.FS
	err     error
	all     []git.LogEntry
	// more says that older commits are left.
	more bool

	list *kit.List
	// broken is why a part of the kit cannot be built, which is a mistake in this package.
	broken error
	// open is the commit that shows in place of the list, nil for none. pending is one to show as soon as the list is read.
	open    *commitView
	pending *git.LogEntry
	// wide says that the last drawing had room for a comparison beside a list.
	wide bool
}

// logged brings commits. With skip they follow those that are there.
type logged struct {
	read, skip, asked int
	// path is the absolute one of the repository, "" where the host cannot be reached.
	path  string
	files fsys.FS
	all   []git.LogEntry
	err   error
}

func (a *area) historyActions() []tui.Action {
	reload := tui.Standard(kit.ActionReload, KindHistory)
	reload.Explain = textExplainReload
	info := tui.Standard(kit.ActionInfo, KindHistory)
	info.Help, info.Explain = textMessage, textExplainMessage
	return []tui.Action{
		onProject(letter(actHistory, "h", textHistory, textExplainHistory), "history", 5, canHistory, (*Tab).history),
		{Action: reload, Command: "reload changes", Does: kit.CommandDo, Priority: 7, Run: func(t tui.Tab) tea.Cmd { return t.(*historyTab).Reload() }},
		{Action: info, Command: "commit message", Does: kit.CommandDo, Priority: 1,
			Ready: func(t tui.Tab) kit.TextID { return hasMessage(t.(*historyTab)) }, Run: func(t tui.Tab) tea.Cmd { return t.(*historyTab).message() }},
	}
}

func canHistory(t *Tab) kit.TextID {
	if t.form != nil {
		return textInCommit
	}
	switch r, ok := t.repo(); {
	case !ok || r.err != nil:
		return textWhichRepo
	case r.work.Commit == "":
		return textNoCommit
	}
	return ""
}

func (t *Tab) history() tea.Cmd {
	r, _ := t.repo()
	return t.area.shell.Open(tui.Target{Kind: KindHistory, Host: t.at.Host, Path: r.root}, tui.InNewTab)
}

func (a *area) openHistory(at tui.Target) (tui.Tab, tea.Cmd) {
	// A commit may open before the first drawing says how wide the tab is, so its comparison starts as if there were room.
	t := &historyTab{area: a, at: at, wide: true}
	t.ctx, t.stop = context.WithCancel(context.Background())
	t.build()
	return t, t.Reload()
}

func (t *historyTab) build() {
	var mark kit.ItemID
	if t.list != nil {
		mark, _ = t.list.Selected()
	}
	t.list, t.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnCommit}, {Title: textColumnSubject, Flex: true}, {Title: textColumnAuthor, Optional: true, Dimmed: true},
			{Title: textColumnWhen, Optional: true, Dimmed: true}},
		Keys: tickKeys(), Ticks: true, Menu: true, Empty: textNoCommit,
	}, t.area.shell.Keys(KindHistory), t.area.shell.Text())
	t.fill()
	if t.broken == nil {
		t.list.Select(mark)
	}
	if t.open != nil {
		t.open.build()
	}
}

func (t *historyTab) fill() {
	if t.broken != nil {
		return
	}
	items := make([]kit.ListItem, len(t.all))
	for i, e := range t.all {
		subject := e.Subject
		if e.Refs != "" {
			subject = "(" + e.Refs + ") " + subject
		}
		items[i] = kit.ListItem{ID: kit.ItemID(e.ID), Cells: []string{e.ID[:min(len(e.ID), shortID)], subject, e.Author, when(e.When)}, SearchText: e.ID}
	}
	t.broken = t.list.SetItems(items)
}

// Reload implements tui.Worker. It reads as many commits as are there.
func (t *historyTab) Reload() tea.Cmd { return t.load(0, max(len(t.all), logPart)) }

func (t *historyTab) load(skip, n int) tea.Cmd {
	t.reads++
	t.loading = true
	out := logged{read: t.reads, skip: skip, asked: n}
	from, at, connect := "", t.at, t.area.Connect
	if skip > 0 {
		from = t.all[0].ID // the branch may have moved since
	}
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(t.ctx, readTime)
		defer stop()
		if out.files, out.err = connect(ctx, at.Host); out.err != nil {
			return out
		}
		if out.path, out.err = fsys.Absolute(ctx, out.files, at.Path); out.err == nil {
			out.all, out.err = git.Log(ctx, out.files, out.path, from, skip, n)
		}
		return out
	})
}

func (t *historyTab) take(msg logged) tea.Cmd {
	if msg.read != t.reads {
		return nil
	}
	if msg.path != "" {
		at := t.at
		at.Path = msg.path
		if cmd, gone := t.area.shell.Settle(t, at); gone {
			return cmd
		}
		t.at = at
	}
	t.loading, t.err = false, msg.err
	if msg.err != nil {
		if len(t.all) > 0 {
			t.area.shell.Notify(kit.MessageError, strings.Join(strings.Fields(t.area.reason(msg.err)), " "))
		}
		return nil
	}
	t.files, t.all, t.more = msg.files, append(t.all[:msg.skip:msg.skip], msg.all...), len(msg.all) == msg.asked
	t.fill()
	if shown := t.pending; shown != nil {
		t.pending = nil
		return t.show(*shown)
	}
	return nil
}

// ahead loads older commits once the mark comes near the last one. Only an input calls it, so a filter that lets few
// through does not read the whole history at once.
func (t *historyTab) ahead() tea.Cmd {
	if !t.more || t.loading || t.broken != nil {
		return nil
	}
	mark, _ := t.list.Selected()
	if shown := t.list.Shown(); slices.Index(shown, mark) < len(shown)-logAhead {
		return nil
	}
	return t.load(len(t.all), logPart)
}

// Info implements tui.Tab.
func (t *historyTab) Info() tui.Info {
	return tui.Info{Target: t.at, Title: path.Base(t.at.Path), Place: t.at.Path}
}

// Close implements tui.Tab.
func (t *historyTab) Close() { t.stop() }

// Workplace implements tui.Worker.
func (t *historyTab) Workplace() (tui.Workplace, bool) {
	if t.files == nil {
		return tui.Workplace{}, false
	}
	return tui.Workplace{Host: t.at.Host, Dir: t.at.Path, Windows: t.files.Can(fsys.WindowsNames)}, true
}

// Input implements tui.Tab.
func (t *historyTab) Input() kit.InputFocus {
	switch {
	case t.broken != nil:
		return kit.InputNavigation
	case t.open != nil:
		return t.open.input()
	}
	return t.list.Input()
}

// Hints implements tui.Tab.
func (t *historyTab) Hints() []kit.Hint {
	switch {
	case t.broken != nil:
		return nil
	case t.open != nil:
		return t.open.hints()
	}
	return t.list.Hints()
}

// Update implements tui.Tab.
func (t *historyTab) Update(msg tea.Msg) tea.Cmd {
	cmd := t.handle(msg)
	if t.open != nil {
		return tea.Batch(cmd, t.open.follow())
	}
	return cmd
}

func (t *historyTab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case logged:
		return t.take(msg)
	case touched:
		if t.open != nil && t.open.entry.ID == msg.id {
			t.open.take(msg)
		}
	case compared:
		if t.open != nil {
			t.open.side.take(msg)
		}
	case repoChanged:
		if msg.host == t.at.Host && msg.root == t.at.Path {
			return t.Reload()
		}
	case showCommit:
		return t.reveal(msg)
	case tui.LanguageChanged:
		t.build()
	case tea.KeyPressMsg, tea.PasteMsg, kit.ActionID, kit.MouseResult:
		return t.input(msg)
	}
	return nil
}

func (t *historyTab) input(msg tea.Msg) tea.Cmd {
	if t.broken != nil {
		return nil
	}
	if t.open != nil {
		if t.open.leaves(msg) {
			t.open.stop()
			t.open = nil
			return nil
		}
		return t.open.update(msg)
	}
	var opened kit.ItemID
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		opened, _ = t.list.Update(msg)
	case tea.PasteMsg:
		t.list.Paste(msg.Content)
	case kit.ActionID:
		opened, _ = t.list.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.list.Wheel(msg.WheelSteps)
		} else {
			opened, _ = t.list.Click(msg)
		}
	}
	if i := slices.IndexFunc(t.all, func(e git.LogEntry) bool { return e.ID == string(opened) }); opened != "" && i >= 0 {
		return t.show(t.all[i])
	}
	return t.ahead()
}

// Draw implements tui.Tab.
func (t *historyTab) Draw(r tui.Room) (string, []kit.Target) {
	t.wide = r.Width >= sideFrom
	switch {
	case t.broken != nil:
		return kit.Escape(t.broken.Error()), nil
	case t.open != nil:
		return t.open.draw(r)
	case len(t.all) > 0:
		return t.list.View(r.Styles, r.Width, r.Height)
	}
	say := t.area.text(textOpening, t.area.shell.HostName(t.at.Host))
	if t.err != nil {
		say = t.area.text(textFailed, t.area.reason(t.err))
	}
	lines := fileinfo.Wrap(say, r.Width-2)
	for i := range lines {
		lines[i] = " " + lines[i]
	}
	return strings.Join(lines, "\n"), nil
}

// when is how the time of a commit shows.
func when(at time.Time) string { return at.Local().Format("2006-01-02 15:04") }
