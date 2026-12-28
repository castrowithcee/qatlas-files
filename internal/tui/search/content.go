package search

import (
	"cmp"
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
	"github.com/castrowithcee/qatlas-files/internal/grep"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// contentTab searches the content of the files below one folder.
type contentTab struct {
	shell *tui.Shell
	opts  Options
	// at is the root, absolute once files is set.
	at    fsys.Location
	files fsys.FS
	err   error

	query       grep.Query
	hidden, all bool

	// search is the last one, nil before the first. runs counts them, stop ends what opens or searches, and stopped says
	// that the person ended it early.
	search  *grep.Search
	status  grep.Status
	runs    int
	stop    context.CancelFunc
	stopped bool
	list    results
	// matches and found count the matches and files in the list.
	matches, found int

	previews bool
	preview  aside
	width    int
}

func newContentTab(s *tui.Shell, o Options, at fsys.Location) *contentTab {
	return &contentTab{shell: s, opts: o, at: at, previews: true, stop: func() {}}
}

func (t *contentTab) text(id kit.TextID, args ...any) string {
	return t.shell.Text().Lookup(id, args...)
}

// open connects to the host and finds the root.
func (t *contentTab) open() tea.Cmd {
	ctx, stop := context.WithCancel(context.Background())
	t.stop, t.err = stop, nil
	return t.shell.For(t, openRoot(ctx, t.opts.Connect, t.at))
}

const (
	fieldText    kit.FieldID = "text"
	fieldNames   kit.FieldID = "names"
	fieldOptions kit.FieldID = "options"

	optionRegexp kit.ChoiceID = "regexp"
	optionCase   kit.ChoiceID = "case"
	optionWord   kit.ChoiceID = "word"
)

// ask asks what to search for.
func (t *contentTab) ask() tea.Cmd {
	options := []struct {
		id   kit.ChoiceID
		text kit.TextID
		on   *bool
	}{{optionRegexp, textRegexp, &t.query.Regexp}, {optionCase, textCase, &t.query.Case}, {optionWord, textWord, &t.query.Word}}
	var choices []kit.Choice
	var selected []kit.ChoiceID
	for _, o := range options {
		choices = append(choices, kit.Choice{ID: o.id, Label: o.text})
		if *o.on {
			selected = append(selected, o.id)
		}
	}
	return t.shell.AskForm(tui.FormPrompt{
		Screen: "grep/query", Title: textContentTitle, Yes: kit.TextKeySearch, Replace: len([]rune(t.query.Text)),
		Fields: []kit.FormField{
			{ID: fieldText, Kind: kit.FieldText, Label: textContentText, Value: kit.FormValue{Text: t.query.Text}},
			{ID: fieldNames, Kind: kit.FieldText, Label: textContentNames, Hint: textNamesHint, Value: kit.FormValue{Text: t.query.Names}},
			{ID: fieldOptions, Kind: kit.FieldMultiple, Label: textContentOptions, Choices: choices, Value: kit.FormValue{Selected: selected}},
		},
		Check: func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			wrong := map[kit.FieldID]string{}
			if values[fieldText].Text == "" {
				wrong[fieldText] = t.text(textNoText)
			}
			if grep.CheckNames(values[fieldNames].Text) != nil {
				wrong[fieldNames] = t.text(textWrongNames)
			}
			return wrong
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			t.query.Text, t.query.Names = values[fieldText].Text, values[fieldNames].Text
			for _, o := range options {
				*o.on = false
				for _, id := range values[fieldOptions].Selected {
					*o.on = *o.on || id == o.id
				}
			}
			return t.again()
		},
	})
}

// again searches anew.
func (t *contentTab) again() tea.Cmd {
	if t.files == nil {
		if t.err != nil {
			return t.open()
		}
		return nil
	}
	if t.query.Text == "" {
		return nil
	}
	t.stop()
	ctx, stop := context.WithCancel(context.Background())
	t.stop, t.stopped = stop, false
	t.status, t.list, t.matches, t.found = grep.Status{}, results{height: t.list.height}, 0, 0
	t.runs++
	t.search = grep.Start(ctx, grep.Tree{Files: t.files, Root: t.at.Path, Remote: t.at.Host != "", Hidden: t.hidden, All: t.all}, t.query)
	return t.wait()
}

// wait looks for more after a while.
func (t *contentTab) wait() tea.Cmd {
	run := t.runs
	return t.shell.For(t, tea.Tick(refresh, func(time.Time) tea.Msg { return tick{run} }))
}

// take brings what was found meanwhile into the list.
func (t *contentTab) take() tea.Cmd {
	if t.search == nil || t.stopped {
		return nil
	}
	found, status := t.search.Since(t.matches)
	t.status = status
	t.matches += len(found)
	for i := range found {
		m := &found[i]
		if last := len(t.list.rows) - 1; last < 0 || t.list.rows[last].path != m.Path {
			t.list.rows = append(t.list.rows, row{path: m.Path, text: m.Path})
			t.found++
		}
		t.list.rows = append(t.list.rows, matchRow(m))
	}
	if !t.list.chosen && len(t.list.rows) > 1 {
		t.list.mark = 1
	}
	if status.Done {
		return nil
	}
	return t.wait()
}

// matchRow leaves out the space before the line and shows a tab as one.
func matchRow(m *grep.Match) row {
	r := row{path: m.Path, match: m, text: strings.ReplaceAll(m.Text, "\t", " ")}
	lead := 0
	if !m.Skipped {
		lead = len(r.text) - len(strings.TrimLeft(r.text, " "))
		if len(m.Hits) > 0 {
			lead = min(lead, m.Hits[0][0])
		}
	}
	r.text = r.text[lead:]
	for _, h := range m.Hits {
		r.marks = append(r.marks, [2]int{h[0] - lead, h[1] - lead})
	}
	return r
}

// Info implements tui.Tab.
func (t *contentTab) Info() tui.Info {
	title := t.text(textContentName)
	if t.query.Text != "" {
		title = t.text(textContentTab, t.query.Text)
	}
	return tui.Info{Target: tui.Target{Kind: ContentKind, Host: t.at.Host, Path: t.at.Path}, Title: title, Place: cmp.Or(t.at.Path, "~")}
}

// target is where the marked row opens, with the part of the file to show.
func (t *contentTab) target() (to tui.Target, part excerpt.Span, ok bool) {
	r, ok := t.list.marked()
	if r.match != nil {
		part = excerpt.Span{Start: r.match.Start, End: r.match.End}
	}
	return tui.Target{Kind: viewer.Kind, Host: t.at.Host, Path: path.Join(t.at.Path, r.path)}, part, ok
}

// openMarked shows the marked match in a tab of its own, since going through the matches needs the list again.
func (t *contentTab) openMarked() tea.Cmd {
	to, part, ok := t.target()
	if !ok {
		return nil
	}
	cmd := t.shell.Open(to, tui.InNewTab)
	if v, ok := t.shell.Active().(*viewer.Tab); ok {
		cmd = tea.Batch(cmd, v.ShowMatch(part))
	}
	return cmd
}

func (t *contentTab) showInFolder() tea.Cmd {
	to, _, _ := t.target()
	to.Kind = t.opts.Folder
	return t.shell.Open(to, tui.InNewTab)
}

// Close implements tui.Tab.
func (t *contentTab) Close() {
	t.stop()
	t.preview.Clear()
}

// Input implements tui.Tab.
func (t *contentTab) Input() kit.InputFocus { return kit.InputNavigation }

// Hints implements tui.Tab.
func (t *contentTab) Hints() []kit.Hint {
	out := []kit.Hint{{Action: kit.ActionSearch, Label: kit.TextKeySearch}}
	if len(t.list.rows) > 0 {
		out = append(out, kit.Hint{Action: tui.ActEnter, Label: textOpen, Priority: 1})
	}
	if t.searching() {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	}
	return out
}

func (t *contentTab) searching() bool { return t.search != nil && !t.stopped && !t.status.Done }

// Update implements tui.Tab.
func (t *contentTab) Update(msg tea.Msg) tea.Cmd { return tea.Batch(t.handle(msg), t.look()) }

func (t *contentTab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case opened:
		if msg.err != nil {
			t.err = msg.err
			return nil
		}
		t.files, t.at.Path = msg.files, msg.root
		return t.again()
	case tick:
		if msg.reads == t.runs {
			return t.take()
		}
	case viewer.Previewed:
		t.preview.Take(msg)
	case tea.KeyPressMsg:
		keys := t.shell.Keys(ContentKind)
		for _, id := range append(listKeys, listOnlyKey...) {
			if keys.Is(msg, id, kit.InputNavigation) {
				return t.act(id)
			}
		}
	case kit.ActionID:
		return t.act(msg)
	case kit.MouseResult:
		return t.mouse(msg)
	}
	return nil
}

func (t *contentTab) act(id kit.ActionID) tea.Cmd {
	switch id {
	case tui.ActEnter:
		return t.openMarked()
	case kit.ActionSearch:
		return t.ask()
	case kit.ActionBack:
		if t.searching() {
			_ = t.take()
			t.stop()
			t.stopped = true
		}
	default:
		t.list.act(id)
	}
	return nil
}

// PointAt implements tui.EntryPointer.
func (t *contentTab) PointAt(r kit.MouseResult) (tui.Pointed, bool) { return t.list.pointAt(r, t.at) }

func (t *contentTab) mouse(r kit.MouseResult) tea.Cmd {
	if r.WheelSteps != 0 {
		t.list.move(r.WheelSteps)
		return nil
	}
	if r.Action == kit.ActionSearch {
		return t.ask()
	}
	i, ok := t.list.clicked(r)
	if !ok {
		return nil
	}
	t.list.move(i - t.list.mark)
	if r.Double {
		return t.openMarked()
	}
	return nil
}

// look lets the preview follow the marked match.
func (t *contentTab) look() tea.Cmd {
	to, part, ok := t.target()
	if _, width := columns(t.width, t.previews); !ok || width == 0 {
		t.preview.Clear()
		return nil
	}
	return t.shell.For(t, t.preview.ShowMatch(t.files, fsys.Location{Host: to.Host, Path: to.Path}, fsys.Info{Mode: fs.ModeSymlink}, part))
}

// Draw implements tui.Tab.
func (t *contentTab) Draw(r tui.Room) (string, []kit.Target) {
	t.width = r.Width
	lines := []string{t.asked(r.Styles, r.Width), t.state(r.Styles, r.Width), ""}
	targets := []kit.Target{{Rect: kit.Rect{Width: r.Width, Height: 1}, Action: kit.ActionSearch, Item: "query"}}
	if say := t.failure(); say != "" {
		for _, line := range fileinfo.Wrap(say, max(r.Width-2, 1)) {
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

// failure says why there is nothing to list, or "".
func (t *contentTab) failure() string {
	err := t.err
	if err == nil && !t.stopped && t.matches == 0 {
		err = t.status.Err
	}
	var syntax *grep.SyntaxError
	var call *fsys.Error
	switch {
	case err == nil:
		return ""
	case errors.As(err, &syntax):
		return t.text(textSyntax, syntax.Detail)
	case errors.As(err, &call) && call.Op == fsys.OpRun && (errors.Is(err, fsys.ErrNotExist) || errors.Is(err, fsys.ErrUnsupported)):
		return t.text(textNoTool)
	}
	return t.text(textFailed, fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), err))
}

// asked is the line that says what is searched.
func (t *contentTab) asked(styles kit.Styles, width int) string {
	label := " " + t.text(textQuery) + " "
	with := ""
	for _, o := range []struct {
		on   bool
		text string
	}{{t.query.Names != "", t.query.Names}, {t.query.Regexp, t.text(textRegexp)}, {t.query.Case, t.text(textCase)}, {t.query.Word, t.text(textWord)}} {
		if o.on {
			with += " · " + o.text
		}
	}
	return styles.Truncate(styles.Render(kit.StyleTitle, label)+kit.Escape(t.query.Text)+styles.Render(kit.StyleHint, kit.Escape(with)), max(width-1, 0))
}

// state is the line under the query: what was found, with what, and what is missing.
func (t *contentTab) state(styles kit.Styles, width int) string {
	st, style := t.status, kit.StyleHint
	var parts []string
	say := func(on bool, id kit.TextID, args ...any) {
		if on {
			parts = append(parts, t.text(id, args...))
		}
	}
	warn := func(on bool, id kit.TextID, args ...any) {
		if say(on, id, args...); on {
			style = kit.StyleWarn
		}
	}
	say(t.files == nil && t.err == nil, textOpening, t.shell.HostName(t.at.Host))
	say(t.files != nil && t.search == nil, textNothingAsked)
	if t.search != nil {
		say(true, textMatches, t.matches, t.found)
		say(t.searching() && !st.Listed, textListing)
		say(t.searching() && st.Listed, textSearching, st.Files)
		say(st.Done && st.Listed, textSearched, st.Files)
		say(st.Tool != "", textWithTool, st.Tool)
	}
	say(t.hidden, textWithHidden)
	say(t.all, textWithAll)
	warn(t.stopped, textContentStopped)
	warn(st.Full, textFull)
	warn(st.Cut, textCut)
	if st.Err != nil && !t.stopped && t.matches > 0 {
		warn(true, textContentBroken, fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), st.Err))
	}
	say(st.Unreadable > 0, textContentUnreadable, st.Unreadable)
	say(st.LongLines > 0, textLongLines, st.LongLines)
	return " " + styles.Render(style, styles.Truncate(kit.Escape(strings.Join(parts, " · ")), max(width-1, 0)))
}
