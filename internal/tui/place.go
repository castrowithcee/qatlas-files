package tui

import (
	"context"
	"path"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// ActBranch is a click on the branch beside a place. It has no key.
const ActBranch kit.ActionID = "branch"

// minPlace are the cells a place keeps beside a note and the branch. Below that the branch goes.
const minPlace = 10

// Branch is what git says about a place.
type Branch struct {
	// Name is the branch, or the short commit where none is checked out. It is empty outside of every repository.
	Name string
	// Failed says that git cannot tell the state of the repository there.
	Failed bool
}

// Repos knows the repositories of git.
type Repos interface {
	// Branch runs outside the event loop.
	Branch(ctx context.Context, at fsys.Location) Branch
	// Open shows the project around at.
	Open(at fsys.Location) tea.Cmd
}

// drawTab draws t with its place in the first line. A tab without Info.Place draws that line itself.
func (s *Shell) drawTab(t openTab, width, height int) (string, []kit.Target) {
	if t.tab.Info().Place == "" {
		return t.tab.Draw(Room{Styles: s.styles, Width: width, Height: height})
	}
	view, inner := t.tab.Draw(Room{Styles: s.styles, Width: width, Height: max(height-1, 1)})
	info := t.tab.Info()
	branch := t.branch
	if info.Branch != nil {
		branch = *info.Branch
	}
	title := " " + s.styles.Render(kit.StyleTitle, kit.Escape(s.HostName(info.Target.Host)+" "+fsys.Native(info.Target.Host, info.Place)))
	line, targets := s.PlaceLine(s.styles, title, nil, info.Note, branch, width)
	return line + "\n" + view, append(targets, kit.OffsetTargets(inner, 0, 1)...)
}

// PlaceLine is the first line of a tab: the place, which is already styled, and at the right a plain note and the
// branch. Where the width runs short, the place loses its beginning, since its end says most.
func (s *Shell) PlaceLine(styles kit.Styles, place string, targets []kit.Target, note string, b Branch, width int) (string, []kit.Target) {
	used := ansi.StringWidth(strings.TrimRight(ansi.Strip(place), " "))
	text, style := "", kit.StyleHint
	switch {
	case b.Name != "":
		text = "git: " + kit.Escape(b.Name)
		if used+ansi.StringWidth(text)+2 > width {
			text = styles.Truncate(text, max(width/2, 1))
		}
	case b.Failed:
		text, style = s.Text().Lookup(textNoGit), kit.StyleWarn
	}
	right := ansi.StringWidth(text)
	if note = kit.Escape(note); note != "" {
		if right > 0 {
			note += "  "
		}
		if right > 0 && width-ansi.StringWidth(note)-right-2 < min(used, minPlace) {
			text, right = "", 0
			note = strings.TrimRight(note, " ")
		}
		note = styles.Truncate(note, max(width-right-2-min(used, minPlace), 0))
		right += ansi.StringWidth(note)
	}
	room := width
	if right > 0 {
		room = max(width-right-2, 0)
	}
	if cut := used - room; cut > 0 {
		mark := styles.Glyph(kit.GlyphEllipsis)
		place = ansi.TruncateLeft(place, cut+ansi.StringWidth(mark), mark)
		targets = shiftLeft(targets, cut)
	}
	place = kit.Pad(kit.Clip(place, room), width-right)
	if right == 0 {
		return place, targets
	}
	out := targets
	if b.Name != "" && text != "" {
		w := ansi.StringWidth(text)
		out = append(out, kit.Target{Rect: kit.Rect{X: width - w, Width: w, Height: 1}, Action: ActBranch})
	}
	return place + styles.Render(kit.StyleHint, note) + styles.Render(style, text), out
}

// shiftLeft moves targets n cells to the left and drops what leaves the line.
func shiftLeft(targets []kit.Target, n int) []kit.Target {
	var out []kit.Target
	for _, t := range targets {
		end := t.Rect.X + t.Rect.Width - n
		if t.Rect.X = max(t.Rect.X-n, 0); end > t.Rect.X {
			t.Rect.Width = end - t.Rect.X
			out = append(out, t)
		}
	}
	return out
}

// seekBranch asks for the branch at the place of the active tab, once for every place. It waits for a connection
// instead of opening one.
func (s *Shell) seekBranch() tea.Cmd {
	i := s.index(s.active)
	if i < 0 || s.repos == nil || s.page.tab != nil {
		return nil
	}
	t := &s.tabs[i]
	info := t.tab.Info()
	at := fsys.Location{Host: info.Target.Host, Path: info.Place}
	switch {
	case info.Branch != nil, !path.IsAbs(at.Path), at == t.asked && !t.stale:
		return nil
	case at.Host != "" && s.hosts != nil && !s.hosts.Connected(at.Host):
		return nil
	case at != t.asked:
		t.branch = Branch{}
	}
	t.asked, t.stale = at, false
	tab := t.tab
	var found Branch
	return s.Background(func() { found = s.repos.Branch(fsys.Quiet(fsys.OwnRights(context.Background())), at) }, func() tea.Cmd {
		for i := range s.tabs {
			if s.tabs[i].tab == tab && s.tabs[i].asked == at {
				s.tabs[i].branch = found
			}
		}
		return nil
	})
}

// staleBranches makes the tabs on the hosts for which changed returns true ask for their branch again.
func (s *Shell) staleBranches(changed func(host string) bool) {
	for i := range s.tabs {
		s.tabs[i].stale = s.tabs[i].stale || changed(s.tabs[i].asked.Host)
	}
}

// openBranch shows the project around the place of the active tab.
func (s *Shell) openBranch() tea.Cmd {
	t := s.Active()
	if t == nil || s.repos == nil {
		return nil
	}
	info := t.Info()
	return s.repos.Open(fsys.Location{Host: info.Target.Host, Path: info.Place})
}
