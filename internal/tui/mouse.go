package tui

import (
	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// glide moves the highlight under the pointer. It reports whether msg was only that, which nothing else reads and no
// drawing has to follow.
func (s *Shell) glide(msg tea.Msg) bool {
	event, ok := msg.(tea.MouseMsg)
	if !ok {
		return false
	}
	bare, changed := s.hover.Move(s.mouse, event)
	if bare && changed {
		s.view = s.hover.Draw(s.styles, s.screen, s.mouse)
	}
	return bare
}

// mouseEvent reads the selection of text first: it holds a press back until the release shows whether it was a
// click or a drag.
func (s *Shell) mouseEvent(msg tea.MouseMsg) tea.Cmd {
	if p, ok := s.Active().(Pointer); ok && s.top() == nil && p.Point(s.mouse, msg) {
		s.sel.Clear()
		return nil
	}
	if text, copied := s.sel.Mouse(s.mouse, msg); copied {
		return s.Copy(text)
	}
	if _, ok := msg.(tea.MouseClickMsg); ok && s.sel.Holds() {
		return nil
	}
	if click, ok := s.sel.Replay(); ok {
		msg = click
	}
	o := s.top()
	if o == nil && s.page.tab == nil {
		if req := s.docs.Drag(s.mouse, msg); req.Kind != kit.DocTabNone {
			return s.tabRequest(req)
		}
	}
	return s.act(o, s.mouse.Handle(msg), msg)
}

// act does what the mouse asked for, with o on top or nil.
func (s *Shell) act(o overlay, r kit.MouseResult, msg tea.MouseMsg) tea.Cmd {
	if _, ok := msg.(tea.MouseClickMsg); ok && r.Item != kit.ItemToast {
		if cmd, ok := s.foldAway(o, r); ok {
			return cmd
		}
	}
	if r.Menu {
		if o != nil {
			return o.click(r)
		}
		return s.openEntryMenu(r)
	}
	if !r.Handled {
		return nil
	}
	if _, wheel := msg.(tea.MouseWheelMsg); wheel {
		return s.wheel(o, r)
	}
	switch {
	case r.Item == kit.ItemToast:
		if _, ok := msg.(tea.MouseClickMsg); ok {
			s.message = nil
		}
		return nil
	case o != nil:
		return s.clickOver(o, r)
	}
	return s.click(r)
}

// foldAway hands a click to the form whose list of values is open, and reports whether there is one.
func (s *Shell) foldAway(o overlay, r kit.MouseResult) (tea.Cmd, bool) {
	if !r.Handled && !r.Missed {
		return nil, false
	}
	if o != nil {
		if u, ok := o.(Unfolder); ok && u.Unfolded() {
			return o.click(r), true
		}
	} else if u, ok := s.Active().(Unfolder); ok && u.Unfolded() {
		return s.toTab(r), true
	}
	return nil, false
}

// clickOver hands a click to the window o, after the keys every window has.
func (s *Shell) clickOver(o overlay, r kit.MouseResult) tea.Cmd {
	if r.Item == "" && s.lay(o, r.Action) {
		return nil
	}
	return o.click(r)
}

func (s *Shell) wheel(o overlay, r kit.MouseResult) tea.Cmd {
	switch {
	case o != nil:
		o.Wheel(r.WheelSteps)
		return nil
	case r.Zone == kit.ZoneDocTabs:
		return s.tabRequest(s.docs.Wheel(r.WheelSteps))
	case r.Zone == kit.ZoneTabs:
		return nil
	}
	return s.toTab(r)
}

// click runs what the mouse hit exactly as its key would.
func (s *Shell) click(r kit.MouseResult) tea.Cmd {
	// The parts of the kit name their targets alike, so only the zone tells the line of the tabs from a tab.
	if r.Zone == kit.ZoneDocTabs {
		if req, ok := s.docs.Click(r); ok {
			if s.docs.ChoiceOpen() {
				return s.show(tabsOverlay{s.docs, s}, nil)
			}
			return s.tabRequest(req)
		}
	}
	if s.nav.OpenClick(s.navigation(), r) {
		return s.show(menuOverlay{s.nav, s}, nil)
	}
	if r.Area != "" {
		return s.visitArea(r.Area)
	}
	if r.Action == ActBranch && r.Item == "" {
		return s.openBranch()
	}
	if r.Action != "" && r.Item == "" {
		return s.run(r.Action)
	}
	return s.toTab(r)
}
