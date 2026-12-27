package tui

import (
	"cmp"
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// mainPriority is the last Action.Priority of the main actions of a tab.
const mainPriority = 2

// tabPriorities are those of the hints a tab brings itself without one. What enter does, such as open, comes first.
var tabPriorities = map[kit.ActionID]int{ActEnter: 1, ActToggle: 4, kit.ActionSearch: 4, kit.ActionBack: 6}

// moves are the keys that only move in what a tab shows.
var moves = []kit.ActionID{ActUp, ActDown, ActLeft, ActRight, ActPageUp, ActPageDown, ActFirst, ActLast, ActNext, ActPrevious}

// hints are the buttons of the action bar: the actions that can run now, the most important ones first. The kit adds the
// action overview and the help, and leaves out what only moves.
func (s *Shell) hints() []kit.Hint {
	var out []kit.Hint
	t := s.Active()
	for _, h := range s.tabHints() {
		if h.Kind == kit.HintNormal && slices.Contains(moves, h.Action) && s.input() == kit.InputNavigation {
			h.Kind = kit.HintNavigation
		}
		if h.Action == ActEnter && h.Label == kit.TextKeyChoose {
			h.Priority = mainPriority + 1 // the list has no entry marked, so there is nothing to open
		}
		if h.Priority == 0 {
			h.Priority = cmp.Or(tabPriorities[h.Action], mainPriority)
		}
		out = append(out, h)
	}
	// A page with changes offers to discard them itself.
	if s.page.tab != nil && !t.Info().Changed && !slices.ContainsFunc(out, func(h kit.Hint) bool { return h.Action == kit.ActionBack }) {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: kit.TextKeyBack, Priority: tabPriorities[kit.ActionBack]})
	}
	for _, a := range s.actions.in(s.activeKind()) {
		if a.Priority == 0 || len(a.DefaultKeys) == 0 || s.refusal(a) != "" {
			continue
		}
		out = append(out, kit.Hint{Action: a.ID, Label: cmp.Or(a.Short, a.label(t)), Priority: a.Priority})
	}
	return out
}

// tabHints are the keys the tab reads itself.
func (s *Shell) tabHints() []kit.Hint {
	if t := s.Active(); t != nil {
		return t.Hints()
	}
	return nil
}
