package tui_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// versions stands for the list of "change version".
type versions struct {
	list              error
	choose            error
	change            tui.Change
	listed, installed int
	ctx               context.Context
}

func (v *versions) options() tui.Options {
	return tui.Options{ChangeVersion: func(ctx context.Context) (tui.VersionList, error) {
		v.listed++
		v.ctx = ctx
		return tui.VersionList{Entries: []tui.VersionEntry{
			{Version: "v0.3.0-rc.1", Prerelease: true},
			{Version: "v0.2.0", Installed: true},
			{Version: "v0.1.0", Older: true},
		}, Choose: func(_ context.Context, version string) (tui.Change, error) {
			c := v.change
			c.Installed, c.Version = "v0.2.0", version
			c.Install = func(context.Context) (error, error) { v.installed++; return nil, nil }
			return c, v.choose
		}}, v.list
	}}
}

func TestChangeVersionIsFoundByUpdate(t *testing.T) {
	s, _ := start(t, tuitest.Plain, 100, 24, (&versions{}).options())
	s.Press(":")
	s.Type("update")
	s.Has("update", "change version")
	s.Press("esc")
	s.Press(":")
	s.Type("rollback")
	s.Has("change version")
}

func TestChangeVersionAsksWhatItMeans(t *testing.T) {
	v := &versions{change: tui.Change{Older: true, Others: 1, Unreadable: []tui.Unreadable{{Format: "tabs.yaml", Holds: "the pinned tabs"}}}}
	s, _ := start(t, tuitest.Plain, 100, 24, v.options())
	s.Command("change version")
	s.Has("v0.3.0-rc.1", "pre-release", "v0.2.0", "installed", "v0.1.0", "older")
	s.Press("down", "down", "enter")
	s.Wait(time.Second)
	s.Has("Change qfiles from v0.2.0 to v0.1.0?", "v0.1.0 is older than v0.2.0.", "cannot read this: the pinned tabs", "So do other qfiles")
	s.Press("esc")
	s.Has("v0.3.0-rc.1")
	if v.installed != 0 {
		t.Fatal("installed without a yes")
	}
	s.Press("enter")
	s.Wait(time.Second)
	s.Press("y")
	s.Has("qfiles v0.1.0 is installed and runs from the next start on.")
	if v.installed != 1 {
		t.Errorf("installed %d times", v.installed)
	}
}

func TestChangeVersionNamesAPrerelease(t *testing.T) {
	v := &versions{change: tui.Change{Prerelease: true}}
	s, _ := start(t, tuitest.Plain, 100, 24, v.options())
	s.Command("change version")
	s.Press("enter")
	s.Wait(time.Second)
	s.Has("Change qfiles from v0.2.0 to v0.3.0-rc.1?", "v0.3.0-rc.1 is a pre-release")
}

func TestChangeVersionRefusesALoss(t *testing.T) {
	v := &versions{change: tui.Change{Older: true, Loses: []tui.Unreadable{{Format: "tabs.yaml", Holds: "the pinned tabs"}}}}
	s, _ := start(t, tuitest.Plain, 100, 24, v.options())
	s.Command("change version")
	s.Press("down", "down", "enter")
	s.Wait(time.Second)
	s.Has("qfiles cannot change to v0.1.0.", "would lose what it cannot read: the pinned tabs", "You stay on v0.2.0.")
	s.Lacks("Change qfiles from")
	if v.installed != 0 {
		t.Fatal("installed")
	}
}

func TestChangeVersionToTheInstalledOneChangesNothing(t *testing.T) {
	v := &versions{}
	s, _ := start(t, tuitest.Plain, 100, 24, v.options())
	s.Command("change version")
	s.Press("down", "enter")
	s.Has("qfiles v0.2.0 is the version you run. Nothing changes.")
	s.Lacks("Change qfiles from")
}

func TestChangeVersionSaysWhyThereIsNoList(t *testing.T) {
	for want, err := range map[string]error{
		"A development build cannot change":     tui.ErrDevelopmentBuild,
		"The release server cannot be reached.": fmt.Errorf("%w: no route", tui.ErrNoNetwork),
		"The versions could not be looked up.":  errors.New("the server said no"),
	} {
		s, _ := start(t, tuitest.Plain, 100, 24, (&versions{list: err}).options())
		s.Command("change version")
		s.Has(want)
	}
	s, _ := plain(t)
	s.Command("change version")
	s.Has("A development build cannot change")
}

func TestChangeVersionSaysWhyAChoiceFailed(t *testing.T) {
	v := &versions{choose: fmt.Errorf("%w: no route", tui.ErrNoNetwork)}
	s, _ := start(t, tuitest.Plain, 100, 24, v.options())
	s.Command("change version")
	s.Press("down", "down", "enter")
	s.Has("The release server cannot be reached.", "no route")
	if v.installed != 0 {
		t.Error("installed")
	}
}

func TestChangeVersionEndsWithEscape(t *testing.T) {
	running, stopped := make(chan struct{}), make(chan struct{})
	var once, stopOnce sync.Once
	opts := tui.Options{ChangeVersion: func(ctx context.Context) (tui.VersionList, error) {
		once.Do(func() { close(running) })
		<-ctx.Done()
		stopOnce.Do(func() { close(stopped) })
		return tui.VersionList{}, ctx.Err()
	}}
	w := &world{}
	opts.Areas = []func(*tui.Shell) tui.Area{w.area}
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, opts)
	s.Command("change version")
	<-running
	s.Has("Looking for versions of qfiles.")
	s.Press("esc")
	<-stopped
	s.Lacks("Looking for versions")
	// The search is over, so another one starts.
	s.Command("change version")
	s.Has("Looking for versions of qfiles.")
}

func TestUpdateSaysThatTheReleaseIsSkipped(t *testing.T) {
	opts := tui.Options{Update: func(context.Context) (tui.Release, error) {
		return tui.Release{Installed: "v0.1.0", Skipped: "v0.2.0"}, nil
	}}
	s, _ := start(t, tuitest.Plain, 100, 24, opts)
	s.Press("U")
	s.Has("v0.2.0 is skipped", "'change version' installs it")
}

func TestUpdateWithoutTheMemoryOfTheLeftVersionDoesNotAdviseMigrate(t *testing.T) {
	u := &updater{version: "v0.2.0", unfinished: fmt.Errorf("%w: and a word", unkept{errors.New("the file is locked")})}
	s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Update: u.update})
	s.Press("U")
	s.Wait(time.Second)
	s.Press("y")
	s.Has("could not remember that", "the file is locked")
	s.Lacks("qfiles update migrate")
}

type unkept struct{ error }

func (unkept) Unkept() {}
