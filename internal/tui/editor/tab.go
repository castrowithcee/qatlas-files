package editor

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// maxTrouble is how many lines the reason of a failed save may take from the text.
const maxTrouble = 5

// Tab edits one file.
type Tab struct {
	*area
	at tui.Target
	// ctx ends with the tab, and stop ends it.
	ctx  context.Context
	stop context.CancelFunc

	// doc is the file as it was read or saved last, and text holds what the person makes of it. Both are nil until the
	// file is open; before, err may say why it is not.
	doc  *document.Document
	text *kit.Editor
	err  error
	home string
	// visited is the file Visit heard of last.
	visited fsys.Location
	// name is the path for the colours, which come from another goroutine.
	name atomic.Value

	// work says what runs, "" while nothing does. jobs counts it, and only the last one may answer.
	work kit.TextID
	jobs int
	// awaits says that a save runs and nobody has pressed a key since it began.
	awaits bool
	// trouble says why the last save failed, until the next one. broken says that a save left a part of the text in the
	// file.
	trouble string
	broken  bool

	unsaved
}

// opened is the answer to open.
type opened struct {
	job  int
	path string
	home string
	// files is nil where the host cannot be reached, and protected says that the user alone cannot read the file.
	files     fsys.FS
	protected bool
	doc       *document.Document
	err       error
}

// reread is the answer to reload. The text had the given revision when it began.
type reread struct {
	job      int
	doc      *document.Document
	revision uint64
	// protected says that the user alone cannot read the file.
	protected bool
	err       error
}

func newTab(a *area, at tui.Target) *Tab {
	t := &Tab{area: a, at: at}
	t.unsaved.begin(a.opts.Unsaved)
	t.ctx, t.stop = context.WithCancel(context.Background())
	return t
}

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	info := tui.Info{Target: t.at, Title: path.Base(t.at.Path), Place: t.at.Path}
	if t.text != nil {
		info.Changed, info.Note = t.text.Modified(), tui.EditorNote(t.shell.Text(), t.text)
	}
	switch {
	case t.text == nil:
	case t.work == textOpening:
		info.Note = t.say(textOpening, t.shell.HostName(t.at.Host))
	case t.work != "":
		info.Note = t.say(t.work) + "  " + info.Note
	case !t.doc.Exists:
		info.Note = t.say(textNewFile) + "  " + info.Note
	}
	return info
}

// Close implements tui.Tab.
func (t *Tab) Close() {
	t.stop()
	t.giveUp()
}

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	if t.text == nil {
		return kit.InputNavigation
	}
	return t.text.Input()
}

// Hints implements tui.Tab. The frame names saving itself.
func (t *Tab) Hints() []kit.Hint {
	if t.text == nil {
		return nil
	}
	return slices.DeleteFunc(tui.EditorHints(t.text), func(h kit.Hint) bool { return h.Action == kit.ActionSave })
}

// Awaits implements tui.Awaiter.
func (t *Tab) Awaits() bool { return t.awaits }

// Point implements tui.Pointer.
func (t *Tab) Point(at *kit.MouseMap, msg tea.MouseMsg) bool {
	return t.text != nil && t.text.Mouse(at, msg)
}

// begin starts a job.
func (t *Tab) begin(work kit.TextID) int {
	t.work = work
	t.jobs++
	return t.jobs
}

// ended reports whether the answer of a job is of use, and takes the job as done.
func (t *Tab) ended(job int) bool {
	if job != t.jobs {
		return false
	}
	t.work, t.awaits = "", false
	return true
}

// open reads the file. A path may still be relative to the home of the user.
func (t *Tab) open() tea.Cmd {
	t.err = nil
	out := opened{job: t.begin(textOpening), path: t.at.Path}
	ctx, host, connect := t.ctx, t.at.Host, t.opts.Connect
	return t.shell.For(t, func() tea.Msg {
		ctx, end := fsys.AsOne(ctx)
		defer end()
		var files fsys.FS
		if files, out.err = connect(ctx, host); out.err != nil {
			return out
		}
		out.home, out.err = files.Home(ctx)
		if !path.IsAbs(out.path) {
			if out.err != nil {
				return out
			}
			out.path = fsys.ExpandHome(out.home, out.path)
		}
		out.files = files
		out.doc, out.err = document.Open(ctx, files, out.path)
		out.protected = out.err == nil && protected(ctx, files, out.path)
		return out
	})
}

// show takes the file as open found it, and gives way to another tab that has it already or to the viewer.
func (t *Tab) show(msg opened) tea.Cmd {
	if !t.ended(msg.job) {
		return nil
	}
	at := t.at
	at.Path = msg.path
	if there := t.shell.Find(at); there != nil && there != tui.Tab(t) {
		_, cmd := t.shell.Swap(t, at)
		return cmd
	}
	t.at, t.home, t.err = at, msg.home, msg.err
	refused, gone := refusal(msg.err), msg.err == nil && !msg.doc.Exists
	if refused != "" && t.waiting != nil {
		// The text that was left can still be saved elsewhere.
		msg.doc, msg.err, t.err, refused = document.Unread(msg.files, at.Path), nil, nil, ""
	}
	if refused != "" {
		return t.handOver(refused)
	}
	if msg.err != nil {
		return nil
	}
	text, err := t.build(msg.doc.Text)
	if err != nil {
		t.err = err
		return nil
	}
	t.text = text
	t.protected = msg.protected
	t.take(msg.doc)
	if gone && t.opts.Missing != nil {
		return tea.Batch(t.restorePending(), t.opts.Missing(fsys.Location{Host: at.Host, Path: at.Path}))
	}
	return tea.Batch(t.restorePending(), t.visit())
}

// visit tells of a file that is there, once for each name.
func (t *Tab) visit() tea.Cmd {
	now := fsys.Location{Host: t.at.Host, Path: t.at.Path}
	if now == t.visited || t.opts.Visit == nil {
		return nil
	}
	t.visited = now
	return t.opts.Visit(now)
}

// refusal says why a file cannot be edited whatever the person does, or "".
func refusal(err error) kit.TextID {
	for kind, id := range map[error]kit.TextID{document.ErrTooLarge: textTooLarge, document.ErrBinary: textBinary,
		document.ErrEncoding: textEncoding, document.ErrSpecial: textSpecial} {
		if errors.Is(err, kind) {
			return id
		}
	}
	return ""
}

// handOver lets the viewer show the file in place of this tab.
func (t *Tab) handOver(why kit.TextID) tea.Cmd {
	at := t.at
	at.Kind = viewer.Kind
	shown, cmd := t.shell.Swap(t, at)
	v, ok := shown.(*viewer.Tab)
	if !ok {
		return nil // err still says why
	}
	t.shell.Notify(kit.MessageWarning, t.say(why, kit.Escape(path.Base(at.Path))))
	if why == textBinary || why == textEncoding {
		return tea.Batch(cmd, v.ShowBytes())
	}
	return cmd
}

// live is the text in the language in force. An editor cannot change its translator, and a new one would forget what
// can be undone.
type live struct{ shell *tui.Shell }

func (l live) Lookup(id kit.TextID, args ...any) string { return l.shell.Text().Lookup(id, args...) }
func (l live) Find(id kit.TextID) (string, bool)        { return l.shell.Text().Find(id) }

func (t *Tab) build(text string) (*kit.Editor, error) {
	return kit.NewEditor(kit.EditorSpec{Keys: editorKeys(), MaxBytes: document.MaxBytes, Indent: indentOf(t.at.Path, text), Numbers: true,
		Highlight: func(text string) [][]kit.TextSpan { return viewer.Colors(t.name.Load().(string), text) }},
		t.shell.Keys(Kind), live{t.shell})
}

// indentOf is what the tab key inserts: the indent of the first indented line, else what suits the file.
func indentOf(name, text string) string {
	for line := range strings.Lines(text) {
		bare := strings.TrimLeft(line, " \t")
		if white := line[:len(line)-len(bare)]; white != "" && strings.TrimSpace(bare) != "" {
			if white[0] == '\t' {
				return "\t"
			}
			return strings.Repeat(" ", min(len(strings.TrimRight(white, "\t")), 8))
		}
	}
	// YAML takes no tabs.
	if ending := path.Ext(name); ending == ".yaml" || ending == ".yml" {
		return "  "
	}
	return "\t"
}

// take puts doc into the editor, which forgets what it had.
func (t *Tab) take(doc *document.Document) {
	t.name.Store(t.at.Path)
	if err := t.text.Load(doc.Text); err != nil {
		t.shell.Notify(kit.MessageError, err.Error())
		return
	}
	t.doc, t.trouble, t.broken, t.dirty = doc, "", false, true
}

// askReload reads the file again, after a yes where that loses changes.
func (t *Tab) askReload() tea.Cmd {
	if t.text == nil {
		return t.open()
	}
	if !t.text.Modified() {
		return t.reload()
	}
	return t.shell.Confirm(tui.Prompt{Screen: "editor/reload", Title: kit.TextKeyReload, Question: t.say(textReloadAsk, path.Base(t.at.Path)),
		Consequence: t.say(textReloadThen), Yes: kit.TextKeyDiscard, Danger: true}, t.reload)
}

func (t *Tab) reload() tea.Cmd {
	_, revision := t.text.Snapshot()
	out := reread{job: t.begin(textOpening), revision: revision}
	ctx, doc := t.ctx, t.doc
	return t.shell.For(t, func() tea.Msg {
		out.doc, out.err = document.Open(ctx, doc.Files, doc.Path)
		if out.err == nil && doc.Exists && !out.doc.Exists {
			out.err = fsys.ErrNotExist
		}
		out.protected = out.err == nil && protected(ctx, doc.Files, doc.Path)
		return out
	})
}

// replaceText takes the file anew, unless someone has typed since it was asked for.
func (t *Tab) replaceText(msg reread) tea.Cmd {
	if !t.ended(msg.job) {
		return nil
	}
	_, revision := t.text.Snapshot()
	switch {
	case msg.err != nil:
		why := t.reason(msg.err)
		if id := refusal(msg.err); id != "" {
			why = t.say(textNoText)
		}
		t.shell.Notify(kit.MessageError, t.say(textNotLoaded, oneLine(why)))
	case revision != msg.revision:
		t.shell.Notify(kit.MessageWarning, t.say(textTyped))
	default:
		t.protected = msg.protected
		t.take(msg.doc)
	}
	return nil
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	cmd := t.handle(msg)
	if t.text == nil {
		return cmd
	}
	return tea.Batch(cmd, t.shell.For(t, t.text.Recolor()), t.keepSoon())
}

func (t *Tab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case opened:
		return t.show(msg)
	case reread:
		return t.replaceText(msg)
	case saved:
		return t.settle(msg)
	case keepNow:
		return t.keep()
	case kept:
		return t.kept(msg)
	}
	if t.text == nil {
		return nil
	}
	return t.toText(msg)
}

// toText hands msg to the editor of the kit and does what that asks for.
func (t *Tab) toText(msg tea.Msg) tea.Cmd {
	var res kit.EditorResult
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		t.awaits = false
		res, _ = t.text.Update(msg)
	case tea.PasteMsg:
		t.awaits = false
		res, _ = t.text.Paste(msg.Content)
	case kit.ActionID:
		res, _ = t.text.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			t.text.Wheel(msg.WheelSteps)
			return nil
		}
		res, _ = t.text.Click(msg)
	default:
		t.text.Handle(msg)
	}
	t.dirty = t.dirty || res.Changed
	switch {
	case errors.Is(res.Err, kit.ErrEditorTooLarge):
		t.shell.Notify(kit.MessageError, t.say(textFull))
	case res.Err != nil:
		t.shell.Notify(kit.MessageError, res.Err.Error())
	case res.Copy:
		return t.shell.Copy(res.Text)
	}
	return nil
}

// reason is err as a sentence, or in several lines.
func (t *Tab) reason(err error) string {
	return fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), err)
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	room := max(r.Width-2, 1)
	var lines []string
	if t.text == nil {
		say := t.say(textOpening, t.shell.HostName(t.at.Host))
		if t.err != nil {
			say = t.say(textFailed, t.reason(t.err))
		}
		for _, line := range append([]string{""}, fileinfo.Wrap(say, room)...) {
			lines = append(lines, " "+line)
		}
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), nil
	}
	if why := t.notKept(); why != "" {
		lines = append(lines, " "+r.Styles.Render(kit.StyleWarn, r.Styles.Truncate(kit.Escape(why), room)))
	}
	if t.trouble != "" {
		wrapped := fileinfo.Wrap(t.trouble, room)
		for _, line := range wrapped[:min(len(wrapped), maxTrouble)] {
			lines = append(lines, " "+r.Styles.Render(kit.StyleFail, line))
		}
	}
	view, targets := tui.EditorView(t.text, r.Styles, r.Width, r.Height-len(lines))
	return strings.Join(append(lines, view), "\n"), kit.OffsetTargets(targets, 0, len(lines))
}
