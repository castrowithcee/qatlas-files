package main

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kittest "github.com/castrowithcee/qatlas-kit/tuitest"
)

// TestComparisonOfStatesShowsWithoutAKey opens the comparison where git answers before the first drawing.
func TestComparisonOfStatesShowsWithoutAKey(t *testing.T) {
	emptyWorld(t)
	for _, s := range screens() {
		if s.id != "range" && s.id != "range/branches" {
			continue
		}
		o := &opener{screen: s, using: true}
		if view := o.open(t, kittest.Env{Width: 400, Height: 24, Language: i18n.English}).View(); !strings.Contains(view, "@@") {
			t.Errorf("%s opens without the comparison of the marked file:\n%s", s.id, view)
		}
	}
}
