// Package folder is the list of files: one folder with a preview beside it, or two folders side by side, each on a
// host of its own.
package folder

import (
	"context"
	"embed"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/archives"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "folder"

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, empty for this device. It runs outside the event loop and may wait, at
	// the latest until ctx ends. Every place that opens calls it, so it keeps a connection that is open.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// View keeps how folders show.
	View *store.File[store.FolderView]
	// Visit, where not nil, hears of every folder that shows, and Missing of every place that was asked for and is
	// not there.
	Visit, Missing func(fsys.Location) tea.Cmd
	// Projects are the pinned projects.
	Projects projects.Pins
	// Journal takes every change, so that it can be undone.
	Journal *fileops.Journal
	// Jobs runs what copies, moves and deletes.
	Jobs *jobs.Queue
	// Compare shows how two files differ, and CompareFolders how two folders do with everything below them.
	Compare, CompareFolders func(old, now fsys.Location) tea.Cmd
	// Shelf, where not nil, also takes entries from other areas.
	Shelf *Shelf
	// Rename lets the person give several entries new names. started runs once that begins.
	Rename func(host string, paths []string, started func() tea.Cmd) tea.Cmd
	// Programs knows what the hosts can pack with. Without it qfiles packs everything itself.
	Programs *archives.Programs
	// Project is the action that shows the changes of a project. A click on the branch runs it.
	Project kit.ActionID
	// Accounts are the accounts at Git hosts. Without it only a URL leads to a clone.
	Accounts GitAccounts
}

// The actions of a folder, beside kit.ActionReload and the keys of the frame.
const (
	actParent    kit.ActionID = "folder.parent"
	actParent2   kit.ActionID = "folder.parent.2"
	actBack      kit.ActionID = "folder.back"
	actBack2     kit.ActionID = "folder.back.2"
	actForward   kit.ActionID = "folder.forward"
	actForward2  kit.ActionID = "folder.forward.2"
	actGo        kit.ActionID = "folder.go"
	actSplit     kit.ActionID = "folder.split"
	actRange     kit.ActionID = "folder.range"
	actUnselect  kit.ActionID = "folder.unselect"
	actSort      kit.ActionID = "folder.sort"
	actReverse   kit.ActionID = "folder.reverse"
	actDirsFirst kit.ActionID = "folder.dirsfirst"
	actHidden    kit.ActionID = "folder.hidden"
	actColumns   kit.ActionID = "folder.columns"
	actView      kit.ActionID = "folder.view"
)

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	told := map[fsys.Location]bool{}
	return func(s *tui.Shell) tui.Area {
		shared := o.Shelf
		if shared == nil {
			shared = &Shelf{}
		}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Icon: icons.Folder, Pin: tui.PinPlace, Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				return newTab(s, o, shared, told, fsys.Location{Host: t.Host, Path: t.Path})
			}}},
			Actions: outside(slices.Concat(actions(), listActions(), changeActions(), transferActions(), deleteActions(o.Journal), cloneActions(), archiveActions(), attributeActions(), checksumActions(), compareActions())),
			Keys: append(slices.Concat(transferKeys(), deleteKeys(), cloneKeys()), secondWay(actParent2, actParent, textParent, textExplainParent, "backspace"), secondWay(actBack2, actBack, textBack, textExplainBack, "alt+left"),
				secondWay(actForward2, actForward, textForward, textExplainForward, "alt+right")),
			Home: func(ctx context.Context, host string) (string, error) {
				files, err := o.Connect(ctx, host)
				if err != nil {
					return "", err
				}
				return files.Home(ctx)
			},
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
		}
	}
}

func secondWay(id, first kit.ActionID, help, explain kit.TextID, key string) kit.Action {
	return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, SecondWayOf: first, Pages: []string{string(Kind)}}
}

func needsFile(t tui.Tab) kit.TextID {
	if _, ok := t.(*Tab).File(); !ok {
		return t.(*Tab).here().unmarkedText(textNoFile)
	}
	return ""
}

func actions() []tui.Action {
	add := func(id kit.ActionID, key, command string, help, explain kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
		return tui.Action{
			Action:  kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) },
		}
	}
	weight := func(a tui.Action, priority int) tui.Action { a.Priority = priority; return a }
	also := func(a tui.Action, names ...string) tui.Action { a.Aliases = names; return a }
	info := add(kit.ActionInfo, "", "info", "", "", (*Tab).toggleInfo)
	info.Action = tui.Standard(kit.ActionInfo, Kind)
	info.Explain = textExplainInfo
	view := add(actView, "W", "view file", textView, textExplainView, (*Tab).viewFile)
	view.Ready, view.OnEntry = needsFile, tui.OneEntry
	rename := add(actRenamePin, "", "rename project", textRenamePin, textExplainRenamePin, func(t *Tab) tea.Cmd { return t.here().renamePin() })
	rename.DefaultKeys = nil
	options := weight(also(add(actOptions, "V", "view options", textOptions, textExplainOptions, (*Tab).askView), "sorting", "columns of the list"), 8)
	options.Ready = needsList
	goTo := also(add(actGo, "g", "path", textGo, textExplainGo, (*Tab).askPath), "open path")
	goTo.Does = kit.CommandGo
	return []tui.Action{
		view,
		weight(also(add(actParent, "u", "up", textParent, textExplainParent, func(t *Tab) tea.Cmd { return t.here().parent() }), "parent folder"), 9),
		add(actBack, "b", "back", textBack, textExplainBack, func(t *Tab) tea.Cmd { return t.here().turn(stepBack) }),
		add(actForward, "]", "forward", textForward, textExplainForward, func(t *Tab) tea.Cmd { return t.here().turn(stepForward) }),
		weight(goTo, 8),
		weight(also(add(actSplit, "D", "dual", textSplit, textExplainSplit, (*Tab).toggleSplit), "two folders"), 10),
		weight(also(info, "preview"), 8),
		also(add(actPin, "+", "pin or unpin project", textPin, textExplainPin, func(t *Tab) tea.Cmd { return t.here().togglePin() }), "pin project", "unpin project"),
		rename, options,
	}
}

// listActions are those the list of the active folder runs itself.
func listActions() []tui.Action {
	browser := func(id kit.ActionID, key, command string, help, explain kit.TextID) tui.Action {
		a := tui.Action{
			Action:  kit.Action{ID: id, Level: kit.LevelLetter, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo,
			Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).here().act(id) },
		}
		if key != "" {
			a.DefaultKeys = []string{key}
		}
		return a
	}
	reload := browser(kit.ActionReload, "", "reload folder", "", "")
	reload.Action = tui.Standard(kit.ActionReload, Kind)
	return []tui.Action{
		reload,
		browser(actRange, "-", "select range", kit.TextFileRange, textExplainRange),
		browser(actUnselect, "", "clear selection", kit.TextFileUnselect, textExplainUnselect),
		browser(actSort, "", "sort", kit.TextFileSort, textExplainSort),
		browser(actReverse, "", "reverse order", kit.TextFileReverse, textExplainReverse),
		browser(actDirsFirst, "", "folders first", kit.TextFileDirsFirst, textExplainDirsFirst),
		browser(actHidden, ".", "hidden entries", kit.TextFileHidden, textExplainHidden),
		browser(actColumns, "", "columns", kit.TextFileColumns, textExplainColumns),
	}
}

// keymap are the keys for the list. It insists on one for each of its actions, also for those that have none.
func (t *Tab) keymap() (*kit.Keymap, error) {
	var keyless []kit.Action
	for _, a := range listActions() {
		if len(a.DefaultKeys) == 0 {
			keyless = append(keyless, a.Action)
		}
	}
	return t.shell.KeysWith(Kind, keyless...)
}

// browserKeys are the keys the list reads.
func browserKeys() kit.FileBrowserKeys {
	l := tui.ListKeys()
	return kit.FileBrowserKeys{Up: l.Up, Down: l.Down, PageUp: l.PageUp, PageDown: l.PageDown, First: l.First, Last: l.Last,
		Left: l.Left, Right: l.Right, Enter: l.Enter, Search: l.Search, Back: l.Back, Reload: kit.ActionReload, Toggle: tui.ActToggle,
		Range: actRange, Unselect: actUnselect, Sort: actSort, Reverse: actReverse, DirsFirst: actDirsFirst, Hidden: actHidden, Columns: actColumns}
}
