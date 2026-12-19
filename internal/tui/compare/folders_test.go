package compare_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// sites are two hosts whose folders /etc/site differ in every way.
func sites(t *testing.T) hosts {
	t.Helper()
	out := hosts{"": host(t, nil), "web1": host(t, nil)}
	for name, f := range out {
		must(t, f.Mkdir(t.Context(), "/etc/site", 0o755))
		for _, dir := range []string{"css", "closed"} {
			must(t, f.Mkdir(t.Context(), "/etc/site/"+dir, 0o755))
		}
		put(t, f, "site/index", "start")
		put(t, f, "site/css/size", "short"+name)
		put(t, f, "site/css/edited", map[bool]string{true: "old", false: "new"}[name == ""]) // of the same size and time
		put(t, f, "site/touched", "text")
	}
	must(t, out["web1"].SetModTime(t.Context(), "/etc/site/touched", time.Date(2026, 5, 18, 9, 30, 0, 0, time.Local)))
	must(t, out["web1"].Chmod(t.Context(), "/etc/site/closed", 0))
	must(t, out[""].Mkdir(t.Context(), "/etc/site/drafts", 0o755))
	put(t, out["web1"], "site/css/new", "new")
	return out
}

func startFolders(t *testing.T, h hosts, width int) *tuitest.Screen {
	t.Helper()
	s, all := open(t, h, width, tuitest.New)
	s.Run(all.Folders(fsys.Location{Path: "/etc/site"}, fsys.Location{Host: "web1", Path: "/etc/site"}))
	return s
}

func TestGoldenFolders(t *testing.T) {
	h := sites(t)
	for _, width := range []int{60, 120} {
		s := startFolders(t, h, width)
		s.Golden(fmt.Sprintf("folders-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("folders-%d-de", width))
		s.Press("=", "i", "down")
		s.Golden(fmt.Sprintf("folders-contents-%d-de", width))
	}
}

func TestComparingFolders(t *testing.T) {
	h := sites(t)
	s := startFolders(t, h, 120)
	s.Has("Only size and date are compared, not the content.", "differences 5", "only left 1", "only right 1", "different 2", "not compared 1", "same 2",
		"maybe different", "other date", "not readable")
	s.Lacks("index")
	s.Click("same 2")
	s.Has("index", "edited", "same size and date")
	s.Press("=")
	s.Has("The content of all files of the same size is compared: 3.", "different 2", "same 2", "touched", "same content")
	s.Lacks("maybe different")
	s.Press("=")
	s.Has("There is no content left to compare.")
	s.Press("f")
	s.Has("closed/", "drafts/", "edited", "other content")
	s.Lacks("touched")
	s.Press("f")
	s.Has("drafts/")
	s.Lacks("edited")
}

func TestOpeningFromTheFolders(t *testing.T) {
	h := sites(t)
	s := startFolders(t, h, 120)
	s.Press("/")
	s.Type("size")
	s.Press("enter", "enter")
	s.Has("- this device: /etc/site/css/size", "+ web1: /etc/site/css/size", "-short", "+shortweb1")
	s.Press("ctrl+]", "esc", "/")
	s.Type("new")
	s.Press("enter", "enter")
	s.Has("web1", "site", "css", "edited", "new")
}

func TestCopyingFromTheFolders(t *testing.T) {
	h := sites(t)
	s := startFolders(t, h, 120)
	s.Press("f", "space", "c")
	s.Has("drafts")
	s.Press("f", "c")
	s.Has("new")
	s.Press("f", "space", "down", "space", "c")
	s.Has("Copy from which side?")
	s.Press("down", "enter")
	s.Has("2 entries")
	for range 3 {
		s.Press("f")
	}
	s.Press("home")
	for range 5 {
		s.Press("space", "down")
	}
	s.Press("space", "c")
	s.Has("Some entries are only left, others only right.")
}

func TestFoldersThatCannotBeRead(t *testing.T) {
	h := sites(t)
	must(t, h["web1"].Chmod(t.Context(), "/etc/site", 0))
	s := startFolders(t, h, 120)
	s.Has("Not everything is compared: web1: /etc/site: You have no permission for this.")
	s.Press("=")
	s.Has("Not all folders are compared yet.")
	must(t, h["web1"].Chmod(t.Context(), "/etc/site", 0o755))
	s.Press("R")
	s.Has("Only size and date are compared")
}

func TestStoppingFolders(t *testing.T) {
	h := sites(t)
	blocks := func(at fsys.Op, path string) {
		h["web1"].Before = func(ctx context.Context, op fsys.Op, name string) error {
			if op == at && name == path {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		}
	}
	blocks(fsys.OpList, "/etc/site/css")
	s, all := open(t, h, 120, tuitest.NewAsync)
	s.Run(all.Folders(fsys.Location{Path: "/etc/site"}, fsys.Location{Host: "web1", Path: "/etc/site"}))
	s.WaitFor("Comparing… 4 entries so far")
	s.Press("=")
	s.Has("The comparison still runs.")
	s.Press("esc")
	s.WaitFor("Stopped. Not everything is compared.")
	s.Has("drafts/")

	blocks("", "")
	s.Press("R")
	s.WaitFor("Only size and date are compared")
	blocks(fsys.OpOpen, "/etc/site/css/edited")
	s.Press("=")
	s.WaitFor("Comparing contents…")
	s.Press("esc")
	s.WaitFor("Only size and date are compared")
}

func TestChoosingFolders(t *testing.T) {
	h := sites(t)
	must(t, h[""].Mkdir(t.Context(), "/etc/other", 0o755))
	s, _ := open(t, h, 120, tuitest.New)
	s.Press("home", "space", "down", "space", "=")
	s.Has("Left   this device: /etc/other", "Right  this device: /etc/site", "only right 5")
	s.Press("ctrl+]", "esc", "D", "tab", "g")
	s.Send(tea.KeyPressMsg{Code: 'u', Mod: tea.ModCtrl})
	s.Type("web1:/etc")
	s.Press("enter", "=")
	s.Has("Left   this device: /etc", "Right  web1: /etc", "only left 2")
}
