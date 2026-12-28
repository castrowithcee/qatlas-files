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

func TestNewerReleaseIsShownUntilTheEnd(t *testing.T) {
	for _, c := range []struct {
		width  int
		answer string
		err    error
		want   string
	}{
		{100, "v0.2.0", nil, "Update v0.1.0 → v0.2.0"},
		{80, "v0.2.0", nil, "Update v0.1.0 → v0.2.0"},
		{100, "", nil, ""},
		{100, "v0.2.0", errors.New("offline"), ""},
	} {
		s, _ := start(t, tuitest.Plain, c.width, 24, tui.Options{Version: "v0.1.0", Newer: func(context.Context) (string, error) { return c.answer, c.err }})
		s.Press("down")
		if c.want == "" && strings.Contains(s.Text(), "v0.2.0") || !strings.Contains(s.Text(), c.want) {
			t.Errorf("%d columns, %q, %v: want %q in\n%s", c.width, c.answer, c.err, c.want, s.Text())
		}
	}
}

func TestAReleaseCandidateIsNamed(t *testing.T) {
	u := &updater{version: "v0.2.0-rc.1"}
	s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Version: "v0.1.0", Update: u.update,
		Newer: func(context.Context) (string, error) { return u.version, nil }})
	s.Has("Update v0.1.0 → v0.2.0-rc.1 (release candidate)")
	s.Press("U")
	s.Has("to v0.2.0-rc.1 (release", "candidate)?")
	s.Wait(time.Second)
	s.Press("y")
	s.Has("qfiles v0.2.0-rc.1 (release candidate) is installed")

	german, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Version: "v0.1.0", Update: u.update,
		Newer: func(context.Context) (string, error) { return u.version, nil }})
	german.Command("language")
	german.Has("Update v0.1.0 → v0.2.0-rc.1 (Vorabversion)")
	german.Press("U")
	german.Has("auf v0.2.0-rc.1 (Vorabversion)", "Das Programm wird ersetzt.")
}

func TestNewerReleaseGoesWhereTheSearchFindsNone(t *testing.T) {
	u := &updater{}
	s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Version: "v0.1.0", Update: u.update,
		Newer: func(context.Context) (string, error) { return "v0.2.0-rc.1", nil }})
	s.Has("→ v0.2.0-rc.1")
	s.Press("U")
	s.Has("is up to date.")
	s.Lacks("→")
}
