package tui_test

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// placed is a tab with a place for the frame to name.
type placed struct{ note }

func (p *placed) Info() tui.Info {
	info := p.note.Info()
	info.Place, info.Note = p.target.Path, "line 7"
	if p.typed != "" {
		info.Note = p.typed
	}
	return info
}

func (p *placed) Draw(tui.Room) (string, []kit.Target) {
	return "body", []kit.Target{{Rect: kit.Rect{Width: 4, Height: 1}, Zone: kit.ZoneRows, Item: "row"}}
}

// repos answers for the tests and says what it was asked.
type repos struct {
	branch        tui.Branch
	asked, opened []fsys.Location
}

func (r *repos) Branch(_ context.Context, at fsys.Location) tui.Branch {
	r.asked = append(r.asked, at)
	return r.branch
}

func (r *repos) Open(at fsys.Location) tea.Cmd { r.opened = append(r.opened, at); return nil }

// hosts knows one host that comes and goes.
type hosts struct{ connected bool }

func (h *hosts) Mark(host string) (kit.StatusMark, bool) {
	return kit.StatusMark{Kind: kit.StatusWarn, Text: "gone"}, host != "" && !h.connected
}
func (h *hosts) Connected(host string) bool { return host == "" || h.connected }
func (h *hosts) Explain(error) string       { return "" }

func startPlaced(t *testing.T, width int, at tui.Target, r *repos, h *hosts) (*tuitest.Screen, *placed, *tui.Shell) {
	t.Helper()
	var shell *tui.Shell
	var tab *placed
	area := func(s *tui.Shell) tui.Area {
		shell = s
		return tui.Area{Hosts: h, Repos: r, Kinds: []tui.KindSpec{{Kind: "placed", Icon: icons.Diamond, Open: func(at tui.Target) (tui.Tab, tea.Cmd) {
			tab = &placed{note{target: at}}
			return tab, nil
		}}}, Actions: []tui.Action{{Action: tui.Standard(kit.ActionReload, "placed"), Command: "reload", Does: kit.CommandDo,
			Run: func(tui.Tab) tea.Cmd { return nil }}}}
	}
	w := &world{}
	s := tuitest.New(t, tuitest.Plain, width, 24, tui.Options{Start: at, Areas: []func(*tui.Shell) tui.Area{area, w.area}})
	return s, tab, shell
}

func line(s *tuitest.Screen, y int) string {
	return strings.TrimRight(strings.Split(s.Text(), "\n")[y], " ")
}

func TestPlaceStandsOverTheTabWithItsBranch(t *testing.T) {
	r := &repos{branch: tui.Branch{Name: "topic"}}
	s, tab, shell := startPlaced(t, 60, tui.Target{Path: "/srv/shop/main.go"}, r, &hosts{})
	if got, want := line(s, 5), " this device /srv/shop/main.go           line 7  git: topic"; strings.Join(strings.Fields(got), " ") != strings.Join(strings.Fields(want), " ") || len(got) != 60 {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	if line(s, 0) != "Qatlas Files" {
		t.Errorf("the header says %q", line(s, 0))
	}
	s.Click("git: topic")
	here := fsys.Location{Path: "/srv/shop/main.go"}
	if len(r.opened) != 1 || r.opened[0] != here {
		t.Errorf("a click opened %v", r.opened)
	}
	s.Click("body")
	if got, ok := tab.got[len(tab.got)-1].(kit.MouseResult); !ok || got.Item != "row" {
		t.Errorf("a click below the line gave %v", tab.got)
	}
	if len(r.asked) != 1 {
		t.Errorf("asked %v", r.asked)
	}
	r.branch.Name = "main"
	s.Run(shell.Tell(tui.FoldersChanged{Below: &fsys.Location{Path: "/srv/shop"}}))
	s.Send(nil)
	s.Has("git: main")

	r.branch.Name = "other"
	s.Press("R")
	s.Has("git: other")
	r.branch.Name = "main"
	s.Press("R")

	// The end of a long path and the branch stay.
	s.Send(tea.WindowSizeMsg{Width: 40, Height: 24})
	s.Has("/main.go  line 7  git: main")
	tab.typed = strings.Repeat("long words ", 9)
	s.Send(nil)
	if s.Has("…", "long words"); len([]rune(line(s, 5))) > 40 {
		t.Errorf("the line is too long: %q", line(s, 5))
	}
	tab.typed = ""
	r.branch = tui.Branch{Failed: true}
	s.Run(shell.Tell(tui.FoldersChanged{Below: &fsys.Location{Path: "/srv/shop"}}))
	s.Send(nil)
	s.Has("no Git state")
}

func TestBranchWaitsForTheConnection(t *testing.T) {
	r, h := &repos{branch: tui.Branch{Name: "topic"}}, &hosts{}
	s, _, _ := startPlaced(t, 80, tui.Target{Host: "web1", Path: "/srv"}, r, h)
	s.Has(" web1 /srv", "● gone")
	if len(r.asked) > 0 {
		t.Errorf("asked %v without a connection", r.asked)
	}
	h.connected = true
	s.Send(nil)
	s.Has("git: topic")
	if line(s, 0) != "Qatlas Files" {
		t.Errorf("the header says %q", line(s, 0))
	}
}

func TestNoBranchOutsideOfARepository(t *testing.T) {
	s, _, _ := startPlaced(t, 80, tui.Target{Path: "/srv"}, &repos{}, &hosts{})
	s.Lacks("git", "Git")
	s.Has("this device /srv")

	// Without a branch the end of a long path stays as well.
	s, _, _ = startPlaced(t, 60, tui.Target{Path: "/srv/" + strings.Repeat("deep/", 12) + "main.go"}, &repos{}, &hosts{})
	s.Has("deep/main.go  line 7")
}

func TestHeaderShowsOnlyStates(t *testing.T) {
	s, _ := start(t, tuitest.Plain, 80, 24, tui.Options{})
	if line(s, 0) != "Qatlas Files" {
		t.Errorf("without a state the header says %q", line(s, 0))
	}
	s, _ = start(t, tuitest.Plain, 80, 24, tui.Options{Root: true, Version: "v0.1.0", Newer: func(context.Context) (string, error) { return "v9.0.0", nil }})
	if got := line(s, 0); !strings.Contains(got, "root") || !strings.Contains(got, "v9.0.0") {
		t.Errorf("the header says %q", got)
	}
}
