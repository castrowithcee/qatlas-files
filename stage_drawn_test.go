package main

import (
	"strings"
	"testing"

	kittest "github.com/castrowithcee/qatlas-kit/tuitest"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// TestStageShowsWhatComesAtOnce opens a search, whose tab loads a preview only once the first drawing told it its size, also
// where its first answer is the last one.
func TestStageShowsWhatComesAtOnce(t *testing.T) {
	emptyWorld(t)
	for _, late := range []bool{false, true} {
		w := &world{dir: t.TempDir()}
		env := kittest.Env{Width: roomy, Height: 24}
		s := newStage(t, func(later func(func())) tui.Model { return w.build(env, true, nil, later) })
		s.late = late
		s.open(w, env, []string{"S"})
		if text := ansi.Strip(s.view.Content); !strings.Contains(text, "Entries: 1") {
			t.Errorf("late %v: the preview is missing:\n%s", late, text)
		}
		s.end()
	}
}
