package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Page makes a kind an area of the navigation. Such a kind has one page at a time instead of tabs: it opens as the
// person goes there, with the host of the active tab as its target, and closes as they leave.
type Page struct {
	// Key is the letter that chooses the area in the menu, after its English name.
	Key string
	// Command and Aliases open the page from the command search, where Explain says what it shows.
	Command string
	Aliases []string
	Explain kit.TextID
}

// Backer is a page with something to leave before the person goes back where they came from, such as a search.
type Backer interface {
	// Back leaves the innermost thing and reports whether there was one.
	Back() bool
}

const (
	// actFiles goes to the area with the tabs. A page is opened by the action named like its kind.
	actFiles kit.ActionID = "files"
	// noTab is the kind in force while no tab is open.
	noTab Kind = "files"
	// tabLine is the page of the key table for the line of the tabs and its list.
	tabLine Kind = "tabs"
)

// openPage is the page that shows, or nothing while the tabs do.
type openPage struct {
	kind Kind
	tab  Tab
}

// tabKinds are the kinds that open as tabs, with the line of the tabs.
func (s *Shell) tabKinds() []string {
	out := []string{string(tabLine)}
	for kind, spec := range s.kinds {
		if spec.Page == nil {
			out = append(out, string(kind))
		}
	}
	slices.Sort(out)
	return out
}

// navActions open the areas of the navigation.
func (s *Shell) navActions() []Action {
	menu := Standard(kit.ActionMenu)
	out := []Action{
		{Action: menu, Command: "menu", Does: kit.CommandGo, Run: func(Tab) tea.Cmd { return s.openMenu() }},
		{Action: kit.Action{ID: actFiles, Help: textFiles, Explain: textExplainFiles}, Command: "files", Does: kit.CommandGo,
			Run: func(Tab) tea.Cmd { return s.visit("") }},
	}
	for _, kind := range s.pages {
		spec := s.kinds[kind]
		out = append(out, Action{Action: kit.Action{ID: kit.ActionID(kind), Help: spec.Name, Explain: spec.Page.Explain},
			Command: spec.Page.Command, Aliases: spec.Page.Aliases, Does: kit.CommandGo, Run: func(Tab) tea.Cmd { return s.visit(kind) }})
	}
	return out
}

// navigation is the part of the frame with the areas.
func (s *Shell) navigation() kit.FrameSpec {
	spec := kit.FrameSpec{Areas: []kit.Area{{ID: kit.AreaID(actFiles), Title: textFiles, Key: "f", IconName: filesIcon}}, ActiveArea: kit.AreaID(actFiles)}
	for _, kind := range s.pages {
		spec.Areas = append(spec.Areas, kit.Area{ID: kit.AreaID(kind), Title: s.kinds[kind].Name, IconName: s.kinds[kind].Icon, Key: s.kinds[kind].Page.Key})
	}
	if s.page.tab != nil {
		spec.ActiveArea = kit.AreaID(s.page.kind)
	}
	return spec
}

// visitArea goes to the area a click or the menu named.
func (s *Shell) visitArea(id kit.AreaID) tea.Cmd {
	if id == kit.AreaID(actFiles) {
		return s.visit("")
	}
	return s.visit(Kind(id))
}

// visit shows the page of kind, or the tabs for "".
func (s *Shell) visit(kind Kind) tea.Cmd {
	from := s.page.kind
	if kind == from {
		return nil
	}
	return s.leavePage(func() tea.Cmd {
		if kind == "" {
			s.trail = nil
			return nil
		}
		s.trail = append(slices.DeleteFunc(s.trail, func(k Kind) bool { return k == kind }), from)
		return s.showPage(kind)
	})
}

// back leaves the innermost thing on the page, or goes where the person came from.
func (s *Shell) back() tea.Cmd {
	if b, ok := s.page.tab.(Backer); ok && b.Back() {
		return nil
	}
	return s.leavePage(func() tea.Cmd {
		last := len(s.trail) - 1
		to := s.trail[last]
		s.trail = s.trail[:last]
		if to == "" {
			return nil
		}
		return s.showPage(to)
	})
}

func (s *Shell) showPage(kind Kind) tea.Cmd {
	at := Target{Kind: kind}
	if i := s.index(s.active); i >= 0 {
		at.Host = s.tabs[i].tab.Info().Target.Host
	}
	tab, cmd := s.kinds[kind].Open(at)
	s.page = openPage{kind, tab}
	return s.For(tab, cmd)
}

// leavePage closes the page and runs then, after a yes where the page has unsaved changes.
func (s *Shell) leavePage(then func() tea.Cmd) tea.Cmd {
	left := s.page.tab
	if left == nil {
		return then()
	}
	leave := func() tea.Cmd {
		if s.page.tab != left {
			return nil
		}
		s.page = openPage{}
		left.Close()
		return then()
	}
	if info := left.Info(); info.Changed {
		return s.discard(info.Title, leave)
	}
	return leave()
}

// menuOverlay is the menu of the areas.
type menuOverlay struct {
	*kit.PathNav
	s *Shell
}

func (s *Shell) openMenu() tea.Cmd {
	s.nav.OpenAreas(s.navigation())
	return s.show(menuOverlay{s.nav, s}, nil)
}

func (o menuOverlay) key(msg tea.KeyPressMsg) tea.Cmd {
	if o.s.keys.Is(msg, kit.ActionMenu, kit.InputNavigation) {
		o.Close()
	}
	choice, _ := o.Update(msg)
	return o.take(choice)
}
func (o menuOverlay) click(r kit.MouseResult) tea.Cmd {
	choice, _ := o.Click(r)
	return o.take(choice)
}
func (o menuOverlay) screen() string        { return "menu" }
func (o menuOverlay) table() *kit.Keymap    { return o.s.keys }
func (o menuOverlay) paste(string) tea.Cmd  { return nil }
func (o menuOverlay) Input() kit.InputFocus { return kit.InputNavigation }
func (o menuOverlay) take(choice kit.PathChoice) tea.Cmd {
	if !o.Open() {
		o.s.over = nil
	}
	if choice.Area == "" {
		return nil
	}
	return o.s.visitArea(choice.Area)
}
