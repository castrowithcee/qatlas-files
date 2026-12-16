// Package search finds entries below a folder and lists them while the folder is still read.
package search

import (
	"context"
	"embed"
	"path"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of the tab that finds names, and ContentKind that of the one that finds text in files.
const (
	Kind        tui.Kind = "search"
	ContentKind tui.Kind = "grep"
)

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
	actFind     kit.ActionID = "search.find"
	actContent  kit.ActionID = "search.content"
)

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Search, Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				tab := newTab(s, o, fsys.Location{Host: t.Host, Path: t.Path})
				return tab, tab.open()
			}}, {Kind: ContentKind, Name: textContentName, Icon: icons.ZoomIn, Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				tab := newContentTab(s, o, fsys.Location{Host: t.Host, Path: t.Path})
				return tab, tea.Batch(tab.open(), tab.ask())
			}}},
			Actions: append(actions(s, o), contentActions(s, o)...),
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
	find := letter(actFind, "S", textFind)
	find.Explain, find.Pages = textExplainFind, []string{string(o.Folder)}
	info := tui.Standard(kit.ActionInfo)
	inFolder := add(letter(actInFolder, "O", textInFolder), "open in folder", 8, 3, textExplainInFolder, (*Tab).showInFolder)
	inFolder.Ready = func(t tui.Tab) kit.TextID {
		l := &t.(*Tab).list
		if _, ok := l.marked(); ok {
			return ""
		}
		if l.lost != "" {
			return textGone
		}
		return textNoResult
	}
	return []tui.Action{
		{Action: find, Command: "search files", Aliases: []string{"find file"}, Does: kit.CommandGo, Button: 6, Priority: 2, Run: func(t tui.Tab) tea.Cmd {
			at := t.Info().Target
			return s.Open(tui.Target{Kind: Kind, Host: at.Host, Path: at.Path}, tui.InNewTab)
		}},
		inFolder,
		add(letter(actHidden, ".", kit.TextFileHidden), "find hidden entries", 7, 5, textExplainHidden, func(t *Tab) tea.Cmd { t.hidden = !t.hidden; return t.read() }),
		add(letter(actAll, "I", textAll), "ignored entries", 6, 5, textExplainAll, func(t *Tab) tea.Cmd { t.all = !t.all; return t.read() }),
		add(info, "info", 5, 6, textExplainInfo, func(t *Tab) tea.Cmd { t.previews = !t.previews; return nil }),
		add(tui.Standard(kit.ActionReload), "search again", 4, 6, textExplainReload, (*Tab).again),
	}
}

func contentActions(s *tui.Shell, o Options) []tui.Action {
	letter := func(id kit.ActionID, key string, help, explain kit.TextID, pages ...tui.Kind) kit.Action {
		a := kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
		for _, page := range pages {
			a.Pages = append(a.Pages, string(page))
		}
		return a
	}
	add := func(a kit.Action, command string, button, priority int, run func(*contentTab) tea.Cmd) tui.Action {
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Button: button, Priority: priority,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*contentTab)) }}
	}
	inFolder := add(letter(actInFolder, "O", textInFolder, textExplainInFolder, ContentKind), "open in folder", 8, 3, (*contentTab).showInFolder)
	inFolder.Ready = func(t tui.Tab) kit.TextID {
		if _, _, ok := t.(*contentTab).target(); !ok {
			return textNoResult
		}
		return ""
	}
	info, reload := tui.Standard(kit.ActionInfo, ContentKind), tui.Standard(kit.ActionReload, ContentKind)
	info.Explain = textExplainInfo
	reload.Explain = textExplainAgain
	return []tui.Action{
		{Action: letter(actContent, "E", textContent, textExplainContent, o.Folder, Kind), Command: "find text in files", Does: kit.CommandGo, Button: 5, Priority: 2,
			Run: func(t tui.Tab) tea.Cmd {
				at := t.Info().Target
				return s.Open(tui.Target{Kind: ContentKind, Host: at.Host, Path: at.Path}, tui.InNewTab)
			}},
		inFolder,
		add(letter(actHidden, ".", kit.TextFileHidden, textExplainHidden, ContentKind), "find hidden entries", 7, 5, func(t *contentTab) tea.Cmd { t.hidden = !t.hidden; return t.again() }),
		add(letter(actAll, "I", textAll, textExplainAll, ContentKind), "ignored entries", 6, 5, func(t *contentTab) tea.Cmd { t.all = !t.all; return t.again() }),
		add(info, "info", 5, 6, func(t *contentTab) tea.Cmd { t.previews = !t.previews; return nil }),
		add(reload, "search again", 4, 6, (*contentTab).again),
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
