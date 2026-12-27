package main

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	kittest "github.com/castrowithcee/qatlas-kit/tuitest"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// clickRow clicks on the last place that shows text, as often as times says and faster than any two single clicks.
func (s *stage) clickRow(t *testing.T, text string, times int) {
	t.Helper()
	lines := strings.Split(s.text(), "\n")
	for y := len(lines) - 1; y >= 0; y-- {
		before, _, ok := strings.Cut(lines[y], text)
		if !ok {
			continue
		}
		at := tea.Mouse{X: ansi.StringWidth(before), Y: y, Button: tea.MouseLeft}
		s.do(func() {
			for range times {
				for _, msg := range []tea.Msg{tea.MouseClickMsg(at), tea.MouseReleaseMsg(at)} {
					s.deliver(msg)
					s.settle()
					s.model.Draw()
				}
			}
			s.rest()
			s.model.Draw()
			s.picture = picture{s.model.Seen(), s.model.View()}
		})
		return
	}
	t.Fatalf("the screen does not show %q:\n%s", text, s.text())
}

// TestOnlyADoubleClickOpens clicks in every list: however long the row is marked already, one click opens nothing.
func TestOnlyADoubleClickOpens(t *testing.T) {
	emptyWorld(t)
	for id, row := range map[string]string{
		"folder": "docs/", "folder/dual": "docs/", "hosts": "web   not", "jobs": "Copy broken  failed", "search": "notes.txt", "grep": " line xxxxx of", "project": "notes.txt",
		"history": "First commit", "blame": " line xxxxx of", "usage": "docs", "comparefolders": "ready.txt", "unsaved": "notes.txt", "quick": "Plain",
	} {
		t.Run(id, func(t *testing.T) {
			all := screens()
			one := all[slices.IndexFunc(all, func(s screen) bool { return s.id == id })]
			w, env := &world{dir: t.TempDir()}, kittest.Env{Width: 160, Height: 40}
			st := newStage(t, func(later func(func())) tui.Model { return w.build(env, true, one.world, later) })
			t.Cleanup(st.end)
			st.open(w, env, one.keys)
			st.clickRow(t, row, 1)
			marked := st.text()
			st.clickRow(t, row, 1)
			if now := st.text(); now != marked {
				t.Errorf("the second click on a marked row changes something:\n%s\nbefore:\n%s", now, marked)
			}
			st.clickRow(t, row, 2)
			if st.text() == marked {
				t.Errorf("a double click opens nothing:\n%s", marked)
			}
		})
	}
}
