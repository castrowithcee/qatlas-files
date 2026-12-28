package project

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actBlame kit.ActionID = "project.blame"
	// The keys of a blame come from the order of the kit for the names of the actions. "back" is the "b" of the folder,
	// which means the same there. Of "forward", "f" and "F" are filter and fetch, "ctrl+f" is taken by terminals, and
	// ">" and every other letter of the name mean something else in some tab, so a character of its own is left.
	actBlameBack    kit.ActionID = "project.blame.back"
	actBlameForward kit.ActionID = "project.blame.forward"
	actBlameNext    kit.ActionID = "project.blame.next"
	actBlamePrev    kit.ActionID = "project.blame.prev"
)

// blameActions are the command that opens a blame, and the keys of its tab.
func (a *area) blameActions() []tui.Action {
	page := []string{string(KindBlame)}
	own := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: page}
	}
	on := func(run func(*blameTab) tea.Cmd) func(tui.Tab) tea.Cmd {
		return func(t tui.Tab) tea.Cmd { return run(t.(*blameTab)) }
	}
	ready := func(check func(*blameTab) kit.TextID) func(tui.Tab) kit.TextID {
		return func(t tui.Tab) kit.TextID { return check(t.(*blameTab)) }
	}
	reload := tui.Standard(kit.ActionReload, KindBlame)
	reload.Explain = textExplainReload
	return []tui.Action{
		{Action: kit.Action{ID: actBlame, Help: textBlame, Explain: textExplainBlame}, Command: "blame", Aliases: []string{"git blame", "annotate"},
			Does: kit.CommandDo, Ready: a.canBlame, Run: a.blame},
		{Action: own(actBlameBack, "b", textBlameBack, textExplainBlameBack), Command: "blame back", Does: kit.CommandDo, Priority: 2,
			Ready: ready((*blameTab).canOlder), Run: on((*blameTab).older)},
		{Action: own(actBlameForward, "}", textBlameForward, textExplainBlameForward), Command: "blame forward", Does: kit.CommandDo, Priority: 3,
			Ready: ready((*blameTab).canNewer), Run: on((*blameTab).newer)},
		{Action: own(actBlameNext, "]", textBlameNext, textExplainBlameNext), Command: "blame next match", Does: kit.CommandDo, Priority: 4,
			Ready: ready((*blameTab).canSearch), Run: on(func(t *blameTab) tea.Cmd { return t.next(false) })},
		{Action: own(actBlamePrev, "[", textBlamePrev, textExplainBlamePrev), Command: "blame previous match", Does: kit.CommandDo, Priority: 4,
			Ready: ready((*blameTab).canSearch), Run: on(func(t *blameTab) tea.Cmd { return t.next(true) })},
		{Action: reload, Command: "reload blame", Does: kit.CommandDo, Priority: 7, Run: on((*blameTab).Reload)},
	}
}

// blameTarget is the file a blame of the active tab is for: the one that is marked or selected, or the one that shows.
func (a *area) blameTarget(t tui.Tab) (tui.Target, kit.TextID) {
	if at := t.Info().Target; at.Kind == a.File && at.Path != "" {
		return at, ""
	}
	w, ok := t.(tui.Worker)
	if !ok {
		return tui.Target{}, textBlameNoFile
	}
	at, ok := w.Workplace()
	switch {
	case !ok || len(at.Selected) == 0:
		return tui.Target{}, textBlameNoFile
	case len(at.Selected) > 1:
		return tui.Target{}, textBlameOne
	}
	return tui.Target{Host: at.Host, Path: at.Selected[0]}, ""
}

func (a *area) canBlame(t tui.Tab) kit.TextID {
	_, why := a.blameTarget(t)
	return why
}

func (a *area) blame(t tui.Tab) tea.Cmd {
	at, _ := a.blameTarget(t)
	at.Kind = KindBlame
	return a.shell.Open(at, tui.InNewTab)
}
