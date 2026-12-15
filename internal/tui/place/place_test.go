package place_test

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/place"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func TestPlaceNamesWhereItIs(t *testing.T) {
	open := func(target tui.Target) *tuitest.Screen {
		return tuitest.New(t, tuitest.Plain, 80, 24, tui.Options{Start: target, Areas: []func(*tui.Shell) tui.Area{place.Area}})
	}
	open(tui.Target{Path: "/etc/nginx"}).Has("this device: place", "◆ nginx", "/etc/nginx")
	open(tui.Target{Host: "web1"}).Has("web1: place", "◆ ~ · web1")
	// A name of a file must not reach the terminal as a control sequence.
	if s := open(tui.Target{Path: "/a\x1b]0;x\x07b"}); strings.Contains(s.View(), "\x1b]0") {
		t.Errorf("the path is not escaped:\n%q", s.View())
	}
}
