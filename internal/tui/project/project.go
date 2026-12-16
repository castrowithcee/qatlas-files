// Package project shows what is not committed in the repositories of a project, compares files and commits.
package project

import (
	"context"
	"embed"
	"path"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// The kinds of the tabs: the changes of a project, the comparison of one file and the commits of a repository.
const (
	Kind        tui.Kind = "project"
	KindDiff    tui.Kind = "diff"
	KindHistory tui.Kind = "history"
)

// ActOpen opens the project of the shown folder.
const ActOpen kit.ActionID = "project"

const (
	actStage   kit.ActionID = "project.stage"
	actUnstage kit.ActionID = "project.unstage"
	actCommit  kit.ActionID = "project.commit"
	actAmend   kit.ActionID = "project.amend"

	actHistory  kit.ActionID = "project.history"
	actBranches kit.ActionID = "project.branches"
	actFetch    kit.ActionID = "project.fetch"
	actPull     kit.ActionID = "project.pull"
	actPush     kit.ActionID = "project.push"
)

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host, as folder.Options.Connect does.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Projects are the pinned projects.
	Projects projects.Pins
	// Jobs takes what goes to a remote.
	Jobs *jobs.Queue
	// File is the kind of tab a file opens in, and Shell the action that opens a shell in the folder of a tab.
	File  tui.Kind
	Shell kit.ActionID
}

type area struct {
	Options
	shell *tui.Shell
	// next is what the comparison shows that opens next.
	next subject
	// commits are the repositories in which a commit runs.
	commits map[*Tab]string
	// exchanges are the last exchanges with a remote by repository.
	exchanges map[fsys.Location]running
}

// Area returns the area.
func Area(o Options) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		a := &area{Options: o, shell: s, commits: map[*Tab]string{}, exchanges: map[fsys.Location]running{}}
		return tui.Area{
			Kinds: []tui.KindSpec{
				{Kind: Kind, Name: textName, Icon: icons.Stack, Single: true, Open: a.open},
				{Kind: KindDiff, Name: textDiff, Icon: icons.FileDiff, Open: a.openDiff},
				{Kind: KindHistory, Name: textHistory, Icon: icons.Clock, Single: true, Open: a.openHistory},
			},
			Actions: a.actions(),
			Keys:    editorKeys(),
			Texts:   texts(),
			Help:    tui.HelpPages(helpFiles),
			Work:    a.work,
		}
	}
}

func (a *area) text(id kit.TextID, args ...any) string { return a.shell.Text().Lookup(id, args...) }

func (a *area) work() []string {
	var out []string
	for _, name := range a.commits {
		out = append(out, a.text(textCommitting, name))
	}
	return out
}

// onProject is an action for the changes of a project.
func onProject(act kit.Action, command string, button, priority int, ready func(*Tab) kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
	act.Pages = []string{string(Kind)}
	return tui.Action{Action: act, Command: command, Does: kit.CommandDo, Button: button, Priority: priority,
		Ready: func(t tui.Tab) kit.TextID { return ready(t.(*Tab)) }, Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab)) }}
}

func letter(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
	return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
}

func standard(id kit.ActionID, help, explain kit.TextID) kit.Action {
	act := tui.Standard(id)
	if help != "" {
		act.Help = help
	}
	act.Explain = explain
	return act
}

func (a *area) actions() []tui.Action {
	on := onProject
	reload := on(standard(kit.ActionReload, "", textExplainReload), "reload changes", 4, 7, func(*Tab) kit.TextID { return "" }, (*Tab).Reload)
	again := reload
	again.Pages, again.Ready = []string{string(KindDiff)}, nil
	again.Run = func(t tui.Tab) tea.Cmd { return t.(*diffTab).load() }
	return slices.Concat(a.lineActions(), a.exchangeActions(), a.historyActions(), []tui.Action{
		{Action: letter(ActOpen, "G", textOpen, textExplainOpen), Command: "project changes", Aliases: []string{"git status", "git"}, Does: kit.CommandGo,
			Priority: 3, Ready: needsFolder, Run: a.openAround},
		on(letter(actStage, "s", textStage, textExplainStage), "stage", 9, 1, canStage, (*Tab).stage),
		on(letter(actUnstage, "u", textUnstage, textExplainUnstage), "unstage", 8, 1, canUnstage, (*Tab).unstage),
		on(letter(actCommit, "K", textCommit, textExplainCommit), "commit", 7, 1, canCommit, func(t *Tab) tea.Cmd { return t.begin(false) }),
		on(letter(actAmend, "A", textAmend, textExplainAmend), "amend last commit", 0, 4, canAmend, func(t *Tab) tea.Cmd { return t.begin(true) }),
		on(standard(kit.ActionDelete, textDiscard, textExplainDiscard), "discard changes", 0, 4, canDiscard, (*Tab).discard),
		on(standard(kit.ActionSave, textCommitYes, textExplainCommitYes), "commit now", 9, 1, canSave, (*Tab).commit),
		on(standard(kit.ActionEdit, textEdit, textExplainEdit), "open changed file", 6, 2, canEdit, (*Tab).edit),
		reload, again,
	})
}

func needsFolder(t tui.Tab) kit.TextID {
	if w, ok := t.(tui.Worker); ok {
		if _, ok := w.Workplace(); ok {
			return ""
		}
	}
	return textNoFolder
}

// openAround opens the pinned project around the folder of t, or else the one that is found there.
func (a *area) openAround(t tui.Tab) tea.Cmd {
	at, _ := t.(tui.Worker).Workplace()
	home := ""
	if b, ok := t.(tui.Bookmarker); ok {
		for _, mark := range b.Bookmarks() {
			home = mark.Home
		}
	}
	if _, pinned, ok := a.Projects.Around(store.Place{Host: at.Host, Home: home, Path: at.Dir}); ok {
		return a.shell.Open(tui.Target{Kind: Kind, Host: at.Host, Path: pinned.Path}, tui.InNewTab)
	}
	var found projects.Found
	var ok bool
	var err error
	return a.shell.Background(func() {
		ctx, stop := context.WithTimeout(fsys.OwnRights(context.Background()), readTime)
		defer stop()
		var files fsys.FS
		if files, err = a.Connect(ctx, at.Host); err == nil {
			found, ok = projects.Find(ctx, files, at.Dir)
		}
	}, func() tea.Cmd {
		if err != nil || !ok {
			a.shell.Notify(kit.MessageWarning, a.text(textNoProject))
			return nil
		}
		return a.shell.Open(tui.Target{Kind: Kind, Host: at.Host, Path: found.Root}, tui.InNewTab)
	})
}

// subject is one side of a change in a repository.
type subject struct {
	host, root string
	change     git.Change
	staged     bool
	// commit is the one that made the change to parent, both empty for a change that is in none.
	commit, parent string
}

func (s subject) path() string { return path.Join(s.root, s.change.Path) }

// compares reports whether git has something to compare: not for a repository of its own.
func (s subject) compares() bool {
	return s.change.Path != "" && s.change.Path[len(s.change.Path)-1] != '/'
}
