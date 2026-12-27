package tui_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// updater stands for the self-update of the program.
type updater struct {
	version          string
	others           int
	asked, installed int
	find             error
	unfinished, fail error
}

func (u *updater) update(context.Context) (tui.Release, error) {
	u.asked++
	return tui.Release{Installed: "v0.1.0", Version: u.version, Others: u.others, Install: func(context.Context) (error, error) {
		u.installed++
		return u.unfinished, u.fail
	}}, u.find
}

func TestUpdateByKeyCommandAndClick(t *testing.T) {
	for name, ask := range map[string]func(*tuitest.Screen){
		"key":     func(s *tuitest.Screen) { s.Press("U") },
		"command": func(s *tuitest.Screen) { s.Press(":"); s.Type("update"); s.Press("enter") },
		"click":   func(s *tuitest.Screen) { s.Click("Update v0.1.0") },
	} {
		t.Run(name, func(t *testing.T) {
			u := &updater{version: "v0.2.0", others: 2}
			s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Version: "v0.1.0", Update: u.update, Newer: func(context.Context) (string, error) { return "v0.2.0", nil }})
			ask(s)
			s.Has("Update qfiles from v0.1.0 to v0.2.0?", "until you quit", "other qfiles processes: 2")
			s.Wait(time.Second)
			s.Press("esc")
			s.Lacks("Update qfiles from")
			if u.installed != 0 {
				t.Fatal("installed without a yes")
			}
			ask(s)
			s.Wait(time.Second)
			s.Press("y")
			s.Has("qfiles v0.2.0 is installed and runs from the next start on.")
			s.Lacks("→")
			s.Wait(time.Second)
			s.Press("esc")
			s.Lacks("is installed and runs")
			s.Press("U")
			s.Has("qfiles v0.2.0 is installed")
			if u.installed != 1 || u.asked != 2 {
				t.Errorf("installed %d times, asked %d times", u.installed, u.asked)
			}
		})
	}
}

func TestUpdateSaysWhyNothingIsInstalled(t *testing.T) {
	for want, u := range map[string]*updater{
		"qfiles v0.1.0 is up to date.":     {},
		"no route to the release server":   {find: errors.New("no route to the release server")},
		"the signature is not trusted":     {version: "v0.2.0", fail: errors.New("the signature is not trusted")},
		"Run 'qfiles update migrate' in a": {version: "v0.2.0", unfinished: errors.New("disk full")},
	} {
		s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Update: u.update})
		s.Press("U")
		s.Wait(time.Second)
		if u.version != "" {
			s.Press("y")
		}
		s.Has(want)
		if u.find != nil || u.fail != nil {
			s.Has("The update failed.", "The installation is unchanged unless", "press U again")
		}
		s.Wait(time.Second)
		s.Press("esc")
		if u.fail != nil {
			s.Press("U")
			s.Has("Update qfiles from")
		}
	}
	s, _ := plain(t)
	s.Press("U")
	s.Has("A development build cannot update itself.")
}

func TestWorkGoesOnDuringTheUpdate(t *testing.T) {
	running, installed := make(chan struct{}), make(chan struct{})
	opts := tui.Options{Start: tui.Target{Kind: "note", Path: "/srv/one"}, Update: func(context.Context) (tui.Release, error) {
		return tui.Release{Installed: "v0.1.0", Version: "v0.2.0", Install: func(context.Context) (error, error) {
			close(running)
			<-installed
			return nil, nil
		}}, nil
	}}
	w := &world{}
	opts.Areas = []func(*tui.Shell) tui.Area{w.area}
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, opts)
	s.WaitFor("note /srv/one")
	s.Press("U")
	s.WaitFor("Update qfiles from")
	s.Press("y")
	<-running
	s.Press("e")
	if w.ran != 1 {
		t.Error("the tab takes no key during the installation")
	}
	s.Press("U")
	s.Has("An update is already under way.")
	s.Press("q")
	s.Has("Jobs are still running.", "qfiles v0.2.0 is being installed.")
	s.Press("esc")
	w.tabs[0].typing = true
	close(installed)
	s.WaitFor("question: F8")
	s.Type("ab")
	if got := w.tabs[0].typed; !strings.HasSuffix(got, "ab") {
		t.Errorf("typed %q during the message", got)
	}
	s.Press("f8")
	s.Has("is installed and runs from the next start on.")
}

// TestTheEndWaitsForAnInstallation quits while files are being replaced.
func TestTheEndWaitsForAnInstallation(t *testing.T) {
	running, stopped := make(chan struct{}), false
	opts := tui.Options{Update: func(context.Context) (tui.Release, error) {
		return tui.Release{Installed: "v0.1.0", Version: "v0.2.0", Install: func(ctx context.Context) (error, error) {
			close(running)
			<-ctx.Done()
			stopped = true
			return nil, ctx.Err()
		}}, nil
	}}
	w := &world{}
	opts.Areas = []func(*tui.Shell) tui.Area{w.area}
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, opts)
	s.Press("U")
	s.WaitFor("Update qfiles from")
	s.Press("y")
	<-running
	s.End()
	if !stopped {
		t.Error("the program ended before the installation")
	}
}
