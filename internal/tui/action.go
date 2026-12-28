package tui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Action is one thing a person can do. The key table, the command search, the action overview and the action bar
// all come from it.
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
	// Priority puts the action into the action bar, where the lowest, 1, stands first and stays longest. The main actions
	// of a tab have 1 or 2. With 0 the action is only in the overview and in the command search.
	Priority int
	// Short, where not empty, is the name in the action bar in place of Help.
	Short kit.TextID
	// Ready returns the text that says why the action cannot run now, or "". Nil is always ready. The tab is nil
	// while none is open.
	Ready func(Tab) kit.TextID
	// Writes keeps the action from a tab that is ReadOnly.
	Writes bool
	// OnEntry puts the action into the context menu of an entry: it reports whether the action is about that entry, or
	// with several about all the selected ones it is among. OneEntry and EachEntry are the usual answers. Nil is for what
	// is about anything else, such as the folder or the program.
	OnEntry func(t Tab, several bool) bool
	Run     func(Tab) tea.Cmd
}

// Area is what one area brings to the frame.
type Area struct {
	Kinds   []KindSpec
	Actions []Action
	// Keys are keys the parts of the area read themselves, and second ways of its actions. They are in no list. Several
	// areas may bring the same one, each for its own kinds of tab.
	Keys []kit.Action
	// Hosts knows the connections to remote hosts, and Repos the repositories of git. One area brings each, the others
	// leave it nil.
	Hosts Hosts
	Repos Repos
	// Home, where not nil, returns the home directory of the user on a host. It runs outside the event loop, except for
	// this device. One area brings it.
	Home func(ctx context.Context, host string) (string, error)
	// Mark, where not nil, stands in the header while it returns true. It is only for what the person has to react to.
	Mark func() (kit.StatusMark, bool)
	// Entries, where not nil, are the further commands of the command search. It runs on the event loop each time that
	// opens, with the active tab, which is nil while none is open.
	Entries func(Tab) []Entry
	// Shortcuts, where not nil, returns the keys of the person's own, each of which passed KeyTaken and none of which
	// is there twice. It runs on the event loop with every key and must not wait.
	Shortcuts func() []Shortcut
	// Texts are English and German.
	Texts i18n.Catalogs[kit.TextID]
	// Help holds one folder of Markdown pages per topic, as HelpPages returns it; nil for none.
	Help fs.FS
	// Work, where not nil, names the work in the background that quitting would stop.
	Work func() []string
	// Start, where not nil, runs once when the interface starts.
	Start func() tea.Cmd
}

// Entry is a command of the command search that no action stands for, such as one for each stored command.
type Entry struct {
	// Of is the action the entry is a case of; it is listed only where that can run.
	Of kit.ActionID
	// Name is what a person calls it. The search shows it in lower case, told apart from the other commands.
	Name        string
	Description kit.TextID
	Args        []any
	Run         func(Tab) tea.Cmd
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

// label is the short name of a in t.
func (a Action) label(t Tab) kit.TextID {
	// A kind of tab a does not work in is none its Label knows.
	if a.Label != nil && t != nil && a.worksIn(t.Info().Target.Kind) {
		return a.Label(t)
	}
	return a.Help
}

// refusal says why a cannot run now, or "".
func (s *Shell) refusal(a Action) string {
	if !a.worksIn(s.activeKind()) {
		return s.text.Lookup(textNotHere)
	}
	if r, ok := s.Active().(ReadOnly); ok && a.Writes && r.ReadOnly() {
		return s.text.Lookup(TextArchive)
	}
	if a.Ready != nil {
		if id := a.Ready(s.Active()); id != "" {
			return s.text.Lookup(id)
		}
	}
	return ""
}

// refused is the last action that could not run, with the message that said so.
type refused struct {
	action  Action
	message *kit.Message
}

// Do runs the action id as its key would, such as one of another area.
func (s *Shell) Do(id kit.ActionID) tea.Cmd { return s.run(id) }

// run does what a key, a click or a command asked for. An action of no area is a key the active tab reads.
func (s *Shell) run(id kit.ActionID) tea.Cmd {
	if cmd, ok := s.runShortcut(id); ok {
		return cmd
	}
	a, ok := s.action(id)
	if !ok && id == kit.ActionBack && s.page.tab != nil {
		return s.back()
	}
	if !ok {
		return s.toTab(id)
	}
	if reason := s.refusal(a); reason != "" {
		s.Notify(kit.MessageWarning, reason)
		s.refused = refused{a, s.message}
		return nil
	}
	if t := s.Active(); t != nil && a.ID == kit.ActionReload {
		host := t.Info().Target.Host
		s.staleBranches(func(h string) bool { return h == host })
	}
	return a.Run(s.Active())
}

// commands are the entries of the command search: one for every action but its own, then those of the areas, whose
// run functions runs holds by the action they are given.
func (s *Shell) commands() (out []kit.Command, runs map[kit.ActionID]func(Tab) tea.Cmd) {
	out = make([]kit.Command, 0, len(s.actions.ids))
	taken := map[string]bool{}
	for _, a := range s.actions.in(s.activeKind()) {
		for _, name := range append([]string{a.Command}, a.Aliases...) {
			taken[name] = true
		}
		if a.ID == kit.ActionCommand || a.ID == ActAnswer && s.heldAsk() == nil {
			continue // it would do nothing from here
		}
		out = append(out, kit.Command{
			Name: a.Command, Aliases: a.Aliases, Kind: a.Does, Description: a.Explain, Action: a.ID,
			Available: func(kit.Context) (bool, string) {
				reason := s.refusal(a)
				return reason == "", reason
			},
		})
	}
	runs = map[kit.ActionID]func(Tab) tea.Cmd{}
	for _, entries := range s.entries {
		for _, e := range entries(s.Active()) {
			if of, ok := s.action(e.Of); !ok || s.refusal(of) != "" {
				continue
			}
			id := kit.ActionID("entry." + strconv.Itoa(len(runs)))
			runs[id] = e.Run
			out = append(out, kit.Command{Name: entryName(e.Name, taken), Description: e.Description, DescriptionArgs: e.Args,
				Action: id, Available: kit.Always})
		}
	}
	return out, runs
}

// entryName is name as the command search takes it: lower case, single blanks, and like no name in taken, to which it
// is added.
func entryName(name string, taken map[string]bool) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsUpper(r) || !unicode.IsPrint(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, strings.ToLower(name))
	base := cmp.Or(strings.Join(strings.Fields(name), " "), "snippet")
	out := base
	for n := 2; taken[out]; n++ {
		out = base + " (" + strconv.Itoa(n) + ")"
	}
	taken[out] = true
	return out
}
