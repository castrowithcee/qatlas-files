package project

import (
	"context"
	"errors"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// switched says that another branch is checked out, or why not.
type switched struct {
	root, name string
	err        error
}

func canBranch(t *Tab) kit.TextID {
	if why := t.idle(); why != "" {
		return why
	}
	if r, ok := t.repo(); !ok || r.err != nil {
		return textWhichRepo
	}
	return ""
}

// branches lists the branches of the marked repository to switch to one.
func (t *Tab) branches() tea.Cmd {
	r, _ := t.repo()
	files := t.files
	var all []git.Branch
	var err error
	return t.area.shell.Background(func() {
		ctx, stop := context.WithTimeout(t.ctx, readTime)
		defer stop()
		all, err = git.Branches(ctx, files, r.root)
	}, func() tea.Cmd {
		switch {
		case !t.shows():
			return nil
		case err != nil:
			t.complain(err)
			return nil
		}
		return t.pickBranch(r, all)
	})
}

func (t *Tab) pickBranch(r repo, all []git.Branch) tea.Cmd {
	const here, there = "here", "there"
	items, known := make([]kit.ListItem, 0, len(all)), map[kit.ItemID]git.Branch{}
	for _, b := range all {
		group, name := here, "  "+b.Name
		if b.Current {
			name = "* " + b.Name
		}
		if b.Remote {
			group = there
		}
		id := kit.ItemID(group + " " + b.Name)
		known[id] = b
		items = append(items, kit.ListItem{ID: id, Group: group, Cells: []string{name, when(b.When), b.Subject}})
	}
	// to is what an entry leads to. A branch that follows the remote one already stands for it.
	to := func(id kit.ItemID) git.Branch {
		b := known[id]
		if i := slices.IndexFunc(all, func(other git.Branch) bool { return b.Remote && other.Upstream == b.Name }); i >= 0 {
			return all[i]
		}
		return b
	}
	return t.area.shell.Pick(tui.Pick{
		Screen: "project/branches", Title: textBranches, Empty: textNoBranches,
		Columns: []kit.Column{{Title: textBranch}, {Title: textColumnWhen, Optional: true, Dimmed: true}, {Title: textColumnSubject, Optional: true, Flex: true, Dimmed: true}},
		Groups:  []kit.ListGroup{{Key: here, Title: t.text(textBranchesHere)}, {Key: there, Title: t.text(textBranchesThere)}},
		Items:   items,
		Buttons: []kit.FormButton{{Action: actCompareBranch, Label: textCompareStates}},
		Press: func(_ kit.ActionID, id kit.ItemID, p *tui.Picker) tea.Cmd {
			return t.compareBranch(r, all, known[id], p)
		},
		Menu: func(id kit.ItemID) kit.TextID {
			if to(id).Current || canBranch(t) != "" {
				return ""
			}
			return textSwitch
		},
		Open: func(id kit.ItemID) tea.Cmd {
			to := to(id)
			if to.Current {
				t.area.shell.Notify(kit.MessageStatus, t.text(textAlreadyOn, to.Name))
				return nil
			}
			name := to.Name
			if to.Remote {
				name = to.Local
			}
			return t.switchTo(r, name, func(ctx context.Context, files fsys.FS) error { return git.Switch(ctx, files, r.root, to) })
		},
	})
}

// newBranch asks for the name of a branch that begins at the last commit.
func (t *Tab) newBranch() tea.Cmd {
	r, _ := t.repo()
	return t.area.shell.AskText(tui.Prompt{Screen: "project/branch", Title: textNewBranchTitle, Question: t.text(textNewBranchAsk, r.name, r.work.Branch), Input: true, Yes: textNewBranch},
		func(name string) tea.Cmd {
			if name = strings.TrimSpace(name); name == "" {
				return nil
			}
			return t.switchTo(r, name, func(ctx context.Context, files fsys.FS) error { return git.NewBranch(ctx, files, r.root, name) })
		})
}

// switchTo runs do, which checks name out. It goes on when the tab closes.
func (t *Tab) switchTo(r repo, name string, do func(context.Context, fsys.FS) error) tea.Cmd {
	// The branch list stays open for as long as the person likes.
	if why := canBranch(t); why != "" {
		t.area.shell.Notify(kit.MessageWarning, t.text(why))
		return nil
	}
	t.busy = true
	files := t.files
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		return switched{root: r.root, name: name, err: do(ctx, files)}
	})
}

func (t *Tab) settleSwitch(msg switched) tea.Cmd {
	t.busy, t.stale = false, true
	shell, at := t.area.shell, t.place(msg.root)
	var refused *git.Error
	switch {
	case msg.err == nil:
		shell.Notify(kit.MessageResult, t.text(textSwitched, msg.name))
	case errors.As(msg.err, &refused):
		var said []string
		for line := range strings.SplitSeq(refused.Text, "\n") {
			said = append(said, command.Clean(line))
		}
		_ = shell.Confirm(tui.Prompt{Screen: "project/switch", Title: textGitRefused, Question: t.text(textNoSwitch, msg.name), Details: said, Notice: true}, nil)
	default:
		t.complain(msg.err)
	}
	// Also a refusal may have changed something, such as in a hook.
	return tea.Batch(shell.Tell(repoChanged{at.Host, at.Path}), shell.Tell(tui.FoldersChanged{Below: &at}))
}
