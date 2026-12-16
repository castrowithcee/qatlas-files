package tui

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Action is one thing a person can do. The key table, the command search, the action overview, the footer and
// the buttons all come from it.
type Action struct {
	// Action holds the ID, the key, the short name in Help and the sentence in Explain. Pages names the kinds of
	// tab it works in; none means everywhere. Without a key the action is in the command search and nowhere else.
	kit.Action
	// Label, where not nil, returns the short name as the active tab needs it, in place of Help. The tab is never nil.
	Label func(Tab) kit.TextID
	// Command is the name in the command search: lower-case English words.
	Command string
	Aliases []string
	// Does is the prefix of the command, kit.CommandGo or kit.CommandDo.
	Does kit.CommandKind
	// Button, where not 0, shows the action as a button above the tab. The highest stands first.
	Button int
	// Priority orders the footer: a lower one stays longer.
	Priority int
	// Ready returns the text that says why the action cannot run now, or "". Nil is always ready. The tab is nil
	// while none is open.
	Ready func(Tab) kit.TextID
	Run   func(Tab) tea.Cmd
}

// Area is what one area brings to the frame.
type Area struct {
	Kinds   []KindSpec
	Actions []Action
	// Keys are keys the parts of the area read themselves, and second ways of its actions. They are in no list. Several
	// areas may bring the same one, each for its own kinds of tab.
	Keys []kit.Action
	// Hosts knows the connections to remote hosts. One area brings it, the others leave it nil.
	Hosts Hosts
	// Mark, where not nil, stands in the header of every tab while it returns true.
	Mark func() (kit.StatusMark, bool)
	// Texts are English and German.
	Texts i18n.Catalogs[kit.TextID]
	// Help holds one folder of Markdown pages per topic, as HelpPages returns it; nil for none.
	Help fs.FS
	// Work, where not nil, names the work in the background that quitting would stop.
	Work func() []string
	// Start, where not nil, runs once when the interface starts.
	Start func() tea.Cmd
}

// actionSet holds every registered action. Several areas may bring the same action, such as delete, each for its
// own kinds of tab: one key and one command then do what the active tab needs.
type actionSet struct {
	ids  []kit.ActionID
	byID map[kit.ActionID][]Action
}

func newActionSet(areas []Area) (*actionSet, error) {
	set := &actionSet{byID: map[kit.ActionID][]Action{}}
	var errs []error
	for _, area := range areas {
		for _, a := range area.Actions {
			if a.Command == "" || a.Help == "" || a.Explain == "" || a.Run == nil || a.Does == kit.CommandKindNone {
				errs = append(errs, fmt.Errorf("action %q needs a command with its kind, a name, a sentence and a run function", a.ID))
			}
			same := set.byID[a.ID]
			if same == nil {
				set.ids = append(set.ids, a.ID)
			} else if len(a.Pages) == 0 || len(same[0].Pages) == 0 {
				errs = append(errs, fmt.Errorf("action %q is listed twice, so each needs its kinds of tab", a.ID))
			}
			set.byID[a.ID] = append(same, a)
		}
	}
	return set, errors.Join(errs...)
}

// table is the key table entry of every action with a key.
func (s *actionSet) table() []kit.Action {
	var out []kit.Action
	for _, id := range s.ids {
		entry := s.byID[id][0].Action
		if len(entry.DefaultKeys) == 0 {
			continue
		}
		entry.Pages = nil
		for _, a := range s.byID[id] {
			entry.Pages = append(entry.Pages, a.Pages...)
		}
		out = append(out, entry)
	}
	return out
}

// addKeys puts keys into table. Two areas with a part of the kit, such as its editor, bring the same key for their own
// kinds of tab, which is one entry then.
func addKeys(table, keys []kit.Action) []kit.Action {
	for _, k := range keys {
		i := slices.IndexFunc(table, func(a kit.Action) bool { return a.ID == k.ID })
		if i < 0 || len(table[i].Pages) == 0 || len(k.Pages) == 0 {
			table = append(table, k)
			continue
		}
		table[i].Pages = append(slices.Clone(table[i].Pages), k.Pages...)
	}
	return table
}

// in is every action once, each as it works in tabs of kind k where it does.
func (s *actionSet) in(k Kind) []Action {
	out := make([]Action, len(s.ids))
	for i, id := range s.ids {
		out[i] = s.byID[id][0]
		for _, a := range s.byID[id] {
			if a.worksIn(k) {
				out[i] = a
			}
		}
	}
	return out
}

// action returns the action id for the active tab, or the one id is a second way of.
func (s *Shell) action(id kit.ActionID) (Action, bool) {
	for _, a := range s.actions.in(s.activeKind()) {
		if a.ID == id || slices.Contains(s.keys.SecondWays(a.ID), id) {
			return a, true
		}
	}
	return Action{}, false
}

// Standard returns a standard action of the kit for tabs of the given kinds, or for every tab without one.
func Standard(id kit.ActionID, kinds ...Kind) kit.Action {
	all := kit.StandardActions()
	a := all[slices.IndexFunc(all, func(a kit.Action) bool { return a.ID == id })]
	for _, k := range kinds {
		a.Pages = append(a.Pages, string(k))
	}
	return a
}

func (a Action) worksIn(k Kind) bool {
	return len(a.Pages) == 0 || slices.Contains(a.Pages, string(k))
}

// label is the short name of a, which works in t.
func (a Action) label(t Tab) kit.TextID {
	if a.Label != nil && t != nil {
		return a.Label(t)
	}
	return a.Help
}

// refusal says why a cannot run now, or "".
func (s *Shell) refusal(a Action) string {
	if !a.worksIn(s.activeKind()) {
		return s.text.Lookup(textNotHere)
	}
	if a.Ready != nil {
		if id := a.Ready(s.Active()); id != "" {
			return s.text.Lookup(id)
		}
	}
	return ""
}

// Do runs the action id as its key would, such as one of another area.
func (s *Shell) Do(id kit.ActionID) tea.Cmd { return s.run(id) }

// run does what a key, a click or a command asked for. An action of no area is a key the active tab reads.
func (s *Shell) run(id kit.ActionID) tea.Cmd {
	a, ok := s.action(id)
	if !ok && id == kit.ActionBack && s.page.tab != nil {
		return s.back()
	}
	if !ok {
		return s.toTab(id)
	}
	if reason := s.refusal(a); reason != "" {
		s.Notify(kit.MessageWarning, reason)
		return nil
	}
	return a.Run(s.Active())
}

// commands are the entries of the command search, one for every action.
func (s *Shell) commands() []kit.Command {
	out := make([]kit.Command, 0, len(s.actions.ids))
	for _, a := range s.actions.in(s.activeKind()) {
		out = append(out, kit.Command{
			Name: a.Command, Aliases: a.Aliases, Kind: a.Does, Description: a.Explain, Action: a.ID,
			Available: func(kit.Context) (bool, string) {
				reason := s.refusal(a)
				return reason == "", reason
			},
		})
	}
	return out
}

// hints name the actions that can run now, after the keys of the tab.
func (s *Shell) hints() []kit.Hint {
	var out []kit.Hint
	if t := s.Active(); t != nil {
		out = append(out, t.Hints()...)
	}
	if s.page.tab != nil && !slices.ContainsFunc(out, func(h kit.Hint) bool { return h.Action == kit.ActionBack }) {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: kit.TextKeyBack})
	}
	for _, a := range s.actions.in(s.activeKind()) {
		if len(a.DefaultKeys) == 0 || s.refusal(a) != "" {
			continue
		}
		h := kit.Hint{Action: a.ID, Label: a.label(s.Active()), Priority: a.Priority}
		// The commands hold every action, so a click reaches each of them at every width.
		if a.ID == kit.ActionHelp || a.ID == kit.ActionQuit || a.ID == kit.ActionMenu || a.ID == kit.ActionCommand {
			h.Kind = kit.HintAlways
		}
		out = append(out, h)
	}
	return out
}

// buttons are the actions of the bar that can run now.
func (s *Shell) buttons() []kit.BarAction {
	var picked []Action
	for _, a := range s.actions.in(s.activeKind()) {
		if a.Button > 0 && s.refusal(a) == "" {
			picked = append(picked, a)
		}
	}
	slices.SortStableFunc(picked, func(a, b Action) int { return cmp.Compare(b.Button, a.Button) })
	out := make([]kit.BarAction, len(picked))
	for i, a := range picked {
		out[i] = kit.BarAction{Action: a.ID, Label: a.label(s.Active())}
	}
	return out
}
