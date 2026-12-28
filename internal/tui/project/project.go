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

// The kinds of the tabs: the changes of a project, the comparison of one file, the commits of a repository and the
// comparison of two states of it.
const (
	Kind        tui.Kind = "project"
	KindDiff    tui.Kind = "diff"
	KindHistory tui.Kind = "history"
	KindRange   tui.Kind = "range"
)

// KindBlame is the tab that shows the commit of each line of a file.
const KindBlame tui.Kind = "blame"

// ActOpen opens the project of the shown folder.
const ActOpen kit.ActionID = "project"

const (
	actStage  kit.ActionID = "project.stage"
	actCommit kit.ActionID = "project.commit"
	actAmend  kit.ActionID = "project.amend"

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
	// Visit, where not nil, hears of every project that opens, and Missing of every one that is not there.
	Visit, Missing func(fsys.Location) tea.Cmd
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
	// span is the comparison of two states that opens next.
	span span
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
				{Kind: Kind, Icon: icons.Stack, Single: true, Pin: tui.PinPlace, Open: a.open},
				{Kind: KindDiff, Icon: icons.FileDiff, Open: a.openDiff},
				{Kind: KindHistory, Icon: icons.Clock, Single: true, Pin: tui.PinPlace, Open: a.openHistory},
				{Kind: KindBlame, Icon: icons.User, Open: a.openBlame},
				{Kind: KindRange, Icon: icons.FileDiff, Open: a.openRange},
			},
			Actions: append(a.actions(), a.blameActions()...),
			Keys:    append(editorKeys(), rangeKeys()...),
			Texts:   texts(),
			Help:    tui.HelpPages(helpFiles),
			Work:    a.work,
			Repos:   a,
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
func onProject(act kit.Action, command string, priority int, ready func(*Tab) kit.TextID, run func(*Tab) tea.Cmd) tui.Action {
	act.Pages = []string{string(Kind)}
	return tui.Action{Action: act, Command: command, Does: kit.CommandDo, Priority: priority,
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
	stage := on(letter(actStage, "s", textStage, textExplainStage), "stage", 1, canStage, (*Tab).stage)
	stage.Aliases = []string{"unstage"}
	stage.OnEntry = tui.EachEntry
	stage.Label = func(t tui.Tab) kit.TextID { return stageLabel(t.(*Tab).takesBack()) }
	reload := on(standard(kit.ActionReload, "", textExplainReload), "reload changes", 7, func(*Tab) kit.TextID { return "" }, (*Tab).Reload)
	again := reload
	again.Pages, again.Ready = []string{string(KindDiff)}, nil
	again.Run = func(t tui.Tab) tea.Cmd { return t.(*diffTab).load() }
	discard := on(standard(kit.ActionDelete, textDiscard, textExplainDiscard), "discard changes", 4, canDiscard, (*Tab).discard)
	edit := on(standard(kit.ActionEdit, textEdit, textExplainEdit), "open changed file", 4, canEdit, (*Tab).edit)
	discard.OnEntry, edit.OnEntry = tui.EachEntry, tui.OneEntry
	return slices.Concat(a.lineActions(), a.exchangeActions(), a.historyActions(), a.rangeActions(), []tui.Action{
		{Action: letter(ActOpen, "G", textOpen, textExplainOpen), Command: "project changes", Aliases: []string{"git status", "git"}, Does: kit.CommandGo,
			Priority: 8, Writes: true, Ready: needsFolder, Run: a.openAround},
		stage,
		on(letter(actCommit, "K", textCommit, textExplainCommit), "commit", 1, canCommit, func(t *Tab) tea.Cmd { return t.begin(false) }),
		on(letter(actAmend, "A", textAmend, textExplainAmend), "amend last commit", 6, canAmend, func(t *Tab) tea.Cmd { return t.begin(true) }),
		discard,
		on(standard(kit.ActionSave, textCommitYes, textExplainCommitYes), "commit now", 1, canSave, (*Tab).commit),
		edit, reload, again,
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

// Branch implements tui.Repos.
func (a *area) Branch(ctx context.Context, at fsys.Location) tui.Branch {
	ctx, stop := context.WithTimeout(ctx, readTime)
	defer stop()
	files, err := a.Connect(ctx, at.Host)
	if err != nil {
		return tui.Branch{}
	}
	found, ok := projects.Find(ctx, files, at.Path)
	if !ok || !found.Git {
		return tui.Branch{}
	}
	name, err := git.Head(ctx, files, found.Root)
	return tui.Branch{Name: name, Failed: err != nil}
}

// Open implements tui.Repos.
func (a *area) Open(at fsys.Location) tea.Cmd { return a.openAt(at, "") }

// openAround opens the project around the folder of t.
func (a *area) openAround(t tui.Tab) tea.Cmd {
	at, _ := t.(tui.Worker).Workplace()
	home := ""
	if b, ok := t.(tui.Bookmarker); ok {
		for _, mark := range b.Bookmarks() {
			home = mark.Home
		}
	}
	return a.openAt(fsys.Location{Host: at.Host, Path: at.Dir}, home)
}

// openAt opens the pinned project around at, or else the one that is found there. home may be empty.
func (a *area) openAt(at fsys.Location, home string) tea.Cmd {
	if _, pinned, ok := a.Projects.Around(store.Place{Host: at.Host, Home: home, Path: at.Path}); ok {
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
			found, ok = projects.Find(ctx, files, at.Path)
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
	// ranged says that parent is not the one before commit, but the other state of a comparison.
	ranged bool
}

func (s subject) path() string { return path.Join(s.root, s.change.Path) }

// compares reports whether git has something to compare: not for a repository of its own.
func (s subject) compares() bool {
	return s.change.Path != "" && s.change.Path[len(s.change.Path)-1] != '/'
}
