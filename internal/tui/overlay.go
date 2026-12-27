package tui

import (
	"slices"
	"unicode/utf8"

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
	// screen names the overlay for the help, and table are the keys it reads.
	screen() string
	table() *kit.Keymap
}

// top is the overlay that has the input, nil for the active tab. The help and the action overview over a window come
// first, then a prompt.
func (s *Shell) top() overlay {
	if n := len(s.above); n > 0 {
		return s.above[n-1]
	}
	return s.window()
}

// window is top without what the person has opened over it.
func (s *Shell) window() overlay {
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

func (s *Shell) openHelp() tea.Cmd { return s.show(s.newHelp()) }

// newHelp is the help on the page of the first of windows that has one, else on that of the tab.
func (s *Shell) newHelp(windows ...string) (overlay, error) {
	if t := s.Active(); t != nil {
		windows = append(windows, t.Info().Screen)
	}
	h, err := kit.NewHelp(kit.HelpSpec{
		Pages: s.help, Lang: uiprefs.Language(s.prefs.Language), CloseOutside: true,
		Keys: kit.HelpKeys{Left: ActLeft, Right: ActRight, Next: ActNext, Prev: ActPrevious, Up: ActUp, Down: ActDown,
			PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast, Back: kit.ActionBack, Help: kit.ActionHelp,
			Outline: ActOutline, Enter: ActEnter, Search: kit.ActionSearch},
	}, s.keys, s.text)
	if err == nil {
		h.OpenScreen(append(windows, string(s.activeKind()))...)
	}
	return helpOverlay{h, s}, err
}

func (o helpOverlay) screen() string     { return "help" }
func (o helpOverlay) table() *kit.Keymap { return o.s.keys }

func (o helpOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o helpOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o helpOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o helpOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	if id == kit.ActionBack || id == kit.ActionHelp {
		o.s.drop(o)
	}
	return nil
}

type actionsOverlay struct {
	*kit.ActionOverview
	s    *Shell
	keys *kit.Keymap
	// over is the window whose keys it lists, nil for the tab.
	over overlay
}

func (o actionsOverlay) screen() string     { return "actions" }
func (o actionsOverlay) table() *kit.Keymap { return o.keys }

// openActions lists what can be done now. Where keys type text, that is also what the part of the kit in the tab reads.
func (s *Shell) openActions() tea.Cmd {
	keys, close, typing := s.pageKeys(), kit.ActionActions, s.input() == kit.InputText
	if typing {
		table, err := s.typingKeys()
		if err != nil {
			return s.show(nil, err)
		}
		keys, close = table, kit.ActionActionsF4
	}
	here, everywhere := s.overviewRows(keys, typing)
	if !typing {
		with, rows, err := s.shortcutRows(keys)
		if err != nil {
			return s.show(nil, err)
		}
		keys, here = with, append(here, rows...)
	}
	o, err := kit.NewActionOverview(kit.ActionOverviewSpec{Screen: here, Everywhere: everywhere, Hints: s.hints(), CloseOutside: true, Keys: overviewKeys(close)}, keys, s.text)
	return s.show(actionsOverlay{ActionOverview: o, s: s, keys: keys}, err)
}

// overviewRows are the actions of the active tab by their keys in keys, and those of every tab. While keys type text, what
// has no key left comes last, and only where it can run.
func (s *Shell) overviewRows(keys *kit.Keymap, typing bool) (here []kit.ActionOverviewRow, everywhere []kit.ActionID) {
	var keyless []kit.ActionOverviewRow
	for _, a := range s.actions.in(s.activeKind()) {
		id, ok := keyed(keys, append([]kit.ActionID{a.ID}, s.keys.SecondWays(a.ID)...))
		lost := ok && typing && keys.Keys(id)[0] == typed
		row := kit.ActionOverviewRow{Action: id, Name: a.label(s.Active()), Explain: a.Explain}
		switch {
		case !ok || !a.worksIn(s.activeKind()) || lost && s.refusal(a) != "":
		case len(a.Pages) == 0:
			everywhere = append(everywhere, id)
		case lost:
			keyless = append(keyless, row)
		default:
			here = append(here, row)
		}
	}
	if typing {
		here = append(here, s.partRows(keys)...)
	}
	return append(here, keyless...), everywhere
}

// partRows are the keys the part of the kit in the active tab reads itself.
func (s *Shell) partRows(keys *kit.Keymap) []kit.ActionOverviewRow {
	var out []kit.ActionOverviewRow
	for _, k := range keys.Actions() {
		if _, registered := s.action(k.ID); !registered && k.Explain != "" && len(k.Pages) > 0 && k.SecondWayOf == "" {
			out = append(out, kit.ActionOverviewRow{Action: k.ID})
		}
	}
	return out
}

// keyed is the first of ids with a key in keys.
func keyed(keys *kit.Keymap, ids []kit.ActionID) (kit.ActionID, bool) {
	i := slices.IndexFunc(ids, func(id kit.ActionID) bool { return len(keys.Keys(id)) > 0 })
	if i < 0 {
		return "", false
	}
	return ids[i], true
}

// typed stands where an action has only keys that are text now. No terminal sends it.
const typed = "--"

// typingKeys are the keys of the active tab while keys type text. A second way stands for an action that has no other
// key left. The overview itself still reads the key for its search.
func (s *Shell) typingKeys() (*kit.Keymap, error) {
	kind, isText := s.activeKind(), func(key string) bool { return key == "space" || utf8.RuneCountInString(key) == 1 }
	var table []kit.Action
	has := map[kit.ActionID]bool{}
	for _, a := range s.keys.Actions() {
		if a.ID != kit.ActionSearch {
			a.DefaultKeys = slices.DeleteFunc(a.DefaultKeys, isText)
		}
		if len(a.DefaultKeys) > 0 && (Action{Action: a}).worksIn(kind) {
			table = append(table, a)
			has[a.ID] = true
		}
	}
	table = slices.DeleteFunc(table, func(a kit.Action) bool {
		if has[a.SecondWayOf] || a.SecondWayOf == "" {
			return false
		}
		a.SecondWayOf = ""
		// The kit leaves some keys to second ways alone.
		_, err := kit.NewKeymap([]kit.Action{a}, s.term.Charset)
		has[a.ID] = err == nil
		return err != nil
	})
	for i, a := range table {
		if !has[a.SecondWayOf] {
			table[i].SecondWayOf = ""
		}
	}
	for _, a := range s.actions.in(kind) {
		ways := append([]kit.ActionID{a.ID}, s.keys.SecondWays(a.ID)...)
		if len(a.DefaultKeys) > 0 && !slices.ContainsFunc(ways, func(id kit.ActionID) bool { return has[id] }) {
			// A page of its own lets it share the key.
			a.DefaultKeys, a.Pages, a.Rebind = []string{typed}, []string{string(a.ID)}, kit.RebindNone
			table = append(table, a.Action)
		}
	}
	keys, err := kit.NewKeymap(table, s.term.Charset)
	if err != nil {
		return nil, err
	}
	return keys.Page(string(kind)), nil
}

func (o actionsOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o actionsOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o actionsOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o actionsOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	if id == "" {
		return nil
	}
	// The row for back does what that key does below, unlike the key itself.
	closes := id == kit.ActionBack && !o.Chosen()
	o.s.drop(o)
	switch {
	case closes || id == kit.ActionActions || id == kit.ActionActionsF4:
		return nil
	case o.over != nil && o.s.top() != o.over:
		return nil // the window has gone meanwhile
	case o.over != nil:
		// The window reads it as a click on the hint that names the key.
		return o.over.click(kit.MouseResult{Action: id, Handled: true})
	}
	return o.s.run(id)
}

type commandsOverlay struct {
	*kit.CommandLine
	s *Shell
	// runs are those of the entries of the areas.
	runs map[kit.ActionID]func(Tab) tea.Cmd
}

func (s *Shell) openCommands() tea.Cmd {
	commands, runs := s.commands()
	c, err := kit.NewCommandLine(kit.CommandLineSpec{Commands: commands, CloseOutside: true, Keys: kit.CommandLineKeys{
		Up: ActUp, Down: ActDown, Next: ActNext, Prev: ActPrevious, Enter: ActEnter, Back: kit.ActionBack,
	}}, s.pageKeys(), s.text)
	return s.show(&commandsOverlay{c, s, runs}, err)
}

func (o commandsOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o commandsOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o commandsOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o commandsOverlay) screen() string                  { return "commands" }
func (o commandsOverlay) table() *kit.Keymap              { return o.s.pageKeys() }
func (o commandsOverlay) Input() kit.InputFocus           { return kit.InputText }
func (o commandsOverlay) take(c kit.Command, done bool) tea.Cmd {
	if !done {
		return nil
	}
	o.s.over = nil
	if c.Action == "" {
		return nil
	}
	if run := o.runs[c.Action]; run != nil {
		return run(o.s.Active())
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
func (o tabsOverlay) screen() string                  { return "tabs" }
func (o tabsOverlay) table() *kit.Keymap              { return o.s.Keys(tabLine) }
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
