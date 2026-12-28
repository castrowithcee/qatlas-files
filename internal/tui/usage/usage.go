// Package usage shows what takes the room in a folder, the largest entries first.
package usage

import (
	"context"
	"embed"
	"maps"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "usage"

const (
	actUsage  kit.ActionID = "usage.open"
	actParent kit.ActionID = "usage.parent"
	actSudo   kit.ActionID = "usage.sudo"
)

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Journal takes what is deleted, so that the folders can undo it, and Jobs runs it.
	Journal *fileops.Journal
	Jobs    *jobs.Queue
}

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		texts := fileinfo.Texts()
		for lang, own := range catalogs() {
			maps.Copy(texts[lang], own)
		}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Icon: icons.ChartPie, Open: func(to tui.Target) (tui.Tab, tea.Cmd) {
				t := newTab(s, o, fsys.Location{Host: to.Host, Path: to.Path})
				return t, t.count(false)
			}}},
			Actions: append([]tui.Action{open(s)}, actions()...),
			Texts:   texts,
			Help:    tui.HelpPages(helpFiles),
		}
	}
}

// open counts the marked folder, or the one that shows.
func open(s *tui.Shell) tui.Action {
	return tui.Action{
		Action:  kit.Action{ID: actUsage, Level: kit.LevelLetter, DefaultKeys: []string{"%"}, Help: textUsage, Explain: textExplainUsage, Pages: []string{string(folder.Kind)}},
		Command: "disk usage", Aliases: []string{"size of folders"}, Does: kit.CommandGo, Priority: 9, Writes: true,
		OnEntry: func(t tui.Tab, several bool) bool {
			_, file := t.(*folder.Tab).File()
			return !file && !several
		},
		Run: func(t tui.Tab) tea.Cmd {
			in := t.(*folder.Tab)
			to, marked := in.Selected()
			if _, file := in.File(); file || !marked {
				to = in.Info().Target
			}
			to.Kind = Kind
			return s.Open(to, tui.InNewTab)
		},
	}
}

func actions() []tui.Action {
	on := func(a kit.Action, command string, priority int, explain kit.TextID, ready func(*Tab) kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
		a.Pages, a.Explain = []string{string(Kind)}, explain
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Priority: priority, Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) },
			Ready: func(t tui.Tab) kit.TextID { return ready(t.(*Tab)) }}
	}
	always := func(*Tab) kit.TextID { return "" }
	again := on(kit.Action{ID: actSudo, Level: kit.LevelLetter, DefaultKeys: []string{"y"}, Help: textSudo}, "count with more rights", 2, textExplainSudo, (*Tab).cannotSudo, func(t *Tab) tea.Cmd { return t.count(true) })
	again.Aliases = []string{"try sudo"}
	again.Label = func(t tui.Tab) kit.TextID { return t.(*Tab).rights(textSudo) }
	remove := on(tui.Standard(kit.ActionDelete), "delete", 2, textExplainDelete, (*Tab).cannotDelete, (*Tab).delete)
	remove.OnEntry = tui.EachEntry
	return []tui.Action{
		on(kit.Action{ID: actParent, Level: kit.LevelLetter, DefaultKeys: []string{"u"}, Help: textParent}, "counted folder above", 1, textExplainParent, (*Tab).cannotLeave, (*Tab).leave),
		remove, again,
		on(tui.Standard(kit.ActionReload), "count again", 6, textExplainReload, always, func(t *Tab) tea.Cmd { return t.count(t.sudo) }),
	}
}
