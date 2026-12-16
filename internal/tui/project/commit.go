package project

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	// pace is the least time between two drawings of what a hook writes.
	pace = 50 * time.Millisecond
	// maxSaid is how many lines of it stay.
	maxSaid = 1000
)

// form is an open commit: the message and what git said about it.
type form struct {
	tab    *Tab
	repo   repo
	amend  bool
	editor *kit.Editor
	// first is the message the editor began with.
	first  string
	broken error

	// stop ends the commit that runs, nil while none does. stopped says that the person did.
	stop    context.CancelFunc
	stopped bool
	lines   []string
}

// prepared brings what an open commit begins with.
type prepared struct {
	repo  repo
	amend bool
	last  git.Last
	err   error
}

// hookLines brings lines of a commit that runs, and the next command to wait for more.
type hookLines struct {
	form  *form
	lines []string
	next  tea.Cmd
}

type committed struct {
	form    *form
	summary string
	err     error
}

func canCommit(t *Tab) kit.TextID {
	if why := t.idle(); why != "" {
		return why
	}
	r, ok := t.repo()
	if !ok || r.err != nil {
		return textWhichRepo
	}
	ready := r.work.Merging
	for _, c := range r.work.Changes {
		if c.Unmerged {
			return textConflictsLeft
		}
		ready = ready || c.Staged()
	}
	if !ready {
		return textNothingToCommit
	}
	return ""
}

func canAmend(t *Tab) kit.TextID {
	if why := t.idle(); why != "" {
		return why
	}
	switch r, ok := t.repo(); {
	case !ok || r.err != nil:
		return textWhichRepo
	case r.work.Commit == "":
		return textNoCommit
	case r.work.Merging:
		return textMergeFirst
	}
	return ""
}

func canSave(t *Tab) kit.TextID {
	switch {
	case t.form == nil:
		return textNoForm
	case t.form.stop != nil:
		return textBusy
	}
	return ""
}

// begin reads the message a commit starts with and then opens it.
func (t *Tab) begin(amend bool) tea.Cmd {
	r, _ := t.repo()
	files, ctx := t.files, t.ctx
	if !amend && !r.work.Merging {
		return t.edited(prepared{repo: r})
	}
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(ctx, readTime)
		defer stop()
		out := prepared{repo: r, amend: amend}
		if amend {
			out.last, out.err = git.LastCommit(ctx, files, r.root)
		} else {
			// Without it the person writes the message alone.
			out.last.Message, _ = git.MergeMessage(ctx, files, r.root)
		}
		return out
	})
}

func (t *Tab) edited(msg prepared) tea.Cmd {
	if msg.err != nil {
		t.complain(msg.err)
		return nil
	}
	if t.form != nil {
		return nil
	}
	open := func() tea.Cmd {
		f := &form{tab: t, repo: msg.repo, amend: msg.amend, first: msg.last.Message}
		f.build()
		if draft := t.drafts[f.key()]; draft != "" && f.broken == nil {
			f.broken = f.editor.Load(draft)
		}
		t.form = f
		return nil
	}
	if !msg.amend || !msg.last.Remote {
		return open()
	}
	return t.area.shell.Confirm(tui.Prompt{Screen: "project/amend", Title: textAmendTitle, Question: t.text(textAmendRemote), Consequence: t.text(textAmendThen),
		Yes: textAmend, Danger: true}, open)
}

// key names the draft of f.
func (f *form) key() string {
	if f.amend {
		return f.repo.root + "\x00"
	}
	return f.repo.root
}

// build makes the editor, also again for another language.
func (f *form) build() {
	text := f.first
	if f.editor != nil {
		text = f.message()
	}
	f.editor, f.broken = kit.NewEditor(kit.EditorSpec{Wrap: true, Keys: kit.EditorKeys{Undo: kit.ActionEditorUndo, Redo: kit.ActionEditorRedo,
		Copy: kit.ActionEditorCopy, Cut: kit.ActionEditorCut, SelectAll: kit.ActionEditorSelectAll, Indent: tui.ActNext, Outdent: tui.ActPrevious,
		Wrap: kit.ActionEditorWrap, Numbers: kit.ActionEditorNumbers}}, f.tab.area.shell.Keys(Kind), f.tab.area.shell.Text())
	if f.broken == nil {
		f.broken = f.editor.Load(text)
	}
}

// editorKeys are the keys the message reads.
func editorKeys() []kit.Action {
	var out []kit.Action
	for _, a := range kit.EditorActions() {
		switch a.ID {
		case kit.ActionEditorUndo, kit.ActionEditorUndoZ, kit.ActionEditorRedo, kit.ActionEditorCopy, kit.ActionEditorCut, kit.ActionEditorSelectAll,
			kit.ActionEditorWrap, kit.ActionEditorNumbers:
			a.Pages = []string{string(Kind)}
			out = append(out, a)
		}
	}
	return out
}

func (f *form) message() string { text, _ := f.editor.Snapshot(); return text }

func (f *form) changed() bool {
	return f.broken == nil && f.message() != f.first && strings.TrimSpace(f.message()) != ""
}

func (f *form) input() kit.InputFocus {
	if f.stop != nil || f.broken != nil {
		return kit.InputNavigation
	}
	return f.editor.Input()
}

func (f *form) hints() []kit.Hint {
	label := textLeave
	if f.stop != nil {
		label = textStop
	}
	out := []kit.Hint{{Action: kit.ActionBack, Label: label, Kind: kit.HintAnswer}}
	if f.stop == nil && f.broken == nil {
		out = append(out, tui.EditorHints(f.editor)...)
	}
	return out
}

// formInput takes what reaches the tab while a commit is open.
func (t *Tab) formInput(msg tea.Msg) tea.Cmd {
	f := t.form
	if key, ok := msg.(tea.KeyPressMsg); msg == kit.ActionBack || ok && t.area.shell.Keys(Kind).Is(key, kit.ActionBack, f.input()) {
		f.back()
		return nil
	}
	if f.stop != nil || f.broken != nil {
		return nil
	}
	var got kit.EditorResult
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		got, _ = f.editor.Update(msg)
	case tea.PasteMsg:
		got, _ = f.editor.Paste(msg.Content)
	case kit.ActionID:
		got, _ = f.editor.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			f.editor.Wheel(msg.WheelSteps)
		} else {
			got, _ = f.editor.Click(msg)
		}
	}
	if got.Err != nil {
		t.complain(got.Err)
	}
	if got.Copy {
		return t.area.shell.Copy(got.Text)
	}
	return nil
}

// back stops a commit that runs, or leaves the message for later.
func (f *form) back() {
	if f.stop != nil {
		f.stopped = true
		f.stop()
		return
	}
	delete(f.tab.drafts, f.key())
	if f.changed() {
		f.tab.drafts[f.key()] = f.message()
	}
	f.tab.form = nil
}

// commit runs git commit with the hooks of the repository. It goes on when the tab closes.
func (t *Tab) commit() tea.Cmd {
	f := t.form
	if f.broken != nil {
		return nil
	}
	message := f.message()
	if strings.TrimSpace(message) == "" {
		t.area.shell.Notify(kit.MessageWarning, t.text(textNeedsMessage))
		return nil
	}
	ctx, stop := context.WithCancel(context.Background())
	f.stop, f.stopped, f.lines = stop, false, nil
	a, files, out, end := t.area, t.files, command.NewOutput(), make(chan committed, 1)
	a.commits[t] = f.repo.name
	go func() {
		summary, err := git.Commit(ctx, files, f.repo.root, message, f.amend, out)
		stop()
		a.shell.Post(func() tea.Cmd { delete(a.commits, t); return nil })
		end <- committed{form: f, summary: summary, err: err}
		out.End()
	}()
	return a.shell.For(t, hear(f, out, end))
}

// hear waits for lines, and after the last one for the end of the commit.
func hear(f *form, out *command.Output, end <-chan committed) tea.Cmd {
	return func() tea.Msg {
		lines, more := out.Take()
		msg := hookLines{form: f, lines: lines}
		if more {
			msg.next = func() tea.Msg { time.Sleep(pace); return hear(f, out, end)() }
		} else {
			msg.next = func() tea.Msg { return <-end }
		}
		return msg
	}
}

func (t *Tab) hear(msg hookLines) tea.Cmd {
	msg.form.lines = append(msg.form.lines, msg.lines...)
	if over := len(msg.form.lines) - maxSaid; over > 0 {
		msg.form.lines = msg.form.lines[over:]
	}
	return t.area.shell.For(t, msg.next)
}

// finish closes the form after a commit. After a refusal it stays, with the offer of a shell: there git and the hooks
// can ask what they need.
func (t *Tab) finish(msg committed) tea.Cmd {
	f := msg.form
	f.stop = nil
	if msg.err == nil {
		delete(t.drafts, f.key())
		if t.form == f {
			t.form = nil
		}
		first, _, _ := strings.Cut(msg.summary, "\n")
		t.area.shell.Notify(kit.MessageResult, t.text(textCommitted, command.Clean(first)))
		if len(f.lines) > 0 {
			return tea.Batch(t.Reload(), t.area.shell.Confirm(tui.Prompt{Screen: "project/hooks", Title: textHooksTitle, Question: t.text(textHooksSaid), Details: f.lines, Notice: true}, nil))
		}
		return t.Reload()
	}
	if f.stopped {
		t.area.shell.Notify(kit.MessageStatus, t.text(textCommitStopped))
		return t.Reload()
	}
	for line := range strings.SplitSeq(strings.TrimSpace(t.area.reason(msg.err)), "\n") {
		f.lines = append(f.lines, command.Clean(line))
	}
	if t.area.shell.Active() != tui.Tab(t) {
		t.area.shell.Notify(kit.MessageError, t.text(textRefused, f.repo.name))
		return t.Reload()
	}
	return tea.Batch(t.Reload(), t.area.shell.Confirm(tui.Prompt{Screen: "project/notcommitted", Title: textRefusedTitle, Question: t.text(textRefused, f.repo.name),
		Consequence: t.text(textRefusedThen), Details: f.lines, Yes: textOpenShell, No: textLeave}, func() tea.Cmd {
		return t.area.shell.Do(t.area.Shell)
	}))
}
