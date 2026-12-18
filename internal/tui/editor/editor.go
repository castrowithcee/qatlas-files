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

	"github.com/castrowithcee/qatlas-kit/exteditor"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/store"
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
	// Visit, where not nil, hears of every file that opens, and Missing of every one that is not there.
	Visit, Missing func(fsys.Location) tea.Cmd
	// Folder is the kind of tab that shows a folder, in which a new file can begin.
	Folder tui.Kind
	// Unsaved keeps unsaved changes until they are saved. Nil keeps none.
	Unsaved *recovery.Store
	// Unlock returns once the vault is open, and asks the person for that. It runs outside the event loop.
	Unlock func(ctx context.Context) error
	// Every is how often a text that changes is kept; 0 is keepEvery.
	Every time.Duration
	// Copies holds the files that are open outside of qfiles. Nil leaves only the editor of qfiles.
	Copies *external.Copies
	// Config holds the standard editor and the programs to open a file with.
	Config *store.File[store.Config]
	// Edit hands the terminal to an editor; nil is exteditor.Edit.
	Edit func(exteditor.Request) (tea.Cmd, error)
	// Exec hands the terminal to any other program; nil is tea.Exec.
	Exec func(tea.ExecCommand, tea.ExecCallback) tea.Cmd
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
	// work names what is under way outside of a tab: files being saved, also those of closed tabs, and programs.
	work []*string
	// running are the files that are open in a program which may change them.
	running map[tui.Target]bool
	// list is the tab with the changes left by an earlier start, nil while it is not open.
	list *list
}

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		a := &area{shell: s, opts: o, running: map[tui.Target]bool{}}
		if a.opts.Every == 0 {
			a.opts.Every = keepEvery
		}
		if a.opts.Edit == nil {
			a.opts.Edit = exteditor.Edit
		}
		if a.opts.Exec == nil {
			a.opts.Exec = tea.Exec
		}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Icon: icons.Edit, Single: true, Pin: tui.PinFile, Outside: a.outside, Open: func(at tui.Target) (tui.Tab, tea.Cmd) {
				t := newTab(a, at)
				return t, t.open()
			}}, {Kind: UnsavedKind, Name: textUnsavedArea, Icon: icons.FileAlert, Page: &tui.Page{Key: "u", Command: "unsaved changes", Aliases: []string{"unsaved"}, Explain: textExplainUnsaved}, Open: func(tui.Target) (tui.Tab, tea.Cmd) {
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

// pending names what quitting would break off: it could leave half a file or a program without its copy.
func (a *area) pending() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, one := range a.work {
		out = append(out, *one)
	}
	return out
}

// saves notes a file that is being saved until end.
func (a *area) saves(at fsys.Location) (end func()) { return a.busy(a.say(textWork, at.String())) }

// busy notes work until end.
func (a *area) busy(what string) (end func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.work = append(a.work, &what)
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.work = slices.DeleteFunc(a.work, func(p *string) bool { return p == &what })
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
	with := kit.Action{ID: actOpenWith, Level: kit.LevelLetter, DefaultKeys: []string{"j"}, Help: textOpenWith, Explain: textExplainOpenWith, Pages: []string{string(viewer.Kind)}}
	if a.opts.Folder != "" {
		create.Pages, with.Pages = append(create.Pages, string(a.opts.Folder)), append(with.Pages, string(a.opts.Folder))
	}
	reload, edit := tui.Standard(kit.ActionReload, Kind), tui.Standard(kit.ActionEdit, viewer.Kind)
	reload.Explain, edit.Explain = textExplainReload, textExplainEdit
	return []tui.Action{
		{Action: save, Command: "save", Does: kit.CommandDo, Priority: 1, Ready: loaded, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).save() }},
		{Action: saveAs, Command: "save as", Does: kit.CommandDo, Priority: 2, Ready: loaded,
			Run: func(t tui.Tab) tea.Cmd { tab := t.(*Tab); return tab.askSaveAs(tab.at.Path) }},
		{Action: create, Command: "write new file", Does: kit.CommandDo, Priority: 8, Writes: true, Ready: func(t tui.Tab) kit.TextID {
			if _, ok := folderOf(t); !ok {
				return textNothing
			}
			return ""
		}, Run: a.askNew},
		{Action: reload, Command: "load file again", Does: kit.CommandDo, Priority: 8, Ready: idle, Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).askReload() }},
		{Action: edit, Command: "edit", Does: kit.CommandGo, Priority: 1, Writes: true, Run: func(t tui.Tab) tea.Cmd {
			at := t.Info().Target
			at.Kind = Kind
			return a.shell.Open(at, tui.InNewTab)
		}},
		{Action: with, Command: "open with", Does: kit.CommandGo, Priority: 7, Writes: true, Run: a.openWith, Ready: func(t tui.Tab) kit.TextID {
			if _, ok := fileOf(t); !ok || a.opts.Copies == nil {
				return textNoFileMarked
			}
			return ""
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
	answer := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelConfirm, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	return append(out, answer(ansOver, "e", textOver, textExplainOver), answer(ansLoad, "l", textLoad, textExplainLoad),
		answer(ansRename, "u", textSaveAs, textExplainSaveAs))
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
