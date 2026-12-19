package tui

import (
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// openTab is a tab with its ID in the tab line.
type openTab struct {
	id  kit.DocTabID
	tab Tab
	// pin is the entry of a pinned tab as the file holds it, else empty. The tab may show another place by now.
	pin store.Tab
	// branch is what git says about asked. stale says that it may have changed since.
	branch Branch
	asked  fsys.Location
	stale  bool
}

// Active is what the person looks at: the page of an area or the active tab, nil while none is open.
func (s *Shell) Active() Tab {
	if s.page.tab != nil {
		return s.page.tab
	}
	if i := s.index(s.active); i >= 0 {
		return s.tabs[i].tab
	}
	return nil
}

func (s *Shell) activeKind() Kind {
	if t := s.Active(); t != nil {
		return t.Info().Target.Kind
	}
	return noTab
}

// open are all tabs and the page.
func (s *Shell) open() []Tab {
	out := make([]Tab, 0, len(s.tabs)+1)
	for _, t := range s.tabs {
		out = append(out, t.tab)
	}
	if s.page.tab != nil {
		out = append(out, s.page.tab)
	}
	return out
}

func (s *Shell) index(id kit.DocTabID) int {
	return slices.IndexFunc(s.tabs, func(t openTab) bool { return t.id == id })
}

func (s *Shell) indexOf(tab Tab) int {
	return slices.IndexFunc(s.tabs, func(t openTab) bool { return t.tab == tab })
}

// Open shows t in the active tab or in a new one. Every list opens its entries with it. It asks before it
// replaces a tab with unsaved changes or leaves a page with some.
func (s *Shell) Open(t Target, where Where) tea.Cmd {
	if outside := s.kinds[t.Kind].Outside; outside != nil && s.Find(t) == nil {
		if cmd, ok := outside(t); ok {
			return cmd
		}
	}
	return s.OpenTab(t, where)
}

// OpenTab is Open for a target that has to show in a tab.
func (s *Shell) OpenTab(t Target, where Where) tea.Cmd {
	if t.Kind == "" {
		t.Kind = s.start
	}
	spec, ok := s.kinds[t.Kind]
	if !ok {
		s.Notify(kit.MessageError, s.text.Lookup(textNoKind, string(t.Kind)))
		return nil
	}
	if spec.Page != nil {
		return s.visit(t.Kind)
	}
	if spec.Single {
		if i := s.showing(t); i >= 0 {
			s.active = s.tabs[i].id
			return tea.Batch(s.unpark(i), s.visit(""))
		}
	}
	// A page is no tab the target could take the place of.
	if where == InNewTab || s.page.tab != nil || s.Active() == nil {
		return tea.Batch(s.place(spec, t, s.index(s.active)+1, store.Tab{}), s.visit(""))
	}
	if g, ok := s.Active().(Goer); ok && s.activeKind() == t.Kind {
		return s.For(s.Active(), g.Go(t))
	}
	old := s.active
	return s.leave(old, func() tea.Cmd {
		i := s.index(old)
		if i < 0 {
			return s.place(spec, t, len(s.tabs), store.Tab{})
		}
		pin := s.tabs[i].pin
		s.remove(i)
		return s.place(spec, t, i, pin)
	})
}

// showing is the index of the first tab for t, or -1.
func (s *Shell) showing(t Target) int {
	return slices.IndexFunc(s.tabs, func(o openTab) bool { return o.tab.Info().Target == t })
}

// Find is the first tab that shows t, nil without one.
func (s *Shell) Find(t Target) Tab {
	if i := s.showing(t); i >= 0 {
		return s.tabs[i].tab
	}
	return nil
}

// Swap closes old, which holds nothing unsaved, and shows t at its place, or where t has a tab already. It returns that
// tab, or nil without a change where no area brings the kind. Another tab that is active stays so.
func (s *Shell) Swap(old Tab, t Target) (Tab, tea.Cmd) {
	at := s.indexOf(old)
	spec, known := s.kinds[t.Kind]
	if at < 0 || !known {
		return nil, nil
	}
	gone, active := s.tabs[at].id, s.active
	var cmd tea.Cmd
	there := s.showing(t)
	if there < 0 {
		there = at + 1
		cmd = s.place(spec, t, there, s.tabs[at].pin)
	} else {
		cmd = s.unpark(there)
		if pin := s.tabs[at].pin; s.tabs[at].isPinned() && !s.tabs[there].isPinned() {
			s.tabs[at], s.tabs[there], at, there = s.tabs[there], s.tabs[at], there, at
			s.tabs[there].pin, s.tabs[at].pin = pin, store.Tab{}
		}
	}
	shown := s.tabs[there]
	s.active = active
	if active == gone {
		s.active = shown.id
	}
	s.remove(at)
	return shown.tab, cmd
}

// Settle is for a tab that has learned the full path of its target, at. Where another tab shows that already, t gives way
// to it, and gone is true.
func (s *Shell) Settle(t Tab, at Target) (cmd tea.Cmd, gone bool) {
	if there := s.Find(at); there == nil || there == t {
		return nil, false
	}
	_, cmd = s.Swap(t, at)
	return cmd, true
}

// place opens t as the tab at index at, behind the pinned ones where pin is empty, and makes it active.
func (s *Shell) place(spec KindSpec, t Target, at int, pin store.Tab) tea.Cmd {
	tab, cmd := spec.Open(t)
	if pin == (store.Tab{}) {
		at = max(at, s.pinned())
	}
	s.active = s.add(tab, at, pin)
	return s.For(tab, cmd)
}

func (s *Shell) add(tab Tab, at int, pin store.Tab) kit.DocTabID {
	s.lastID++
	id := kit.DocTabID(strconv.Itoa(s.lastID))
	s.tabs = slices.Insert(s.tabs, at, openTab{id: id, tab: tab, pin: pin})
	return id
}

func (s *Shell) remove(i int) {
	tab := s.tabs[i].tab
	s.tabs = slices.Delete(s.tabs, i, i+1)
	tab.Close()
}

// leave runs then at once, or after a yes where the tab id has unsaved changes.
func (s *Shell) leave(id kit.DocTabID, then func() tea.Cmd) tea.Cmd {
	i := s.index(id)
	if i < 0 {
		return nil
	}
	info := s.tabs[i].tab.Info()
	if !info.Changed {
		return then()
	}
	s.active = id
	return s.discard(info.Title, then)
}

// discard asks whether the unsaved changes in title may go.
func (s *Shell) discard(title string, then func() tea.Cmd) tea.Cmd {
	return s.Confirm(Prompt{
		Screen: "leave", Title: kit.TextLeaveTitle, Question: s.text.Lookup(textLeaveTab, title),
		Consequence: s.text.Lookup(kit.TextLeaveConsequence), Yes: kit.TextKeyDiscard, Danger: true,
	}, then)
}

// newTab opens the marked entry, else the place of the active tab once more, else the start.
func (s *Shell) newTab() tea.Cmd {
	t := s.opts.Start
	if tab := s.Active(); tab != nil {
		t = tab.Info().Target
		if s.kinds[t.Kind].Single {
			t = s.opts.Start
		}
		if sel, ok := tab.(Selector); ok {
			if marked, ok := sel.Selected(); ok {
				t = marked
			}
		}
	}
	return s.Open(t, InNewTab)
}

// tabRequest does what the tab line asked for.
func (s *Shell) tabRequest(req kit.DocTabRequest) tea.Cmd {
	i := s.index(req.ID)
	if i < 0 {
		return nil
	}
	switch req.Kind {
	case kit.DocTabOpen:
		s.active = req.ID
	case kit.DocTabMove:
		s.move(i, req.To)
	case kit.DocTabClose:
		back := s.active
		return s.leave(req.ID, func() tea.Cmd {
			i := s.index(req.ID)
			if i < 0 {
				return nil
			}
			s.active = back
			s.syncTabs()
			s.active = s.docs.After(req.ID)
			s.remove(i)
			return nil
		})
	}
	return nil
}

// quitStaying is requestQuit that leaves the calling shell where it is.
func (s *Shell) quitStaying() tea.Cmd {
	cmd := s.requestQuit()
	s.staying = true
	return cmd
}

// LastFolder is the local folder the calling shell should go to after the end, or "".
func (m Model) LastFolder() string {
	if m.s.staying {
		return ""
	}
	return fsys.Native("", m.s.lastFolder)
}

// requestQuit ends qfiles, after one question for all tabs with unsaved changes and all work that still runs.
func (s *Shell) requestQuit() tea.Cmd {
	s.staying = false
	var changed, works []string
	for _, t := range s.open() {
		if info := t.Info(); info.Changed {
			changed = append(changed, info.Title+" ("+s.HostName(info.Target.Host)+")")
		}
	}
	for _, work := range s.works {
		if work != nil {
			works = append(works, work()...)
		}
	}
	if len(changed)+len(works) == 0 {
		s.left = true
		return tea.Quit
	}
	if s.quitting {
		return nil
	}
	p := Prompt{Screen: "quit", Title: kit.TextLeaveTitle, Details: append(changed, works...), Danger: true, urgent: true}
	switch {
	case len(works) == 0:
		p.Question, p.Consequence, p.Yes = s.text.Lookup(textLeaveAll), s.text.Lookup(kit.TextLeaveConsequence), textQuitDiscard
	case len(changed) == 0:
		p.Question, p.Consequence, p.Yes = s.text.Lookup(textLeaveWork), s.text.Lookup(textWorkStops), textQuitStop
	default:
		p.Question = s.text.Lookup(textLeaveAll) + " " + s.text.Lookup(textLeaveWork)
		p.Consequence, p.Yes = s.text.Lookup(kit.TextLeaveConsequence)+" "+s.text.Lookup(textWorkStops), textQuitDiscard
	}
	s.quitting = true
	s.ask(p, func(a answer) tea.Cmd {
		s.quitting = false
		if a.ok {
			s.left = true
			return tea.Quit
		}
		return nil
	})
	return nil
}

// syncTabs hands the tabs to the tab line.
func (s *Shell) syncTabs() {
	docs := make([]kit.DocTab, len(s.tabs))
	for i, t := range s.tabs {
		info := t.tab.Info()
		title := info.Title
		if t.isPinned() {
			title = s.styles.Glyph(kit.GlyphCategory) + " " + title
		}
		docs[i] = kit.DocTab{ID: t.id, Title: title, Path: folders(info.Target.Path), Origin: info.Target.Host,
			Icon: s.glyph(s.kinds[info.Target.Kind].Icon), Changed: info.Changed}
	}
	if err := s.docs.Set(docs, s.active); err != nil {
		s.Notify(kit.MessageError, err.Error())
	}
}

// folders are the names of the folders above path.
func folders(path string) []string {
	names := strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
	return names[:max(len(names)-1, 0)]
}
