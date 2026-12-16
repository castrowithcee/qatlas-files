package tui

import (
	"cmp"
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// lay opens the help or the action overview over the window o where id is the action for it, and reports whether it was.
// The window keeps everything typed. Where one of the two is open already, the action leads back below it.
func (s *Shell) lay(o overlay, id kit.ActionID) bool {
	help := id == kit.ActionHelp || id == kit.ActionHelpF9
	if !help && id != kit.ActionActions && id != kit.ActionActionsF4 {
		return false
	}
	is := func(o overlay) bool {
		if help {
			_, ok := o.(helpOverlay)
			return ok
		}
		_, ok := o.(actionsOverlay)
		return ok
	}
	if i := slices.IndexFunc(s.above, is); i >= 0 {
		s.above = s.above[:i]
		return true
	}
	if is(s.window()) {
		s.above, s.over = nil, nil
		return true
	}
	var laid overlay
	var err error
	if help {
		laid, err = s.newHelp(o.screen(), string(s.activeKind()))
	} else {
		laid, err = s.newWindowActions(o)
	}
	if err != nil {
		s.Notify(kit.MessageError, err.Error())
		return true
	}
	s.above = append(s.above, laid)
	return true
}

// drop takes o off the screen.
func (s *Shell) drop(o overlay) {
	if i := slices.Index(s.above, o); i >= 0 {
		s.above = s.above[:i]
	} else if s.over == o {
		s.over = nil
	}
}

// newWindowActions lists what the keys of the window o do.
func (s *Shell) newWindowActions(o overlay) (overlay, error) {
	keys := o.table()
	first := map[kit.ActionID]kit.ActionID{}
	for _, a := range keys.Actions() {
		first[a.ID] = cmp.Or(a.SecondWayOf, a.ID)
	}
	var rows []kit.ActionOverviewRow
	for _, h := range o.Hints() {
		id := first[h.Action]
		if id != "" && !slices.ContainsFunc(rows, func(r kit.ActionOverviewRow) bool { return r.Action == id }) {
			row := kit.ActionOverviewRow{Action: id, Name: h.Label}
			if id == kit.ActionSave {
				row.Explain = textExplainTake
			}
			rows = append(rows, row)
		}
	}
	v, err := kit.NewActionOverview(kit.ActionOverviewSpec{Screen: rows, CloseOutside: true, Keys: overviewKeys(kit.ActionActions)}, keys, s.text)
	return actionsOverlay{ActionOverview: v, s: s, keys: keys, over: o}, err
}

func overviewKeys(close kit.ActionID) kit.ActionOverviewKeys {
	return kit.ActionOverviewKeys{Up: ActUp, Down: ActDown, PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast,
		Enter: ActEnter, Search: kit.ActionSearch, Back: kit.ActionBack, Overview: close}
}
