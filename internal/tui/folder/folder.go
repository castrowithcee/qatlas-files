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
	// Project is the action that shows the changes of a project. A click on the branch runs it.
	Project kit.ActionID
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
	actPreview   kit.ActionID = "folder.preview"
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
		shared := &shelf{}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Folder, Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				return newTab(s, o, shared, told, fsys.Location{Host: t.Host, Path: t.Path})
			}}},
			Actions: slices.Concat(actions(), changeActions(), transferActions(), deleteActions(o.Journal), cloneActions(), attributeActions()),
			Keys: append(append(transferKeys(), deleteKeys()...), secondWay(actParent2, actParent, textParent, "backspace"), secondWay(actBack2, actBack, textBack, "alt+left"),
				secondWay(actForward2, actForward, textForward, "alt+right")),
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
		}
	}
}

func secondWay(id, first kit.ActionID, help kit.TextID, key string) kit.Action {
	return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, SecondWayOf: first, Pages: []string{string(Kind)}}
}

func actions() []tui.Action {
	add := func(id kit.ActionID, key, command string, help, explain kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
		return tui.Action{
			Action:  kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo, Priority: 6,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) },
		}
	}
	// browser is an action the list of the active folder runs itself.
	browser := func(id kit.ActionID, key, command string, help, explain kit.TextID) tui.Action {
		a := add(id, key, command, help, explain, func(t *Tab) tea.Cmd { return t.here().act(id) })
		a.Priority = 8
		return a
	}
	button := func(a tui.Action, rank int) tui.Action { a.Button = rank; return a }
	reload := browser(kit.ActionReload, "", "reload folder", "", "")
	reload.Action = tui.Standard(kit.ActionReload, Kind)
	view := add(actView, "W", "view file", textView, textExplainView, (*Tab).viewFile)
	view.Ready = func(t tui.Tab) kit.TextID {
		if _, ok := t.(*Tab).File(); !ok {
			return t.(*Tab).here().unmarkedText(textNoFile)
		}
		return ""
	}
	return []tui.Action{
		view,
		button(add(actParent, "u", "parent folder", textParent, textExplainParent, func(t *Tab) tea.Cmd { return t.here().parent() }), 9),
		button(add(actBack, "b", "back", textBack, textExplainBack, func(t *Tab) tea.Cmd { return t.here().turn(stepBack) }), 8),
		button(add(actForward, "B", "forward", textForward, textExplainForward, func(t *Tab) tea.Cmd { return t.here().turn(stepForward) }), 7),
		button(add(actGo, "g", "open path", textGo, textExplainGo, (*Tab).askPath), 6),
		button(add(actSplit, "w", "two folders", textSplit, textExplainSplit, (*Tab).toggleSplit), 5),
		button(add(actPreview, "p", "preview", textPreview, textExplainPreview, (*Tab).togglePreview), 4),
		button(reload, 3),
		add(actPin, "P", "pin project", textPin, textExplainPin, func(t *Tab) tea.Cmd { return t.here().askPin() }),
		add(actUnpin, "O", "unpin project", textUnpinKey, textExplainUnpin, func(t *Tab) tea.Cmd { return t.here().askUnpin() }),
		browser(actRange, "x", "select range", kit.TextFileRange, textExplainRange),
		browser(actUnselect, "X", "clear selection", kit.TextFileUnselect, textExplainUnselect),
		browser(actSort, "s", "sort", kit.TextFileSort, textExplainSort),
		browser(actReverse, "S", "reverse order", kit.TextFileReverse, textExplainReverse),
		browser(actDirsFirst, "F", "folders first", kit.TextFileDirsFirst, textExplainDirsFirst),
		browser(actHidden, ".", "hidden entries", kit.TextFileHidden, textExplainHidden),
		browser(actColumns, "v", "columns", kit.TextFileColumns, textExplainColumns),
	}
}

// browserKeys are the keys the list reads.
func browserKeys() kit.FileBrowserKeys {
	l := tui.ListKeys()
	return kit.FileBrowserKeys{Up: l.Up, Down: l.Down, PageUp: l.PageUp, PageDown: l.PageDown, First: l.First, Last: l.Last,
		Left: l.Left, Right: l.Right, Enter: l.Enter, Search: l.Search, Back: l.Back, Reload: kit.ActionReload, Toggle: tui.ActToggle,
		Range: actRange, Unselect: actUnselect, Sort: actSort, Reverse: actReverse, DirsFirst: actDirsFirst, Hidden: actHidden, Columns: actColumns}
}
