// Package search finds entries below a folder and lists them while the folder is still read.
package search

import (
	"context"
	"embed"
	"path"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "search"

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Folder is the kind of tab that shows a folder, also with one entry marked, and from which a search starts. File
	// shows the content of a file.
	Folder, File tui.Kind
}

const (
	actInFolder kit.ActionID = "search.folder"
	actHidden   kit.ActionID = "search.hidden"
	actAll      kit.ActionID = "search.all"
	actPreview  kit.ActionID = "search.preview"
)

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: "◎", Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				tab := newTab(s, o, fsys.Location{Host: t.Host, Path: t.Path})
				return tab, tab.open()
			}}},
			Actions: actions(s, o),
			Texts:   texts(),
			Help:    tui.HelpPages(helpFiles),
		}
	}
}

func actions(s *tui.Shell, o Options) []tui.Action {
	add := func(a kit.Action, command string, button, priority int, explain kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
		a.Pages, a.Explain = []string{string(Kind)}, explain
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Button: button, Priority: priority,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) }}
	}
	letter := func(id kit.ActionID, key string, help kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help}
	}
	find := tui.Standard(kit.ActionFilter, o.Folder)
	find.Help, find.Explain = textFind, textExplainFind
	inFolder := add(letter(actInFolder, "o", textInFolder), "show in folder", 8, 3, textExplainInFolder, (*Tab).showInFolder)
	inFolder.Ready = func(t tui.Tab) kit.TextID {
		if _, ok := t.(*Tab).list.marked(); !ok {
			return textNoResult
		}
		return ""
	}
	return []tui.Action{
		{Action: find, Command: "find file", Does: kit.CommandGo, Button: 6, Priority: 2, Run: func(t tui.Tab) tea.Cmd {
			at := t.Info().Target
			return s.Open(tui.Target{Kind: Kind, Host: at.Host, Path: at.Path}, tui.InNewTab)
		}},
		inFolder,
		add(letter(actHidden, ".", kit.TextFileHidden), "find hidden entries", 7, 5, textExplainHidden, func(t *Tab) tea.Cmd { t.hidden = !t.hidden; return t.read() }),
		add(letter(actAll, "a", textAll), "find ignored entries", 6, 5, textExplainAll, func(t *Tab) tea.Cmd { t.all = !t.all; return t.read() }),
		add(letter(actPreview, "p", textPreview), "preview of results", 5, 6, textExplainPreview, func(t *Tab) tea.Cmd { t.previews = !t.previews; return nil }),
		add(tui.Standard(kit.ActionReload), "search again", 4, 6, textExplainReload, (*Tab).again),
	}
}

// target is where a result opens.
func (t *Tab) target(r row) tui.Target {
	kind := t.opts.File
	if r.dir {
		kind = t.opts.Folder
	}
	return tui.Target{Kind: kind, Host: t.at.Host, Path: path.Join(t.at.Path, r.path)}
}

// showInFolder opens the folder of the marked result with the mark on it.
func (t *Tab) showInFolder() tea.Cmd {
	r, _ := t.list.marked()
	to := t.target(r)
	if to.Kind = t.opts.Folder; r.dir {
		// The path of a folder would open the folder itself.
		to.Path = path.Dir(to.Path)
	}
	return t.shell.Open(to, tui.Here)
}
