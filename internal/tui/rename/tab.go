package rename

import (
	"context"
	"errors"
	"path"
	"regexp"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
)

const (
	// maxWrong is how many mistakes stand above the names.
	maxWrong = 5
	// minFolders is the least width of a tab that shows the folders beside the names.
	minFolders = 40
)

// Tab is one list of names.
type Tab struct {
	shell *tui.Shell
	opts  Options
	request
	at tui.Target
	// ctx ends with the tab, and stop ends it.
	ctx  context.Context
	stop context.CancelFunc

	// infos are the entries as they were when the list opened, and shown their names as they stand in text. Both are
	// nil until then; err may say why.
	infos []fsys.Info
	shown []string
	text  *kit.Editor
	err   error
	// folders name the folder of each entry where they are not all in the same one.
	folders []string

	// checking says that the names are being checked, and awaits that nobody has pressed a key since.
	checking, awaits bool
	// wrong says what is wrong with the names, until the next check.
	wrong []string
}

type opened struct {
	infos []fsys.Info
	err   error
}

// checked is the answer to check. The text had the given revision when it began.
type checked struct {
	revision uint64
	names    []fileops.NewName
	work     *fileops.Renaming
	wrong    []fileops.Wrong
	err      error
}

func (t *Tab) say(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

func (t *Tab) reason(err error) string {
	return fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), err)
}

func (t *Tab) open() tea.Cmd {
	ctx, connect, host, paths := t.ctx, t.opts.Connect, t.host, t.paths
	return t.shell.For(t, func() tea.Msg {
		files, err := connect(ctx, host)
		if err != nil {
			return opened{err: err}
		}
		infos, err := fileops.See(ctx, files, paths)
		return opened{infos, err}
	})
}

func (t *Tab) show(msg opened) {
	if t.err = msg.err; t.err != nil {
		return
	}
	for _, p := range t.paths {
		t.shown = append(t.shown, folder.Typeable(path.Base(p)))
	}
	text, err := kit.NewEditor(kit.EditorSpec{Keys: tui.EditorKeys(), Numbers: true}, t.shell.Keys(Kind), tui.LiveText(t.shell))
	if err == nil {
		err = text.Load(strings.Join(t.shown, "\n"))
	}
	if err != nil {
		t.err = err
		return
	}
	t.infos, t.text, t.folders = msg.infos, text, folders(t.paths)
}

// folders are the folders of paths below the one that holds them all, or nil where there is only one.
func folders(paths []string) []string {
	common, several := path.Dir(paths[0]), false
	for _, p := range paths {
		dir := path.Dir(p)
		several = several || dir != path.Dir(paths[0])
		for common != "/" && dir != common && !strings.HasPrefix(dir, common+"/") {
			common = path.Dir(common)
		}
	}
	if !several {
		return nil
	}
	var out []string
	for _, p := range paths {
		below := strings.TrimPrefix(strings.TrimPrefix(path.Dir(p), common), "/")
		out = append(out, path.Clean("./"+below)+"/")
	}
	return out
}

// Info implements tui.Tab. Its place is the folder of the line with the cursor, and its note the name that had.
func (t *Tab) Info() tui.Info {
	info := tui.Info{Target: t.at, Title: t.say(textTitle), Place: t.at.Path}
	if t.text == nil {
		return info
	}
	info.Changed, info.Note = t.text.Modified(), tui.EditorNote(t.shell.Text(), t.text)
	if line, _ := t.text.Position(); line <= len(t.paths) {
		info.Place = path.Dir(t.paths[line-1])
		info.Note = t.say(textWas, path.Base(t.paths[line-1])) + "  " + info.Note
	}
	if t.checking {
		info.Note = t.say(textChecking) + "  " + info.Note
	}
	return info
}

// Selected is the folder the list came from, for a new tab.
func (t *Tab) Selected() (tui.Target, bool) { return t.from, true }

// Close implements tui.Tab.
func (t *Tab) Close() { t.stop() }

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	if t.text == nil {
		return kit.InputNavigation
	}
	return t.text.Input()
}

// Hints implements tui.Tab. The frame names renaming itself.
func (t *Tab) Hints() []kit.Hint {
	if t.text == nil {
		return nil
	}
	var out []kit.Hint
	for _, h := range tui.EditorHints(t.text) {
		if h.Action != kit.ActionSave {
			out = append(out, h)
		}
	}
	return out
}

// Awaits implements tui.Awaiter.
func (t *Tab) Awaits() bool { return t.awaits }

// Point implements tui.Pointer.
func (t *Tab) Point(at *kit.MouseMap, msg tea.MouseMsg) bool {
	return t.text != nil && t.text.Mouse(at, msg)
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case opened:
		t.show(msg)
	case checked:
		cmd = t.settle(msg)
	default:
		if t.text != nil {
			cmd = t.toText(msg)
		}
	}
	if t.text == nil {
		return cmd
	}
	return tea.Batch(cmd, t.shell.For(t, t.text.Recolor()))
}

func (t *Tab) toText(msg tea.Msg) tea.Cmd {
	switch msg.(type) {
	case tea.KeyPressMsg, tea.PasteMsg:
		t.awaits = false
	}
	res := tui.EditorInput(t.text, msg)
	if res.Err != nil {
		t.shell.Notify(kit.MessageError, res.Err.Error())
	}
	if res.Copy {
		return t.shell.Copy(res.Text)
	}
	return nil
}

func (t *Tab) idle() kit.TextID {
	switch {
	case t.text == nil:
		return textNotOpen
	case t.checking:
		return textChecking
	}
	return ""
}

// names reads the list. It returns nil where the lines are not as many as the entries.
func (t *Tab) names(text string) []fileops.NewName {
	lines := strings.Split(text, "\n")
	if last := len(lines) - 1; last == len(t.paths) && lines[last] == "" {
		lines = lines[:last]
	}
	if len(lines) != len(t.paths) {
		t.wrong = []string{t.say(textLines, len(lines), len(t.paths))}
		return nil
	}
	out := make([]fileops.NewName, len(lines))
	for i, line := range lines {
		// What no line can hold shows as another character, which is no new name.
		if line == t.shown[i] {
			line = path.Base(t.paths[i])
		}
		out[i] = fileops.NewName{Path: t.paths[i], Name: line, Was: t.infos[i]}
	}
	return out
}

// check looks whether all names can be given and then shows what will happen.
func (t *Tab) check() tea.Cmd {
	text, revision := t.text.Snapshot()
	t.wrong = nil
	names := t.names(text)
	if names == nil {
		return nil
	}
	if len(renamed(names)) == 0 {
		t.shell.Notify(kit.MessageStatus, t.say(textNoChange))
		return nil
	}
	t.checking, t.awaits = true, true
	work := fileops.NewRenaming(fileops.RenameSpec{Host: t.host, Names: names, Connect: t.opts.Connect, Journal: t.opts.Journal})
	ctx := t.ctx
	return t.shell.For(t, func() tea.Msg {
		wrong, err := work.Check(ctx)
		return checked{revision, names, work, wrong, err}
	})
}

// renamed are the names that differ.
func renamed(names []fileops.NewName) []fileops.NewName {
	var out []fileops.NewName
	for _, n := range names {
		if n.Name != path.Base(n.Path) {
			out = append(out, n)
		}
	}
	return out
}

func (t *Tab) settle(msg checked) tea.Cmd {
	t.checking, t.awaits = false, false
	if _, now := t.text.Snapshot(); now != msg.revision {
		t.shell.Notify(kit.MessageWarning, t.say(textTyped))
		return nil
	}
	if msg.err != nil {
		t.wrong = []string{about(msg.err, t.reason(msg.err))}
		return nil
	}
	why := make([]string, len(msg.names))
	for i, n := range msg.names {
		if n.Name != path.Base(n.Path) && n.Name != folder.Typeable(n.Name) {
			why[i] = t.say(textControl)
		}
	}
	for _, w := range msg.wrong {
		switch w.Problem {
		case fileops.Twice:
			why[w.Index] = t.say(textTwice, w.Other+1)
		case fileops.Refused:
			why[w.Index] = t.reason(w.Err)
		default:
			why[w.Index] = t.say(folder.ProblemText(w.Problem))
		}
	}
	for i, one := range why {
		if one != "" {
			t.wrong = append(t.wrong, t.say(textLine, i+1, one))
		}
	}
	if len(t.wrong) > 0 {
		return nil
	}
	return t.preview(msg)
}

// about puts the path before the reason where err names one.
func about(err error, why string) string {
	if at := (*fsys.Error)(nil); errors.As(err, &at) && at.Path != "" {
		return at.Path + ": " + why
	}
	return why
}

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	room := max(r.Width-2, 1)
	var lines []string
	if t.text == nil {
		say := t.say(textOpening, t.shell.HostName(t.host))
		if t.err != nil {
			say = about(t.err, t.reason(t.err))
		}
		for _, line := range append([]string{""}, fileinfo.Wrap(say, room)...) {
			lines = append(lines, " "+line)
		}
		return strings.Join(lines[:min(len(lines), r.Height)], "\n"), nil
	}
	wrong := t.wrong
	if most := min(maxWrong, max(r.Height/2, 1)); len(wrong) > most {
		wrong = append(append([]string(nil), wrong[:most-1]...), t.say(textMore, len(wrong)-most+1))
	}
	for _, line := range wrong {
		lines = append(lines, " "+r.Styles.Render(kit.StyleFail, r.Styles.Truncate(kit.Escape(line), room)))
	}
	beside := t.besides(r.Width)
	view, targets := tui.EditorView(t.text, r.Styles, r.Width-beside, r.Height-len(lines))
	if beside > 0 {
		view = t.withFolders(r.Styles, view, beside)
	}
	return strings.Join(append(lines, view), "\n"), kit.OffsetTargets(targets, beside, len(lines))
}

// besides is the width of the folders beside the names, or 0 where none show.
func (t *Tab) besides(width int) int {
	longest := 0
	for _, name := range t.folders {
		longest = max(longest, ansi.StringWidth(kit.Escape(name)))
	}
	if longest == 0 || width < minFolders {
		return 0
	}
	return min(longest, width/3) + 2
}

// numbered is a row that begins with the number of its line, maybe after the mark of a match.
var numbered = regexp.MustCompile(`^(?:\S )? *(\d+) `)

// withFolders puts the folder of each entry before its line. The editor does not tell which lines show, but it numbers
// them, and without the numbers the folders stay away as well.
func (t *Tab) withFolders(styles kit.Styles, view string, width int) string {
	rows, last := strings.Split(view, "\n"), 0
	for i, row := range rows {
		name := ""
		if found := numbered.FindStringSubmatch(ansi.Strip(row)); found != nil {
			// In a wrapped line the name itself could begin with a number.
			if n, _ := strconv.Atoi(found[1]); (last == 0 || n == last+1) && n > 0 {
				if last = n; n <= len(t.folders) {
					name = kit.Escape(t.folders[n-1])
				}
			}
		}
		if cut := ansi.StringWidth(name) - (width - 2); cut > 0 {
			mark := styles.Glyph(kit.GlyphEllipsis)
			name = ansi.TruncateLeft(name, cut+ansi.StringWidth(mark), mark)
		}
		rows[i] = styles.Render(kit.StyleHint, kit.Pad(" "+name, width)) + row
	}
	return strings.Join(rows, "\n")
}
