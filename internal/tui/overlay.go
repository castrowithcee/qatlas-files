package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// overlay is what stands over the screen and takes every key and click: a prompt, the help, the command search,
// the action overview or the list of tabs.
type overlay interface {
	key(tea.KeyPressMsg) tea.Cmd
	click(kit.MouseResult) tea.Cmd
	paste(text string) tea.Cmd
	Wheel(steps int)
	Input() kit.InputFocus
	Hints() []kit.Hint
	Overlay(styles kit.Styles, screen string, width, height int, room kit.Rect) (string, []kit.Target, bool)
	View(styles kit.Styles, width, height int) (string, []kit.Target)
}

// top is the overlay that has the input, nil for the active tab. A prompt stands over everything else.
func (s *Shell) top() overlay {
	if i := slices.IndexFunc(s.asks, func(a *ask) bool { return !s.held(a) }); i >= 0 {
		return askOverlay{s.asks[i].dialog, s, s.asks[i]}
	}
	return s.over
}

// show opens o, or says why it could not be built.
func (s *Shell) show(o overlay, err error) tea.Cmd {
	if err != nil {
		s.Notify(kit.MessageError, err.Error())
		return nil
	}
	s.over = o
	return nil
}

type helpOverlay struct {
	*kit.Help
	s *Shell
}

func (s *Shell) openHelp() tea.Cmd {
	h, err := kit.NewHelp(kit.HelpSpec{
		Pages: s.help, Lang: uiprefs.Language(s.prefs.Language), CloseOutside: true,
		Keys: kit.HelpKeys{Left: ActLeft, Right: ActRight, Next: ActNext, Prev: ActPrevious, Up: ActUp, Down: ActDown,
			PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast, Back: kit.ActionBack, Help: kit.ActionHelp,
			Outline: ActOutline, Enter: ActEnter, Search: kit.ActionSearch},
	}, s.keys, s.text)
	if err == nil {
		h.OpenScreen(string(s.activeKind()))
	}
	return s.show(helpOverlay{h, s}, err)
}

func (o helpOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o helpOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o helpOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o helpOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	if id == kit.ActionBack || id == kit.ActionHelp {
		o.s.over = nil
	}
	return nil
}

type actionsOverlay struct {
	*kit.ActionOverview
	s *Shell
}

func (s *Shell) openActions() tea.Cmd {
	var here []kit.ActionOverviewRow
	var everywhere []kit.ActionID
	for _, a := range s.actions.in(s.activeKind()) {
		switch {
		case len(a.Pages) == 0:
			everywhere = append(everywhere, a.ID)
		case a.worksIn(s.activeKind()):
			here = append(here, kit.ActionOverviewRow{Action: a.ID, Explain: a.Explain})
		}
	}
	o, err := kit.NewActionOverview(kit.ActionOverviewSpec{Screen: here, Everywhere: everywhere, CloseOutside: true, Keys: kit.ActionOverviewKeys{
		Up: ActUp, Down: ActDown, PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast, Enter: ActEnter,
		Search: kit.ActionSearch, Back: kit.ActionBack, Overview: kit.ActionActions,
	}}, s.page(), s.text)
	return s.show(actionsOverlay{o, s}, err)
}

func (o actionsOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o actionsOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o actionsOverlay) paste(string) tea.Cmd            { return nil }
func (o actionsOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	if id == "" {
		return nil
	}
	o.s.over = nil
	if id == kit.ActionBack || id == kit.ActionActions {
		return nil
	}
	return o.s.run(id)
}

type commandsOverlay struct {
	*kit.CommandLine
	s *Shell
}

func (s *Shell) openCommands() tea.Cmd {
	c, err := kit.NewCommandLine(kit.CommandLineSpec{Commands: s.commands(), CloseOutside: true, Keys: kit.CommandLineKeys{
		Up: ActUp, Down: ActDown, Next: ActNext, Prev: ActPrevious, Enter: ActEnter, Back: kit.ActionBack,
	}}, s.page(), s.text)
	return s.show(commandsOverlay{c, s}, err)
}

func (o commandsOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o commandsOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o commandsOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o commandsOverlay) Input() kit.InputFocus           { return kit.InputText }
func (o commandsOverlay) take(c kit.Command, done bool) tea.Cmd {
	if !done {
		return nil
	}
	o.s.over = nil
	if c.Action == "" {
		return nil
	}
	return o.s.run(c.Action)
}

// tabsOverlay is the list of all tabs. The tab line holds its state.
type tabsOverlay struct {
	*kit.DocTabs
	s *Shell
}

func (s *Shell) openTabList() tea.Cmd {
	s.docs.OpenChoice()
	return s.show(tabsOverlay{s.docs, s}, nil)
}

func (o tabsOverlay) key(msg tea.KeyPressMsg) tea.Cmd {
	return o.take(o.Update(msg, kit.InputText))
}
func (o tabsOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o tabsOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o tabsOverlay) Wheel(steps int)                 { o.DocTabs.Wheel(steps) }
func (o tabsOverlay) Input() kit.InputFocus           { return kit.InputText }
func (o tabsOverlay) View(styles kit.Styles, width, height int) (string, []kit.Target) {
	return o.ChoiceView(styles, width, height)
}
func (o tabsOverlay) take(req kit.DocTabRequest, _ bool) tea.Cmd {
	cmd := o.s.tabRequest(req)
	if !o.ChoiceOpen() {
		o.s.over = nil
	}
	return cmd
}
