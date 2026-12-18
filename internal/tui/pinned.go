package tui

import (
	"cmp"
	"context"
	"path"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Pinning says whether a tab can be pinned, so that it opens with every start.
type Pinning uint8

const (
	PinNever Pinning = iota
	// PinPlace is for a tab that shows a folder in some way.
	PinPlace
	// PinFile is for a tab that shows a single file. A start with the path of that file shows it.
	PinFile
)

// parked is a pinned tab nobody has looked at since the start. It reaches neither a file nor a host: the real tab takes
// its place once it is the active one.
type parked struct{ at Target }

func (p *parked) Info() Info                       { return Info{Target: p.at, Title: path.Base(p.at.Path)} }
func (p *parked) Update(tea.Msg) tea.Cmd           { return nil }
func (p *parked) Draw(Room) (string, []kit.Target) { return "", nil }
func (p *parked) Input() kit.InputFocus            { return kit.InputNavigation }
func (p *parked) Hints() []kit.Hint                { return nil }
func (p *parked) Close()                           {}

// wake opens the active tab where it is parked.
func (s *Shell) wake() tea.Cmd {
	if s.page.tab != nil {
		return nil
	}
	return s.unpark(s.index(s.active))
}

func (s *Shell) unpark(i int) tea.Cmd {
	if i < 0 {
		return nil
	}
	p, ok := s.tabs[i].tab.(*parked)
	if !ok {
		return nil
	}
	tab, cmd := s.kinds[p.at.Kind].Open(p.at)
	s.tabs[i].tab = tab
	return s.For(tab, cmd)
}

// isPinned reports whether t is pinned in this window.
func (t openTab) isPinned() bool { return t.pin != store.Tab{} }

// pinned is how many tabs are pinned. They are the first ones.
func (s *Shell) pinned() int {
	if i := slices.IndexFunc(s.tabs, func(t openTab) bool { return !t.isPinned() }); i >= 0 {
		return i
	}
	return len(s.tabs)
}

// fullPath is the absolute form of name. Where nobody knows the home yet, a path below it begins with "~".
func fullPath(home, name string) string { return fsys.ExpandHome(cmp.Or(home, "~"), name) }

// homeOf asks for the home directory of the user on host, "" where it stays unknown. It connects to the host.
func (s *Shell) homeOf(host string) string {
	if s.home == nil {
		return ""
	}
	home, _ := s.home(fsys.Quiet(context.Background()), host)
	return home
}

// openStart opens the pinned tabs and behind them the start, which is the active one. A start that is pinned opens
// only once.
func (s *Shell) openStart() tea.Cmd {
	// Who reads the settings at the start says which file cannot be read.
	kept, _, _ := s.opts.Store.Tabs.Load()
	if len(kept.Tabs) == 0 {
		return s.Open(s.opts.Start, InNewTab)
	}
	home := s.homeOf("")
	for _, pin := range kept.Tabs {
		at := Target{Kind: Kind(pin.Kind), Host: pin.Host, Path: fullPath("", pin.Path)}
		if at.Host == "" {
			at.Path = fullPath(home, pin.Path)
		}
		if s.kinds[at.Kind].Pin == PinNever {
			s.Notify(kit.MessageWarning, s.text.Lookup(textNoKind, pin.Kind))
			continue
		}
		if s.showing(at) < 0 {
			s.add(&parked{at}, len(s.tabs), pin)
		}
	}
	start := s.opts.Start
	if start.Host != "" {
		home = ""
	}
	if i := s.startAt(start, home); i >= 0 {
		s.active = s.tabs[i].id
		return s.wake()
	}
	cmd := s.Open(start, InNewTab)
	if start.Host == "" || !slices.ContainsFunc(s.tabs, func(t openTab) bool { return t.isPinned() && t.tab.Info().Target.Host == start.Host }) {
		return cmd
	}
	// Only the host knows whether an absolute path and one below the home are the same.
	first := s.Active()
	return tea.Batch(cmd, s.Background(func() { home = s.homeOf(start.Host) }, func() tea.Cmd {
		i, old := s.startAt(start, home), slices.IndexFunc(s.tabs, func(t openTab) bool { return t.tab == first })
		if i < 0 || old < 0 || s.tabs[old].isPinned() {
			return nil
		}
		if s.active == s.tabs[old].id {
			s.active = s.tabs[i].id
		}
		s.remove(old)
		return nil
	}))
}

// startAt is the index of the pinned tab for start, or -1.
func (s *Shell) startAt(start Target, home string) int {
	return slices.IndexFunc(s.tabs, func(t openTab) bool {
		at := t.tab.Info().Target
		if !t.isPinned() || at.Host != start.Host || fullPath(home, at.Path) != fullPath(home, start.Path) {
			return false
		}
		return at.Kind == cmp.Or(start.Kind, s.start) || start.Kind == "" && s.kinds[at.Kind].Pin == PinFile
	})
}

func (s *Shell) pinLabel(t Tab) kit.TextID {
	if i := s.indexOf(t); i >= 0 && s.tabs[i].isPinned() {
		return textKeyUnpin
	}
	return textKeyPin
}

func (s *Shell) needsPinnable(t Tab) kit.TextID {
	if s.pinLabel(t) == textKeyPin && s.kinds[t.Info().Target.Kind].Pin == PinNever {
		return textNoPin
	}
	return ""
}

// togglePin pins t, or unpins it.
func (s *Shell) togglePin(t Tab) tea.Cmd {
	i := s.indexOf(t)
	if i < 0 {
		return nil
	}
	if s.tabs[i].isPinned() {
		s.unpin(i)
		return nil
	}
	at, home := t.Info().Target, ""
	// Without a connection the path stays as it is, since pinning is no reason to log in.
	known := at.Host == "" || s.hosts == nil || s.hosts.Connected(at.Host)
	return s.Background(func() {
		if known {
			home = s.homeOf(at.Host)
		}
	}, func() tea.Cmd { s.pin(t, at, home); return nil })
}

// pin keeps the place at and moves t behind the other pinned tabs.
func (s *Shell) pin(t Tab, at Target, home string) {
	full := fullPath(home, at.Path)
	pin := store.Tab{Location: store.Location{Host: at.Host, Path: fsys.ShortenHome(home, full)}, Kind: string(at.Kind)}
	if !s.keepPins(func(all []store.Tab) []store.Tab {
		if i := slices.IndexFunc(all, func(one store.Tab) bool {
			return one.Host == pin.Host && one.Kind == pin.Kind && fullPath(home, one.Path) == full
		}); i >= 0 {
			pin = all[i]
			return all
		}
		return append(all, pin)
	}) {
		return
	}
	i := s.indexOf(t)
	if i < 0 || s.tabs[i].isPinned() {
		return
	}
	if slices.ContainsFunc(s.tabs, func(one openTab) bool { return one.pin == pin }) {
		s.Notify(kit.MessageWarning, s.text.Lookup(textPinnedAlready))
		return
	}
	tab := s.tabs[i]
	tab.pin = pin
	s.tabs = slices.Insert(slices.Delete(s.tabs, i, i+1), s.pinned(), tab)
	s.Notify(kit.MessageResult, s.text.Lookup(textPinned, kit.Escape(t.Info().Title)))
}

func (s *Shell) unpin(i int) {
	tab := s.tabs[i]
	if !s.keepPins(func(all []store.Tab) []store.Tab {
		return slices.DeleteFunc(all, func(one store.Tab) bool { return one == tab.pin })
	}) {
		return
	}
	tab.pin = store.Tab{}
	s.tabs = slices.Delete(s.tabs, i, i+1)
	s.tabs = slices.Insert(s.tabs, s.pinned(), tab)
	s.Notify(kit.MessageResult, s.text.Lookup(textUnpinned, kit.Escape(tab.tab.Info().Title)))
}

// move puts the tab at index i to index to. Pinned tabs stay left of the others and keep their order for the next start.
func (s *Shell) move(i, to int) {
	tab, n := s.tabs[i], s.pinned()
	if tab.isPinned() {
		to = min(to, n-1)
	} else {
		to = max(to, n)
	}
	if to == i {
		s.Notify(kit.MessageStatus, s.text.Lookup(textPinnedFirst))
		return
	}
	passed := s.tabs[to].pin
	s.tabs = slices.Insert(slices.Delete(s.tabs, i, i+1), to, tab)
	if !tab.isPinned() {
		return
	}
	s.keepPins(func(all []store.Tab) []store.Tab {
		// Another qfiles may have changed the list meanwhile, so only these two change sides.
		from := slices.Index(all, tab.pin)
		if from < 0 || !slices.Contains(all, passed) {
			return all
		}
		all = slices.Delete(all, from, from+1)
		at := slices.Index(all, passed)
		if to > i {
			at++
		}
		return slices.Insert(all, at, tab.pin)
	})
}

// keepPins changes the list of pinned tabs as it is now on this device, and reports whether that worked.
func (s *Shell) keepPins(change func([]store.Tab) []store.Tab) bool {
	err := s.opts.Store.Tabs.Update(func(all *store.Tabs) error { all.Tabs = change(all.Tabs); return nil })
	if err != nil {
		s.Notify(kit.MessageError, err.Error())
	}
	return err == nil
}
