package tui

import (
	"cmp"
	"slices"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// mainPriority is the last Action.Priority of the actions a footer names before the labels of the fixed keys.
const mainPriority = 2

// priorities of the hints a tab brings itself without one.
var tabPriorities = map[kit.ActionID]int{ActEnter: 3, ActToggle: 4, kit.ActionSearch: 4, kit.ActionBack: 6}

// moves are the keys that only move in what a tab shows.
var moves = []kit.ActionID{ActUp, ActDown, ActLeft, ActRight, ActPageUp, ActPageDown, ActFirst, ActLast, ActNext, ActPrevious}

// hints are the footer: the actions that can run now, the most important ones first, and then the fixed keys. What
// moves in the tab stands at the right and goes first where the width runs short.
func (s *Shell) hints() []kit.Hint {
	var out []kit.Hint
	t := s.Active()
	if t != nil {
		for _, h := range s.tabHints() {
			if h.Kind == kit.HintNormal && slices.Contains(moves, h.Action) && s.input() == kit.InputNavigation {
				h.Kind = kit.HintNavigation
			}
			if h.Priority == 0 {
				h.Priority = cmp.Or(tabPriorities[h.Action], mainPriority)
			}
			out = append(out, h)
		}
	}
	if s.page.tab != nil && !slices.ContainsFunc(out, func(h kit.Hint) bool { return h.Action == kit.ActionBack }) {
		out = append(out, kit.Hint{Action: kit.ActionBack, Label: kit.TextKeyBack, Priority: tabPriorities[kit.ActionBack]})
	}
	for _, a := range s.actions.in(s.activeKind()) {
		if a.Priority == 0 || len(a.DefaultKeys) == 0 || s.refusal(a) != "" {
			continue
		}
		out = append(out, kit.Hint{Action: a.ID, Label: cmp.Or(a.Short, a.label(t)), Priority: a.Priority})
	}
	slices.SortStableFunc(out, func(a, b kit.Hint) int {
		return cmp.Or(cmp.Compare(b2i(a.Kind != kit.HintAnswer), b2i(b.Kind != kit.HintAnswer)), cmp.Compare(a.Priority, b.Priority))
	})
	return s.fitFixed(append(out, s.fixedHints()...))
}

// tabHints are the keys the tab reads itself.
func (s *Shell) tabHints() []kit.Hint {
	if t := s.Active(); t != nil {
		return t.Hints()
	}
	return nil
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// fixedHints are the keys every screen has. Where a letter is typed text, the second way of its action stands instead.
func (s *Shell) fixedHints() []kit.Hint {
	out := []kit.Hint{
		{Action: kit.ActionMenu, Label: kit.TextKeyMenu, Kind: kit.HintAlways},
		{Action: kit.ActionActions, Label: kit.TextKeyActions, Kind: kit.HintAlways},
		{Action: kit.ActionCommand, Label: kit.TextKeyCommands, Priority: 6},
		{Action: kit.ActionHelp, Label: kit.TextKeyHelp, Kind: kit.HintAlways},
		{Action: kit.ActionQuit, Label: kit.TextKeyQuit, Kind: kit.HintAlways},
	}
	if s.input() != kit.InputText {
		return out
	}
	for i, h := range out {
		for _, second := range s.keys.SecondWays(h.Action) {
			if keys := s.pageKeys().Hints([]kit.Hint{{Action: second}}, kit.InputText, s.text); len(keys) > 0 {
				out[i].Action = second
			}
		}
	}
	return out
}

// fitFixed takes the labels of the best known fixed keys away, one by one, until the main actions fit beside them.
func (s *Shell) fitFixed(hints []kit.Hint) []kit.Hint {
	for _, id := range []kit.ActionID{kit.ActionHelp, kit.ActionQuit, kit.ActionMenu} {
		if s.mainWidth(hints) <= s.width*s.footerLines() {
			break
		}
		for i, h := range hints {
			if h.Kind == kit.HintAlways && (h.Action == id || slices.Contains(s.keys.SecondWays(id), h.Action)) {
				hints[i].Label = ""
			}
		}
	}
	return hints
}

// footerLines are the lines the kit gives the footer at most: one in a terminal too low for two beside the header, the
// navigation and the rule.
func (s *Shell) footerLines() int {
	const others = 3
	if s.prefs.FooterRows == 1 || s.height-others-2 < kit.FooterMinWorkspace {
		return 1
	}
	return 2
}

// mainWidth are the cells of what the footer should name at every common width.
func (s *Shell) mainWidth(hints []kit.Hint) int {
	// The kit draws a hint with a label as "[ key label ]".
	const gap, frame = 1, 4
	width := -gap
	for _, g := range s.pageKeys().Hints(hints, s.input(), s.text) {
		if g.Kind == kit.HintAnswer || g.Kind == kit.HintAlways || g.Kind == kit.HintNormal && g.Priority <= mainPriority {
			width += ansi.StringWidth(g.Text()) + gap
			if g.Label != "" {
				width += frame
			} else {
				width += gap
			}
		}
	}
	return width
}
