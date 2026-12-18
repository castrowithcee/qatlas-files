package folder

import (
	"cmp"
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// actRepos leads from the form for a clone to the list of repositories.
const actRepos kit.ActionID = "folder.clone.repos"

// GitAccounts are the accounts at Git hosts, whose tokens are in the vault.
type GitAccounts interface {
	Accounts() ([]store.Account, error)
	// Repos hands over the repositories of an account page by page. It runs outside the event loop and needs the open
	// vault.
	Repos(ctx context.Context, account store.Account, each func([]accounts.Repo)) error
	// Open reports whether the vault is open, and Opened asks for that and runs then with the open vault.
	Open() bool
	Opened(then func() tea.Cmd) tea.Cmd
	AddAccount() tea.Cmd
	// Problem says in a sentence why Repos failed.
	Problem(err error) string
}

func cloneKeys() []kit.Action {
	return []kit.Action{{ID: actRepos, Level: kit.LevelGlobal, DefaultKeys: []string{"ctrl+r"}, Help: textRepos, Explain: textExplainRepos, Pages: []string{tui.FormPage}}}
}

// The rows of the list that are no repository. The last two stand before the ID of an account.
const (
	rowURL    kit.ItemID = "url"
	rowUnlock kit.ItemID = "unlock"
	rowAdd    kit.ItemID = "add"
	rowAgain             = "again "
	rowRepo              = "repo "
)

// repoList is the open list of the repositories of all accounts.
type repoList struct {
	pane  *pane
	known []store.Account
	of    map[string]*loaded
	// here are the places the repositories on the host come from already, see git.PlaceOf.
	here map[string]bool
	list *tui.Picker
	// ctx ends with the list.
	ctx  context.Context
	stop context.CancelFunc
}

// loaded is what is known of one account.
type loaded struct {
	repos []accounts.Repo
	// asked says that the Git host was asked, busy that it still is, and problem why it ended early.
	asked, busy bool
	problem     string
}

// askRepos shows the repositories of known. Without an account it leads to the form for one.
func (p *pane) askRepos(known []store.Account) tea.Cmd {
	l := &repoList{pane: p, known: known, of: map[string]*loaded{}}
	l.ctx, l.stop = context.WithCancel(context.Background())
	for _, a := range known {
		l.of[a.ID] = &loaded{}
	}
	groups, items := l.rows()
	return p.tab.shell.Pick(tui.Pick{Screen: "folder/repos", Title: textReposTitle, Empty: textNoRepo, Groups: groups, Items: items,
		Columns: []kit.Column{{Title: textRepoName}, {Title: textRepoState}, {Title: textRepoChanged, Optional: true}, {Title: textRepoAbout, Flex: true, Dimmed: true}},
		Start:   l.start, Choose: func(id kit.ItemID, _ *tui.Picker) tea.Cmd { return l.choose(id) },
		Paste: func(text string, _ *tui.Picker) (tea.Cmd, bool) {
			if _, err := git.ParseSource(text); err != nil {
				return nil, false
			}
			l.close()
			return p.newClone().askURL(strings.TrimSpace(text)), true
		}})
}

func (l *repoList) start(list *tui.Picker) tea.Cmd {
	l.list = list
	if len(l.known) == 0 {
		return nil
	}
	if !l.git().Open() {
		list.Select(rowUnlock)
		return l.look()
	}
	return tea.Batch(l.loadAll(), l.look())
}

func (l *repoList) git() GitAccounts { return l.pane.tab.opts.Accounts }

func (l *repoList) close() {
	l.stop()
	l.list.Close()
}

func (l *repoList) loadAll() tea.Cmd {
	var cmds []tea.Cmd
	for _, a := range l.known {
		cmds = append(cmds, l.load(a))
	}
	return tea.Batch(cmds...)
}

// load asks one Git host and shows each page as it comes, so that no account waits for another.
func (l *repoList) load(account store.Account) tea.Cmd {
	at, shell := &loaded{asked: true, busy: true}, l.pane.tab.shell
	l.of[account.ID] = at
	l.fill()
	var err error
	return shell.Background(func() {
		err = l.git().Repos(l.ctx, account, func(page []accounts.Repo) {
			shell.Post(func() tea.Cmd {
				if !l.list.Showing() {
					l.stop()
					return nil
				}
				at.repos = append(at.repos, page...)
				slices.SortStableFunc(at.repos, func(a, b accounts.Repo) int { return b.Changed.Compare(a.Changed) })
				l.fill()
				return nil
			})
		})
	}, func() tea.Cmd {
		at.busy = false
		if err != nil {
			at.problem = l.git().Problem(err)
		}
		if l.list.Showing() {
			l.fill()
		}
		return nil
	})
}

// look finds out which repositories the host has already: those pinned there and those in the folder for clones.
func (l *repoList) look() tea.Cmd {
	p := l.pane
	files, host, home, pins := p.files, p.at.host, p.me.home, p.tab.opts.Projects.Files
	var here map[string]bool
	return p.tab.shell.Background(func() {
		config, _, _ := pins.Config.Load()
		pinned, _, _ := pins.Projects.Load()
		var dirs []string
		for _, one := range pinned.Projects {
			if one.Host == host {
				dirs = append(dirs, fsys.ExpandHome(home, one.Path))
			}
		}
		ctx, stop := context.WithTimeout(l.ctx, lookTime)
		defer stop()
		// Without an answer no repository has the mark. A taken folder is refused later all the same.
		here, _ = git.Origins(ctx, files, fsys.ExpandHome(home, config.CloneDir), dirs)
	}, func() tea.Cmd {
		l.here = here
		if l.list.Showing() {
			l.fill()
		}
		return nil
	})
}

// fill shows what is known by now.
func (l *repoList) fill() {
	_, marked := l.list.Selected()
	if err := l.list.Fill(l.rows()); err != nil {
		l.list.SetNote(err.Error(), true)
		return
	}
	// Where the marked row has gone, the list marks a group, and enter would fold that instead of taking what someone types.
	if _, still := l.list.Selected(); marked && !still {
		l.list.Select(rowURL)
	}
	var notes []string
	busy, failed := false, false
	for _, a := range l.known {
		at := l.of[a.ID]
		busy = busy || at.busy
		if at.problem != "" {
			failed = true
			notes = append(notes, a.Name+": "+at.problem)
		}
	}
	if busy {
		notes = append(notes, l.pane.tab.text(textReposBusy))
	}
	l.list.SetNote(strings.Join(notes, " "), failed)
}

const groupOther = " "

func (l *repoList) rows() ([]kit.ListGroup, []kit.ListItem) {
	text := l.pane.tab.text
	row := func(group string, id kit.ItemID, what kit.TextID) kit.ListItem {
		return kit.ListItem{ID: id, Group: group, Cells: []string{text(what), "", "", ""}}
	}
	groups, items := []kit.ListGroup{{Key: groupOther, Title: text(textOtherRepo)}}, []kit.ListItem{row(groupOther, rowURL, textByURL)}
	if len(l.known) == 0 {
		return groups, append(items, row(groupOther, rowAdd, textAddAccount))
	}
	if !l.git().Open() && !slices.ContainsFunc(l.known, func(a store.Account) bool { return l.of[a.ID].asked }) {
		items = append(items, row(groupOther, rowUnlock, textUnlock))
	}
	for _, a := range l.known {
		title := a.Name
		if host := accounts.HostOf(a.Address); host != a.Name {
			title += " (" + host + ")"
		}
		groups = append(groups, kit.ListGroup{Key: a.ID, Title: title, Keep: true})
		at, again := l.of[a.ID], kit.ItemID(rowAgain+a.ID)
		switch {
		case at.problem != "":
			items = append(items, row(a.ID, again, textRepoAgain))
		case at.asked && !at.busy && len(at.repos) == 0:
			items = append(items, row(a.ID, again, textNoRepos))
		}
		for _, r := range at.repos {
			items = append(items, l.repoRow(a.ID, r))
		}
	}
	return groups, items
}

func (l *repoList) repoRow(account string, r accounts.Repo) kit.ListItem {
	words := []kit.TextID{textRepoPublic}
	if r.Private {
		words[0] = textRepoPrivate
	}
	if r.Fork {
		words = append(words, textRepoFork)
	}
	if r.Archived {
		words = append(words, textRepoArchived)
	}
	if l.here[git.PlaceOf(r.SSH)] || l.here[git.PlaceOf(r.HTTPS)] {
		words = slices.Insert(words, 0, textRepoHere)
	}
	state := make([]string, len(words))
	for i, w := range words {
		state[i] = l.pane.tab.text(w)
	}
	changed := ""
	if !r.Changed.IsZero() {
		changed = r.Changed.Local().Format("2006-01-02")
	}
	return kit.ListItem{ID: kit.ItemID(rowRepo + account + " " + r.Name), Group: account, Cells: []string{r.Name, strings.Join(state, ", "), changed, r.About}}
}

func (l *repoList) choose(id kit.ItemID) tea.Cmd {
	switch id {
	case rowURL:
		l.close()
		return l.pane.newClone().askURL("")
	case rowAdd:
		l.close()
		return l.git().AddAccount()
	case rowUnlock:
		return l.git().Opened(func() tea.Cmd {
			if !l.list.Showing() {
				return nil
			}
			return l.loadAll()
		})
	}
	for _, a := range l.known {
		if id == kit.ItemID(rowAgain+a.ID) {
			return l.git().Opened(func() tea.Cmd { return l.load(a) })
		}
		for _, r := range l.of[a.ID].repos {
			if id != l.repoRow(a.ID, r).ID {
				continue
			}
			if cmp.Or(r.SSH, r.HTTPS) == "" {
				l.list.SetNote(l.pane.tab.text(textRepoNoURL, r.Name), true)
				return nil
			}
			l.close()
			return l.pane.newClone().askRepo(r)
		}
	}
	return nil
}
