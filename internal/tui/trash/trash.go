// Package trash shows what lies in the trash of a host and brings it back or deletes it for good.
package trash

import (
	"context"
	"embed"
	"path"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
)

// Kind is the kind of this tab.
const Kind tui.Kind = "trash"

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect fileops.Connect
	// Jobs runs what restores and deletes.
	Jobs *jobs.Queue
	// Root, where not nil, reports whether the rights of root are open on a host. Without them what lies in the trash of
	// root does not show.
	Root func(host string) bool
}

const (
	actOpen    kit.ActionID = "trash"
	actRestore kit.ActionID = "trash.restore"
	actEmpty   kit.ActionID = "trash.empty"
)

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Trash, Single: true, Open: func(t tui.Target) (tui.Tab, tea.Cmd) {
				tab := &Tab{shell: s, opts: o, host: t.Host, loading: true}
				tab.build()
				return tab, tab.load()
			}}},
			Actions: actions(s),
			Texts:   texts(),
			Help:    tui.HelpPages(helpFiles),
		}
	}
}

func actions(s *tui.Shell) []tui.Action {
	add := func(a kit.Action, command string, button int, explain, none kit.TextID, ready func(*Tab) bool, run func(*Tab) tea.Cmd) tui.Action {
		a.Pages, a.Explain = []string{string(Kind)}, explain
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Button: button, Priority: 3,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) },
			Ready: func(t tui.Tab) kit.TextID {
				if !ready(t.(*Tab)) {
					return none
				}
				return ""
			}}
	}
	letter := func(id kit.ActionID, key string, help kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help}
	}
	chosen := func(t *Tab) bool { return len(t.chosen()) > 0 }
	reload := add(tui.Standard(kit.ActionReload), "reload trash", 6, textExplainReload, "", func(*Tab) bool { return true }, (*Tab).load)
	reload.Priority = 6
	open := letter(actOpen, "D", textName)
	open.Pages, open.Explain = []string{string(folder.Kind)}, textExplainOpen
	return []tui.Action{
		{Action: open, Command: "trash", Does: kit.CommandGo, Priority: 7, Run: func(t tui.Tab) tea.Cmd {
			return s.Open(tui.Target{Kind: Kind, Host: t.Info().Target.Host}, tui.InNewTab)
		}},
		add(letter(actRestore, "b", textRestore), "restore from trash", 9, textExplainRestore, textNoItem, chosen, (*Tab).restore),
		add(tui.Standard(kit.ActionDelete), "delete for good", 8, textExplainDelete, textNoItem, chosen, func(t *Tab) tea.Cmd { return t.askDelete(t.chosen(), textAskDelete) }),
		add(letter(actEmpty, "E", textEmpty), "empty trash", 7, textExplainEmpty, textNothing, func(t *Tab) bool { return len(t.items) > 0 },
			func(t *Tab) tea.Cmd { return t.askDelete(t.items, textAskEmpty) }),
		reload,
	}
}

// name says what items are.
func (t *Tab) name(items []trash.Item) string {
	if len(items) != 1 {
		return t.text(textItems, len(items))
	}
	return nameOf(items[0])
}

// nameOf is the name an item had. The trash may have changed it.
func nameOf(i trash.Item) string {
	if i.From == "" {
		return path.Base(i.Path)
	}
	return path.Base(i.From)
}

// restore brings the chosen items back.
func (t *Tab) restore() tea.Cmd {
	items, shell := t.chosen(), t.shell
	work := fileops.NewRestoration(fileops.RestoreSpec{Host: t.host, Items: items, Connect: t.opts.Connect,
		Ask: func(ctx context.Context, c fileops.Conflict) (fileops.Answer, error) {
			return folder.AskConflict(ctx, shell, c, true)
		}})
	t.start(items, textRestoreTitle, work.Run)
	return nil
}

// askDelete deletes items for good after a yes.
func (t *Tab) askDelete(items []trash.Item, question kit.TextID) tea.Cmd {
	return t.shell.Confirm(tui.Prompt{Title: textForGood, Question: t.text(question, t.name(items), t.shell.HostName(t.host)),
		Consequence: t.text(textForGoodThen), Yes: kit.TextKeyDelete, Danger: true}, func() tea.Cmd {
		t.start(items, textDeleteTitle, fileops.NewErasure(t.host, items, t.opts.Connect).Run)
		return nil
	})
}

func (t *Tab) start(items []trash.Item, title kit.TextID, run func(context.Context, *jobs.Progress) error) {
	places := map[fsys.Location]bool{}
	for _, i := range items {
		places[fsys.Location{Host: t.host, Path: path.Dir(i.Path)}] = true
		if i.From != "" {
			places[fsys.Location{Host: t.host, Path: path.Dir(i.From)}] = true
		}
	}
	shell := t.shell
	t.opts.Jobs.Add(jobs.Spec{
		Title: func() string { return t.text(title, t.name(items)) },
		Hosts: []string{t.host},
		Run:   run,
		Ended: func(jobs.Status) {
			shell.Post(func() tea.Cmd { return shell.Tell(tui.FoldersChanged{Places: places}) })
		},
	})
}
