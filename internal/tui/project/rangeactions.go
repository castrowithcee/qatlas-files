package project

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actCompare kit.ActionID = "project.compare"
	// actCompareBranch is the button of the list of branches, where "=" would be typed into the filter.
	actCompareBranch kit.ActionID = "project.compare.branch"
	actSwap          kit.ActionID = "project.swap"
	actBase          kit.ActionID = "project.base"
)

// rangeKeys are the keys of the list of branches.
func rangeKeys() []kit.Action {
	return []kit.Action{{ID: actCompareBranch, Level: kit.LevelGlobal, DefaultKeys: []string{"ctrl+r"}, Help: textCompareStates, Explain: textExplainCompareHere,
		Pages: []string{tui.PickPage}}}
}

func (a *area) rangeActions() []tui.Action {
	compare := kit.Action{ID: actCompare, Level: kit.LevelLetter, DefaultKeys: []string{"="}, Help: textCompareStates, Explain: textExplainCompare, Pages: []string{string(KindHistory)}}
	// "~" is the first free key by the rules: "s" and "S" mean stage and search, "ctrl+s" stops the terminal.
	swap := kit.Action{ID: actSwap, Level: kit.LevelLetter, DefaultKeys: []string{"~"}, Help: textSwap, Explain: textExplainSwap, Pages: []string{string(KindRange)}}
	base := kit.Action{ID: actBase, Help: textFullDiff, Explain: textExplainBase, Pages: []string{string(KindRange)}}
	reload := tui.Standard(kit.ActionReload, KindRange)
	reload.Explain = textExplainReload
	return []tui.Action{
		{Action: compare, Command: "compare commits", Aliases: []string{"compare branches", "compare tags"}, Does: kit.CommandDo, Priority: 3,
			Ready: func(t tui.Tab) kit.TextID { _, why := t.(*historyTab).toCompare(); return why },
			Run:   func(t tui.Tab) tea.Cmd { return t.(*historyTab).compareStates() }},
		{Action: swap, Command: "swap sides", Does: kit.CommandDo, Priority: 2, Run: func(t tui.Tab) tea.Cmd { return t.(*rangeTab).swap() }},
		{Action: base, Command: "merge base", Aliases: []string{"full difference"}, Does: kit.CommandDo, Priority: 3,
			Label: func(t tui.Tab) kit.TextID {
				if t.(*rangeTab).full {
					return textSinceBase
				}
				return textFullDiff
			},
			Ready: func(t tui.Tab) kit.TextID {
				if !t.(*rangeTab).span.branches {
					return textNotBranches
				}
				return ""
			},
			Run: func(t tui.Tab) tea.Cmd { return t.(*rangeTab).switchBase() }},
		{Action: reload, Command: "reload comparison", Does: kit.CommandDo, Priority: 7, Run: func(t tui.Tab) tea.Cmd { return t.(*rangeTab).Reload() }},
	}
}

// toCompare are the ticked commits, or the marked one, and why they cannot be compared.
func (t *historyTab) toCompare() ([]git.LogEntry, kit.TextID) {
	if t.broken != nil || len(t.all) == 0 {
		return nil, textNoCommit
	}
	var picked []git.LogEntry
	for _, id := range t.list.Ticked() {
		if i := slices.IndexFunc(t.all, func(e git.LogEntry) bool { return e.ID == string(id) }); i >= 0 {
			picked = append(picked, t.all[i])
		}
	}
	if len(picked) == 0 {
		if t.open != nil {
			return []git.LogEntry{t.open.entry}, ""
		}
		id, _ := t.list.Selected()
		if i := slices.IndexFunc(t.all, func(e git.LogEntry) bool { return e.ID == string(id) }); i >= 0 {
			return []git.LogEntry{t.all[i]}, ""
		}
		return nil, textNoCommit
	}
	if len(picked) > 2 {
		return nil, textTooManyCommits
	}
	return picked, ""
}

// compareStates compares the two ticked commits, the lower one in the list being the older. One commit is compared with
// the state that is checked out.
func (t *historyTab) compareStates() tea.Cmd {
	picked, why := t.toCompare()
	if why != "" {
		t.area.shell.Notify(kit.MessageWarning, t.area.text(why))
		return nil
	}
	now := end{ref: "HEAD", label: "HEAD"}
	if len(picked) == 2 {
		if slices.IndexFunc(t.all, func(e git.LogEntry) bool { return e.ID == picked[0].ID }) < slices.IndexFunc(t.all, func(e git.LogEntry) bool { return e.ID == picked[1].ID }) {
			picked[0], picked[1] = picked[1], picked[0]
		}
		now = end{ref: picked[1].ID, label: picked[1].ID[:min(len(picked[1].ID), shortID)]}
	}
	old := end{ref: picked[0].ID, label: picked[0].ID[:min(len(picked[0].ID), shortID)]}
	return t.area.compareStates(span{host: t.at.Host, root: t.at.Path, old: old, now: now})
}

// compareStates opens the comparison of the states in a tab of its own.
func (a *area) compareStates(s span) tea.Cmd {
	a.span = s
	return a.shell.Open(tui.Target{Kind: KindRange, Host: s.host, Path: s.root}, tui.InNewTab)
}

// compareBranch compares the marked branch with the one that is checked out.
func (t *Tab) compareBranch(r repo, all []git.Branch, to git.Branch, p *tui.Picker) tea.Cmd {
	if to.Current {
		t.area.shell.Notify(kit.MessageStatus, t.text(textCompareSelf))
		return nil
	}
	label := "HEAD"
	if i := slices.IndexFunc(all, func(b git.Branch) bool { return b.Current }); i >= 0 {
		label = all[i].Name
	}
	p.Close()
	return t.area.compareStates(span{host: t.at.Host, root: r.root, old: end{ref: "HEAD", label: label}, now: end{ref: to.Ref(), label: to.Name}, branches: true})
}
