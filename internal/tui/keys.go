package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The actions of the frame, beside those of kit.StandardActions it uses.
const (
	ActTabNew       kit.ActionID = "tab.new"
	ActTabClose     kit.ActionID = "tab.close"
	ActTabPrev      kit.ActionID = "tab.prev"
	ActTabNext      kit.ActionID = "tab.next"
	ActTabMoveLeft  kit.ActionID = "tab.move.left"
	ActTabMoveRight kit.ActionID = "tab.move.right"
	ActTabList      kit.ActionID = "tab.list"
	ActTabPin       kit.ActionID = "tab.pin"
	ActTheme        kit.ActionID = "theme"
	ActLanguage     kit.ActionID = "language"
	ActAnswer       kit.ActionID = "answer"
	ActQuitStay     kit.ActionID = "quit.stay"
)

// The keys parts of the kit read, the same in every area.
const (
	ActUp       kit.ActionID = "up"
	ActDown     kit.ActionID = "down"
	ActLeft     kit.ActionID = "left"
	ActRight    kit.ActionID = "right"
	ActPageUp   kit.ActionID = "page.up"
	ActPageDown kit.ActionID = "page.down"
	ActFirst    kit.ActionID = "first"
	ActLast     kit.ActionID = "last"
	ActEnter    kit.ActionID = "enter"
	ActNext     kit.ActionID = "next"
	ActPrevious kit.ActionID = "previous"
	ActConfirm  kit.ActionID = "confirm"
	ActToggle   kit.ActionID = "toggle"
	ActForAll   kit.ActionID = "forall"
	ActOutline  kit.ActionID = "help.outline"
)

// ListKeys are the keys of a list in any area.
func ListKeys() kit.ListKeys {
	return kit.ListKeys{Up: ActUp, Down: ActDown, PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast,
		Left: ActLeft, Right: ActRight, Enter: ActEnter, Search: kit.ActionSearch, Back: kit.ActionBack}
}

// frameArea holds what the frame itself brings.
func (s *Shell) frameArea() Area {
	return Area{Actions: s.programActions(), Keys: frameKeys(), Texts: frameTexts(), Help: HelpPages(helpFiles)}
}

func frameKeys() []kit.Action {
	move := func(id kit.ActionID, help, explain kit.TextID, key string) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelMove, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	forceQuit := Standard(kit.ActionForceQuit)
	forceQuit.Explain, forceQuit.SecondWayOf = textExplainQuit, kit.ActionQuit
	return []kit.Action{
		forceQuit, Standard(kit.ActionHelpF9), Standard(kit.ActionActionsF4), Standard(kit.ActionBack), Standard(kit.ActionSearch),
		move(ActUp, kit.TextKeyUp, textExplainUp, "up"), move(ActDown, kit.TextKeyDown, textExplainDown, "down"),
		move(ActLeft, kit.TextKeyLeft, textExplainLeft, "left"), move(ActRight, kit.TextKeyRight, textExplainRight, "right"),
		move(ActPageUp, kit.TextKeyPageUp, textExplainPageUp, "pgup"), move(ActPageDown, kit.TextKeyPageDown, textExplainPageDown, "pgdown"),
		move(ActFirst, kit.TextKeyFirst, textExplainFirst, "home"), move(ActLast, kit.TextKeyLast, textExplainLast, "end"),
		move(ActEnter, kit.TextKeyEnter, textExplainEnter, "enter"),
		move(ActNext, kit.TextKeyNext, textExplainNext, "tab"), move(ActPrevious, kit.TextKeyPrevious, textExplainPrevious, "shift+tab"),
		move(ActToggle, kit.TextKeyToggle, textExplainToggle, "space"),
		{ID: ActConfirm, Level: kit.LevelConfirm, DefaultKeys: []string{"y"}, Help: kit.TextKeyYes, Explain: textExplainConfirm},
		{ID: ActForAll, Level: kit.LevelConfirm, DefaultKeys: []string{"a"}, Help: textForAll, Explain: textExplainForAll},
		{ID: ActOutline, Level: kit.LevelHelp, DefaultKeys: []string{"o"}, Help: kit.TextHelpOutline, Explain: textExplainOutline},
	}
}

func (s *Shell) programActions() []Action {
	do := func(f func() tea.Cmd) func(Tab) tea.Cmd { return func(Tab) tea.Cmd { return f() } }
	quit := Standard(kit.ActionQuit)
	quit.Explain = textExplainQuit
	letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
	}
	// A function key also works where letters are typed text.
	answer := kit.Action{ID: ActAnswer, Level: kit.LevelGlobal, DefaultKeys: []string{"f8"}, Help: textKeyAnswer, Explain: textExplainAnswer}
	return []Action{
		{Action: Standard(kit.ActionCommand), Command: "commands", Does: kit.CommandGo, Run: do(s.openCommands)},
		{Action: Standard(kit.ActionActions), Command: "actions", Aliases: []string{"keys"}, Does: kit.CommandGo, Run: do(s.openActions)},
		{Action: Standard(kit.ActionHelp), Command: "help", Does: kit.CommandGo, Run: do(s.openHelp)},
		{Action: kit.Action{ID: ActTheme, Help: textKeyTheme, Explain: textExplainTheme}, Command: "theme", Does: kit.CommandDo, Run: do(s.stepTheme)},
		{Action: kit.Action{ID: ActLanguage, Help: textKeyLanguage, Explain: textExplainLanguage}, Command: "language", Does: kit.CommandDo, Run: do(s.switchLanguage)},
		{Action: quit, Command: "quit", Aliases: []string{"exit"}, Does: kit.CommandDo, Run: do(s.requestQuit)},
		{Action: letter(ActQuitStay, "Q", textKeyQuitStay, textExplainQuitStay), Command: "stay and quit", Does: kit.CommandDo,
			Run: do(s.quitStaying), Ready: s.needsCaller},
		{Action: answer, Command: "answer", Does: kit.CommandDo, Priority: 1, Run: do(s.answerHeld), Ready: s.needsQuestion},
	}
}

// tabActions work on the line of the tabs, so they have no place on a page.
func (s *Shell) tabActions() []Action {
	kinds := s.tabKinds()
	tab := func(id kit.ActionID, key, command string, help, explain kit.TextID, run func(Tab) tea.Cmd) Action {
		return Action{
			Action:  kit.Action{ID: id, Level: kit.LevelGlobal, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: kinds},
			Command: command, Does: kit.CommandDo, Run: run,
		}
	}
	line := func(id kit.ActionID) func(Tab) tea.Cmd {
		return func(Tab) tea.Cmd {
			req, _ := s.docs.Act(id)
			return s.tabRequest(req)
		}
	}
	several := func(a Action) Action { a.Ready = s.needsSeveral; return a }
	open := tab(ActTabNew, "t", "new tab", textKeyTabNew, textExplainTabNew, func(Tab) tea.Cmd { return s.newTab() })
	open.Level, open.Priority, open.Pages = kit.LevelLetter, 11, append([]string{string(noTab)}, kinds...)
	list := tab(ActTabList, "f3", "all tabs", kit.TextDocTabsAll, textExplainTabList, func(Tab) tea.Cmd { return s.openTabList() })
	list.Does, list.Aliases = kit.CommandGo, []string{"tabs"}
	closing := tab(ActTabClose, "ctrl+]", "close tab", textKeyTabClose, textExplainTabClose, line(ActTabClose))
	closing.Priority = 12
	pin := tab(ActTabPin, "", "pin tab", textKeyPin, textExplainPin, s.togglePin)
	pin.DefaultKeys, pin.Aliases, pin.Label, pin.Ready = nil, []string{"unpin tab"}, s.pinLabel, s.needsPinnable
	return []Action{
		open, closing, list, pin,
		several(tab(ActTabPrev, "ctrl+pgup", "previous tab", kit.TextDocTabsPrev, textExplainTabPrev, line(ActTabPrev))),
		several(tab(ActTabNext, "ctrl+pgdown", "next tab", kit.TextDocTabsNext, textExplainTabNext, line(ActTabNext))),
		several(tab(ActTabMoveLeft, "alt+shift+left", "move tab left", textKeyTabLeft, textExplainTabLeft, line(ActTabMoveLeft))),
		several(tab(ActTabMoveRight, "alt+shift+right", "move tab right", textKeyTabRight, textExplainTabRight, line(ActTabMoveRight))),
	}
}

func (s *Shell) needsCaller(Tab) kit.TextID {
	if s.opts.Leave == nil {
		return textNoCaller
	}
	return ""
}

func (s *Shell) needsQuestion(Tab) kit.TextID {
	if s.heldAsk() == nil {
		return textNoQuestion
	}
	return ""
}

func (s *Shell) needsSeveral(Tab) kit.TextID {
	if len(s.tabs) < 2 {
		return textOneTab
	}
	return ""
}
