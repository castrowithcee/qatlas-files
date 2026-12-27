package folder

import (
	"path"
	"reflect"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// Tab shows one folder, or two side by side of which one is active.
type Tab struct {
	shell *tui.Shell
	opts  Options
	shelf *Shelf
	// panes holds a second folder once there was one. It stays when only one shows.
	panes  []*pane
	active int
	split  bool
	// view is how folders show, as it was kept last.
	view store.FolderView
	// width is that of the last drawing.
	width int
	// preview shows the marked entry of the active folder.
	preview viewer.Preview
	// told holds what no tab says a second time, by place.
	told map[fsys.Location]bool
}

func newTab(s *tui.Shell, o Options, shared *Shelf, told map[fsys.Location]bool, loc fsys.Location) (*Tab, tea.Cmd) {
	t := &Tab{shell: s, opts: o, shelf: shared, told: told}
	// A file that cannot be read gives the defaults; the frame says so at the start.
	t.view, _, _ = o.View.Load()
	p := &pane{tab: t}
	t.panes = []*pane{p}
	return t, p.open(loc, stepStay)
}

func (t *Tab) here() *pane { return t.panes[t.active] }

func (t *Tab) text(id kit.TextID, args ...any) string { return t.shell.Text().Lookup(id, args...) }

// Info implements tui.Tab.
func (t *Tab) Info() tui.Info {
	p := t.here()
	loc := p.wanted
	if p.browser != nil {
		loc = p.at.location()
	}
	title := path.Base(loc.Path)
	if loc.Path == "" {
		title = "~"
	}
	return tui.Info{Target: tui.Target{Kind: Kind, Host: loc.Host, Path: loc.Path}, Title: title}
}

// Selected is the marked entry. A file opens its folder with the mark on it.
func (t *Tab) Selected() (tui.Target, bool) {
	loc, _, ok := t.here().marked()
	return tui.Target{Kind: Kind, Host: loc.Host, Path: loc.Path}, ok
}

// File is the marked entry where that is no folder.
func (t *Tab) File() (fsys.Location, bool) {
	loc, info, ok := t.here().marked()
	return loc, ok && !info.Mode.IsDir()
}

// Workplace implements tui.Worker.
func (t *Tab) Workplace() (tui.Workplace, bool) {
	p := t.here()
	if p.browser == nil {
		return tui.Workplace{}, false
	}
	out := tui.Workplace{Host: p.at.host, Dir: p.at.dir, Windows: p.files.Can(fsys.WindowsNames)}
	for _, names := range p.browser.Selection() {
		out.Selected = append(out.Selected, join(names))
	}
	if loc, _, ok := p.marked(); ok && len(out.Selected) == 0 {
		out.Selected = []string{loc.Path}
	}
	return out, true
}

// ReadOnly implements tui.ReadOnly.
func (t *Tab) ReadOnly() bool { return t.here().at.archive != "" }

// Reload implements tui.Worker.
func (t *Tab) Reload() tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range t.panes {
		cmds = append(cmds, p.act(kit.ActionReload))
	}
	return tea.Batch(cmds...)
}

// Go opens loc in the active folder, which keeps the way back.
func (t *Tab) Go(to tui.Target) tea.Cmd {
	return t.here().open(fsys.Location{Host: to.Host, Path: to.Path}, stepNew)
}

// Bookmarks are the places someone may want to come back to: the marked entry, if any, and then the folder itself.
func (t *Tab) Bookmarks() []tui.Bookmark {
	p := t.here()
	if p.browser == nil {
		return nil
	}
	at := func(path string) store.Place { return store.Place{Host: p.at.host, Home: p.me.home, Path: path} }
	var out []tui.Bookmark
	if loc, info, ok := p.marked(); ok {
		kind := store.SingleFile
		if info.Mode.IsDir() {
			kind = store.Folder
		}
		out = append(out, tui.Bookmark{Place: at(loc.Path), Kind: kind})
	}
	return append(out, tui.Bookmark{Place: at(p.at.location().Path), Kind: store.Folder})
}

// Destination is the other of two folders, where copies and moves go.
func (t *Tab) Destination() (fsys.Location, bool) {
	if !t.split {
		return fsys.Location{}, false
	}
	p := t.panes[1-t.active]
	return p.at.location(), p.browser != nil
}

// Close implements tui.Tab.
func (t *Tab) Close() {
	for _, p := range t.panes {
		p.close()
	}
	t.preview.Clear()
}

// Input implements tui.Tab.
func (t *Tab) Input() kit.InputFocus {
	if b := t.here().browser; b != nil {
		return b.Input()
	}
	return kit.InputNavigation
}

// Update implements tui.Tab.
func (t *Tab) Update(msg tea.Msg) tea.Cmd {
	cmd := t.handle(msg)
	if d, ok := msg.(described); ok {
		cmd = d.pane.described(d)
	}
	return tea.Batch(cmd, t.look(), t.seeRights())
}

// look lets the preview follow the marked entry. It reads nothing while there is no room to show it.
func (t *Tab) look() tea.Cmd {
	loc, info, ok := t.here().marked()
	if _, width := t.columns(t.width); !ok || width == 0 {
		t.preview.Clear()
		return nil
	}
	// A folder that is read again knows its entries a moment later.
	if info.Name == "" {
		return nil
	}
	return t.shell.For(t, t.preview.Show(t.here().files, loc, info))
}

func (t *Tab) handle(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case arrived:
		return msg.pane.arrive(msg)
	case part:
		return msg.pane.receive(msg)
	case looked:
		return msg.pane.surround(msg)
	case projectSeen:
		return msg.pane.showPin(msg)
	case linkRead:
		return msg.pane.followed(msg)
	case changed:
		return t.refresh(msg)
	case viewer.Previewed:
		t.preview.Take(msg)
	case tea.KeyPressMsg:
		return t.key(msg)
	case tea.PasteMsg:
		return t.paste(msg.Content)
	case kit.ActionID:
		return t.hint(msg)
	case kit.MouseResult:
		return t.mouse(msg)
	case tui.FoldersChanged:
		return t.reread(msg)
	case tui.LanguageChanged:
		var cmds []tea.Cmd
		for _, p := range t.panes {
			cmds = append(cmds, p.translate())
		}
		return tea.Batch(cmds...)
	}
	return nil
}

func (t *Tab) key(msg tea.KeyPressMsg) tea.Cmd {
	keys := t.shell.Keys(Kind)
	for _, id := range []kit.ActionID{kit.ActionBack, tui.ActNext, tui.ActPrevious} {
		if t.Input() == kit.InputNavigation && keys.Is(msg, id, kit.InputNavigation) && t.own(id) {
			return nil
		}
	}
	p := t.here()
	return p.do(p.keyed(msg), func(b *kit.FileBrowser) (kit.FileResult, bool) { return b.Update(msg) })
}

// own runs what the tab does before the list: back ends what still loads, and tab goes to the other folder.
func (t *Tab) own(id kit.ActionID) bool {
	switch {
	case id == kit.ActionBack:
		p := t.here()
		return p.stop() || p.dropSelection()
	case t.split && (id == tui.ActNext || id == tui.ActPrevious):
		t.active = 1 - t.active
		return true
	}
	return false
}

// hint is a click on one of the Hints.
func (t *Tab) hint(id kit.ActionID) tea.Cmd {
	if t.own(id) {
		return nil
	}
	return t.here().act(id)
}

// paste types one line into the filter.
func (t *Tab) paste(text string) tea.Cmd {
	if t.Input() != kit.InputText {
		return nil
	}
	var cmds []tea.Cmd
	for _, r := range text {
		if r == '\n' || r == '\r' {
			break
		}
		cmds = append(cmds, t.key(tea.KeyPressMsg{Code: r, Text: string(r)}))
	}
	return tea.Batch(cmds...)
}

func (t *Tab) mouse(r kit.MouseResult) tea.Cmd {
	i, r, ok := fromPane(r)
	if !ok || i >= len(t.panes) {
		return nil
	}
	p, id := t.panes[i], r.Action
	if r.Menu { // PointAt has set the mark
		if _, among := p.pointed(); among == nil {
			p.browser.ClearSelection()
			p.sum()
		}
		return p.do(tui.ActDown, func(*kit.FileBrowser) (kit.FileResult, bool) { return kit.FileResult{}, true })
	}
	if id == tui.ActBranch {
		t.active = i
		return t.shell.Do(t.opts.Project)
	}
	if r.WheelSteps != 0 {
		return p.do(tui.ActDown, func(b *kit.FileBrowser) (kit.FileResult, bool) {
			b.Wheel(r.WheelSteps)
			return kit.FileResult{}, true
		})
	}
	// The list names an entry by its quoted name. A click on one marks it as the keys do.
	if strings.HasSuffix(r.Item, `"`) {
		id = tui.ActDown
	}
	cmd := p.do(id, func(b *kit.FileBrowser) (kit.FileResult, bool) { return b.Click(r) })
	t.active = i
	return cmd
}

// Hints implements tui.Tab. The frame names the registered actions itself.
func (t *Tab) Hints() []kit.Hint {
	var out []kit.Hint
	p := t.here()
	if p.busy() {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: textStop, Kind: kit.HintAnswer})
	}
	named := []kit.ActionID{tui.ActEnter, kit.ActionSearch}
	picked := p.browser != nil && p.browser.SelectionCount() > 0
	if picked && !p.busy() {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: kit.TextFileUnselect, Priority: 3})
	}
	if p.browser != nil {
		for _, h := range p.browser.Hints() {
			if !registered[h.Action] && !((p.busy() || picked) && h.Action == kit.ActionBack) {
				if h.Kind == kit.HintNormal && !slices.Contains(named, h.Action) && p.browser.Input() == kit.InputNavigation {
					h.Kind = kit.HintNavigation
				}
				out = append(out, h)
			}
		}
	}
	if t.split {
		out = append(out, kit.Hint{Action: tui.ActNext, Label: textOther, Priority: 1})
	}
	return out
}

var registered = func() map[kit.ActionID]bool {
	out := map[kit.ActionID]bool{}
	for _, a := range slices.Concat(actions(), listActions()) {
		out[a.ID] = true
	}
	return out
}()

// toggleSplit shows a second folder beside the first, or the active one alone. The second starts at the same place.
func (t *Tab) toggleSplit() tea.Cmd {
	t.split = !t.split
	if !t.split || len(t.panes) > 1 {
		return nil
	}
	p := &pane{tab: t}
	t.panes = append(t.panes, p)
	first := t.here()
	if first.browser == nil {
		return p.open(first.wanted, stepStay)
	}
	return p.open(first.at.location(), stepStay)
}

func (t *Tab) toggleInfo() tea.Cmd {
	t.view.Preview = !t.view.Preview
	t.save()
	if _, shown := t.columns(t.width); t.view.Preview && shown == 0 {
		t.shell.Notify(kit.MessageStatus, t.text(textPreviewNarrow))
	}
	return nil
}

// keepView keeps how b shows its folder where the person changed that.
func (t *Tab) keepView(b *kit.FileBrowser) {
	if now := viewOf(b, t.view); !reflect.DeepEqual(now, t.view) {
		t.view = now
		t.save()
	}
}

func (t *Tab) save() {
	v := t.view
	if err := t.opts.View.Update(func(kept *store.FolderView) error { v.Archive = kept.Archive; *kept = v; return nil }); err != nil {
		t.shell.Notify(kit.MessageError, err.Error())
	}
}

// openFile edits a file in a tab of its own.
func (t *Tab) openFile(loc fsys.Location) tea.Cmd {
	return t.shell.Open(tui.Target{Kind: editor.Kind, Host: loc.Host, Path: loc.Path}, tui.InNewTab)
}

// viewFile shows the marked file without a way to change it, such as a log that grows.
func (t *Tab) viewFile() tea.Cmd {
	loc, _, _ := t.here().marked()
	return t.shell.Open(tui.Target{Kind: viewer.Kind, Host: loc.Host, Path: loc.Path}, tui.InNewTab)
}
