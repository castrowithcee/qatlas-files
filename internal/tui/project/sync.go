package project

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// exchange is a way to exchange commits with a remote.
type exchange struct {
	// title names the job and takes the branch and the place, and failed the repository.
	title, failed kit.TextID
	run           func(ctx context.Context, files fsys.FS, root, branch string, r git.Report) error
	// changes says that it changes the working tree.
	changes bool
}

var (
	fetching = exchange{title: textFetchJob, failed: textNoFetch, run: func(ctx context.Context, files fsys.FS, root, _ string, r git.Report) error {
		return git.Fetch(ctx, files, root, r)
	}}
	pulling = exchange{title: textPullJob, failed: textNoPull, run: git.Pull, changes: true}
	pushing = exchange{title: textPushJob, failed: textNoPush, run: git.Push}
)

func (a *area) exchangeActions() []tui.Action {
	return []tui.Action{
		onProject(letter(actPush, "P", textPush, textExplainPush), "push", 2, canPush, pushing.begin()),
		onProject(letter(actPull, "p", textPull, textExplainPull), "pull", 2, canPull, pulling.begin()),
		onProject(letter(actFetch, "F", textFetch, textExplainFetch), "fetch", 3, canReach, fetching.begin()),
		onProject(letter(actBranches, "B", textBranches, textExplainBranches), "branches", 5, canBranch, (*Tab).branches),
		onProject(standard(kit.ActionNew, textNewBranch, textExplainNewBranch), "new branch", 7, canBranch, (*Tab).newBranch),
	}
}

// running is the last exchange of a repository.
type running struct {
	id      jobs.ID
	changes bool
}

// exchanging reports whether one for the repository at still has to end.
func (a *area) exchanging(at fsys.Location) (running, bool) {
	r, ok := a.exchanges[at]
	if !ok {
		return r, false
	}
	for _, j := range a.Jobs.List() {
		if j.ID == r.id && j.Active() {
			return r, true
		}
	}
	return r, false
}

// pulls reports whether a pull changes a repository of the project.
func (t *Tab) pulls() bool {
	for _, r := range t.repos {
		if now, ok := t.area.exchanging(t.place(r.root)); ok && now.changes {
			return true
		}
	}
	return false
}

func (t *Tab) place(root string) fsys.Location { return fsys.Location{Host: t.at.Host, Path: root} }

// canReach says why the marked repository cannot exchange commits now.
func canReach(t *Tab) kit.TextID {
	if why := t.idle(); why != "" {
		return why
	}
	r, ok := t.repo()
	if !ok || r.err != nil {
		return textWhichRepo
	}
	if _, ok := t.area.exchanging(t.place(r.root)); ok {
		return textBusy
	}
	return ""
}

func canPush(t *Tab) kit.TextID {
	if why := canReach(t); why != "" {
		return why
	}
	switch r, _ := t.repo(); {
	case r.work.Detached:
		return textDetached
	case r.work.Commit == "":
		return textNoCommit
	}
	return ""
}

func canPull(t *Tab) kit.TextID {
	if why := canPush(t); why != "" {
		return why
	}
	switch r, _ := t.repo(); {
	case r.work.Merging:
		return textMergeFirst
	case r.work.Upstream == "":
		return textFollowsNone
	}
	return ""
}

// begin starts how for the marked repository.
func (how exchange) begin() func(*Tab) tea.Cmd {
	return func(t *Tab) tea.Cmd {
		r, _ := t.repo()
		t.start(how, r)
		return nil
	}
}

// start adds the job for how. It goes on when the tab closes.
func (t *Tab) start(how exchange, r repo) {
	a, at, branch := t.area, t.place(r.root), r.work.Branch
	id := a.Jobs.Add(jobs.Spec{
		Title: func() string {
			if how.title == textFetchJob {
				return a.text(how.title, at.String())
			}
			return a.text(how.title, branch, at.String())
		},
		Hosts: []string{at.Host},
		Run: func(ctx context.Context, p *jobs.Progress) error {
			p.Step("", 0)
			ctx, end := fsys.AsOne(ctx)
			defer end()
			files, err := a.Connect(ctx, at.Host)
			if err == nil {
				err = how.run(ctx, files, at.Path, branch, git.Report{Progress: p.Step, Say: func(line string) { p.Say(command.Clean(line)) }})
			}
			switch {
			case err == nil:
				p.Step("", 100)
				return nil
			case errors.Is(err, fsys.ErrDeclined):
				return errors.Join(jobs.ErrStopped, err)
			}
			return &reasoned{a, err}
		},
		Ended: func(end jobs.Status) {
			a.shell.Post(func() tea.Cmd { return t.exchanged(how, r, end) })
		},
	})
	a.exchanges[at] = running{id: id, changes: how.changes}
}

// reasoned is an error that says in the language in force what this area knows about it. Only the event loop may ask.
type reasoned struct {
	area *area
	err  error
}

func (e *reasoned) Error() string { return e.area.reason(e.err) }
func (e *reasoned) Unwrap() error { return e.err }

// exchanged lets every tab follow the end of an exchange, and offers what helps after a refusal while t shows.
func (t *Tab) exchanged(how exchange, r repo, end jobs.Status) tea.Cmd {
	shell, at := t.area.shell, t.place(r.root)
	cmd := shell.Tell(repoChanged{at.Host, at.Path})
	if how.changes {
		cmd = tea.Batch(cmd, shell.Tell(tui.FoldersChanged{Below: &at}))
	}
	if end.State == jobs.Failed && t.shows() && t.form == nil {
		// Nobody waits for the prompt, so it has to come as one that takes no key meant for something else.
		go t.offer(how, r, end)
	}
	return cmd
}

func (t *Tab) shows() bool { return t.area.shell.Active() == tui.Tab(t) }

// offer says why an exchange failed. After a push the remote refused it offers to fetch, and else a shell, where git can
// ask for what it lacks. It runs beside the event loop.
func (t *Tab) offer(how exchange, r repo, end jobs.Status) {
	a := t.area
	said := end.Said
	if len(said) == 0 {
		said = strings.Split(strings.TrimSpace(end.Err.Error()), "\n")
	}
	p := tui.Prompt{Screen: "project/refused", Title: textGitRefused, Question: a.text(how.failed, r.name), Consequence: a.text(textAsksInShell), Details: said,
		Yes: textOpenShell, No: textLeave, While: t.shows}
	var refused *git.Error
	if !errors.As(end.Err, &refused) || refused.Kind != nil {
		p.Consequence = strings.Join(strings.Fields(end.Err.Error()), " ")
	}
	next := func() tea.Cmd { return t.shellIn(r.root) }
	if errors.Is(end.Err, git.ErrRejected) {
		p.Yes = textFetch
		next = func() tea.Cmd { t.start(fetching, r); return nil }
	}
	if _, err := a.shell.Ask(context.Background(), p); err == nil {
		a.shell.Post(next)
	}
}

// shellIn opens a shell in the repository root, wherever the mark is.
func (t *Tab) shellIn(root string) tea.Cmd {
	if !t.shows() {
		return nil
	}
	t.shellAt = root
	defer func() { t.shellAt = "" }()
	return t.area.shell.Do(t.area.Shell)
}
