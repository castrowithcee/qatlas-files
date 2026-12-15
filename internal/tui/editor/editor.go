// Package editor edits text files on any host. What it cannot edit it hands to the viewer.
package editor

import (
	"context"
	"embed"
	"path"
	"slices"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "editor"

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Folder is the kind of tab that shows a folder, in which a new file can begin.
	Folder tui.Kind
	// Unsaved keeps unsaved changes until they are saved. Nil keeps none.
	Unsaved *recovery.Store
	// Unlock returns once the vault is open, and asks the person for that. It runs outside the event loop.
	Unlock func(ctx context.Context) error
	// Every is how often a text that changes is kept; 0 is keepEvery.
	Every time.Duration
}

const (
	actSaveAs kit.ActionID = "editor.saveas"
	actNew    kit.ActionID = "editor.new"

	ansOver   kit.ActionID = "editor.over"
	ansLoad   kit.ActionID = "editor.load"
	ansRename kit.ActionID = "editor.rename"
)

// area is what the tabs share.
type area struct {
	shell *tui.Shell
	opts  Options

	mu sync.Mutex
	// saving names the files that are being saved, also those of closed tabs.
	saving []*string
	// list is the tab with the changes left by an earlier start, nil while it is not open.
	list *list
}

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		a := &area{shell: s, opts: o}
		if a.opts.Every == 0 {
			a.opts.Every = keepEvery
		}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: "✎", Single: true, Open: func(at tui.Target) (tui.Tab, tea.Cmd) {
				t := newTab(a, at)
				return t, t.open()
			}}, {Kind: UnsavedKind, Name: textUnsaved, Icon: "↺", Single: true, Open: func(tui.Target) (tui.Tab, tea.Cmd) {
				a.list = newList(a)
				return a.list, a.list.load()
			}}},
			Actions: append(a.actions(), a.listActions()...),
			Start:   a.lookForLeft,
			Keys:    keys(),
			Texts:   texts(),
			Help:    tui.HelpPages(helpFiles),
			Work:    a.pending,
		}
	}
}

// pending names what is being saved, since quitting could leave half a file.
func (a *area) pending() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, place := range a.saving {
		out = append(out, a.shell.Text().Lookup(textWork, *place))
	}
	return out
}

// saves notes a file that is being saved until end.
func (a *area) saves(at fsys.Location) (end func()) {
	place := at.String()
	a.mu.Lock()
	defer a.mu.Unlock()
	a.saving = append(a.saving, &place)
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.saving = slices.DeleteFunc(a.saving, func(p *string) bool { return p == &place })
	}
}

func (a *area) actions() []tui.Action {
	idle := func(t tui.Tab) kit.TextID {
		if t.(*Tab).work != "" {
			return textBusy
		}
		return ""
	}
	loaded := func(t tui.Tab) kit.TextID {
		if t.(*Tab).text == nil {
			return textNothing
		}
		return idle(t)
	}
	save := tui.Standard(kit.ActionSave, Kind)
	save.Explain = textExplainSave
	saveAs := kit.Action{ID: actSaveAs, Level: kit.LevelGlobal, DefaultKeys: []string{"f6"}, Help: textSaveAs, Explain: textExplainSaveAs, Pages: []string{string(Kind)}}
	create := kit.Action{ID: actNew, Level: kit.LevelGlobal, DefaultKeys: []string{"f7"}, Help: textNew, Explain: textExplainNew, Pages: []string{string(Kind)}}
	if a.opts.Folder != "" {
		create.Pages = append(create.Pages, string(a.opts.Folder))
	}
	reload, edit := tui.Standard(kit.ActionReload, Kind), tui.Standard(kit.ActionEdit, viewer.Kind)
	reload.Explain, edit.Explain = textExplainReload, textExplainEdit
	return []tui.Action{
		{Action: save, Command: "save", Does: kit.CommandDo, Ready: loaded, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).save() }},
		{Action: saveAs, Command: "save as", Does: kit.CommandDo, Button: 8, Priority: 1, Ready: loaded,
			Run: func(t tui.Tab) tea.Cmd { tab := t.(*Tab); return tab.askSaveAs(tab.at.Path) }},
		{Action: create, Command: "write new file", Does: kit.CommandDo, Priority: 5, Ready: func(t tui.Tab) kit.TextID {
			if _, ok := folderOf(t); !ok {
				return textNothing
			}
			return ""
		}, Run: a.askNew},
		{Action: reload, Command: "load file again", Does: kit.CommandDo, Priority: 5, Ready: idle, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).askReload() }},
		{Action: edit, Command: "edit", Does: kit.CommandGo, Button: 9, Priority: 2, Run: func(t tui.Tab) tea.Cmd {
			at := t.Info().Target
			at.Kind = Kind
			return a.shell.Open(at, tui.InNewTab)
		}},
	}
}

// folderOf is the folder t shows, or the one its file lies in.
func folderOf(t tui.Tab) (fsys.Location, bool) {
	if w, ok := t.(tui.Worker); ok {
		at, ok := w.Workplace()
		return fsys.Location{Host: at.Host, Path: at.Dir}, ok
	}
	at := t.Info().Target
	return fsys.Location{Host: at.Host, Path: path.Dir(at.Path)}, true
}

// keys are those of the editor of the kit and the answers to a conflict.
func keys() []kit.Action {
	out := kit.EditorActions()
	for i := range out {
		out[i].Pages = []string{string(Kind)}
	}
	answer := func(id kit.ActionID, key string, help kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelConfirm, DefaultKeys: []string{key}, Help: help}
	}
	return append(out, answer(ansOver, "e", textOver), answer(ansLoad, "l", textLoad), answer(ansRename, "u", textSaveAs))
}

// editorKeys are the keys the editor of the kit reads.
func editorKeys() kit.EditorKeys {
	return kit.EditorKeys{Undo: kit.ActionEditorUndo, Redo: kit.ActionEditorRedo, Copy: kit.ActionEditorCopy, Cut: kit.ActionEditorCut,
		SelectAll: kit.ActionEditorSelectAll, Indent: tui.ActNext, Outdent: tui.ActPrevious, Wrap: kit.ActionEditorWrap,
		Numbers: kit.ActionEditorNumbers, Save: kit.ActionSave, Find: kit.ActionEditorFind, Back: kit.ActionBack,
		NextMatch: kit.ActionEditorNextMatch, PrevMatch: kit.ActionEditorPrevMatch, MatchCase: kit.ActionEditorMatchCase,
		Regexp: kit.ActionEditorRegexp, InSelection: kit.ActionEditorInSelection, Replace: kit.ActionEditorReplace,
		ReplaceAll: kit.ActionEditorReplaceAll}
}
