package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	kittest "github.com/castrowithcee/qatlas-kit/tuitest"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// startVisited starts the invented world with a history and presses keys.
func startVisited(t *testing.T, prepare func(*world), keys ...string) (*stage, *world) {
	t.Helper()
	emptyWorld(t)
	w, env := &world{dir: t.TempDir()}, kittest.Env{Width: 160, Height: 40}
	st := newStage(t, func(later func(func())) tui.Model {
		return w.build(env, true, func(w *world) {
			var err error
			w.visits, err = history.Open(w.files.Local())
			w.must(err)
			if prepare != nil {
				prepare(w)
			}
		}, later)
	})
	t.Cleanup(st.end)
	st.open(w, env, keys)
	return st, w
}

func (w *world) visited(host, path string, kind history.Kind, tab tui.Kind) {
	w.must(w.visits.Visit(context.Background(), history.Place{Location: fsys.Location{Host: host, Path: path}, Kind: kind, Tab: string(tab)}, time.Now()))
}

// seenPlaces are the visited files and projects as "kind tab host:path count".
func seenPlaces(t *testing.T, w *world) []string {
	t.Helper()
	var out []string
	for _, kind := range []history.Kind{history.File, history.Project} {
		all, err := w.visits.Recent(t.Context(), kind, 99)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range all {
			out = append(out, fmt.Sprintf("%s %s %s:%s %d", e.Kind, e.Tab, e.Host, e.Path, e.Count))
		}
	}
	return out
}

func TestWhatCountsAsAVisit(t *testing.T) {
	notes := ":" + work + "/notes.txt 1"
	program := func(w *world) {
		name := filepath.Join(w.dir, "program")
		w.must(os.WriteFile(name, []byte("exit 0\n"), 0o600))
		w.must(w.files.Config.Update(func(c *store.Config) error {
			c.Programs = []store.Program{{Name: "Invented", Command: "/bin/sh " + name}}
			return nil
		}))
	}
	preview := func(w *world) {
		w.must(w.files.FolderView.Update(func(v *store.FolderView) error { v.Preview = true; return nil }))
	}
	for _, c := range []struct {
		name    string
		prepare func(*world)
		keys    []string
		want    []string
	}{
		{"the preview", preview, []string{"up", "down"}, nil},
		{"the editor", nil, []string{"e"}, []string{"file editor " + notes}},
		{"the editor that reads again", nil, []string{"e", "f4", "/", "'load|laden", "enter"}, []string{"file editor " + notes}},
		{"the viewer", nil, []string{"W", "R"}, []string{"file viewer " + notes}},
		{"another program", program, []string{"j", "end", "enter"}, []string{"file editor " + notes}},
		{"a project", nil, []string{"G", "R"}, []string{"project project :" + work + " 1"}},
		{"a new file before it is saved", nil, []string{"f7", "'draft", "enter"}, nil},
		{"a new file once it is saved", nil, []string{"f7", "'draft", "enter", "'x", "ctrl+s"}, []string{"file editor :" + work + "/draft 1"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "another program" {
				testwait.NotOnWindows(t, testwait.NoCommands)
			}
			st, w := startVisited(t, c.prepare, c.keys...)
			if got := seenPlaces(t, w); !slices.Equal(got, c.want) {
				t.Errorf("got %q, want %q\n%s", got, c.want, ansi.Strip(st.view.Content))
			}
		})
	}
}

func TestVisitedPlaceOpensAsItDidLast(t *testing.T) {
	places := func(w *world) {
		w.visited("web", plain+"/one.txt", history.File, viewer.Kind)
		w.visited("", work+"/ready.txt", history.File, editor.Kind)
		w.visited("web", work, history.Project, project.Kind)
		w.visited("web", work, history.Folder, "")
	}
	for _, c := range []struct {
		typed, key string
		screen     tui.Kind
	}{
		{"one.txt", "enter", viewer.Kind}, {"ready", "f6", editor.Kind}, {"project", "enter", project.Kind}, {"web:" + work, "enter", "folder"},
	} {
		st, _ := startVisited(t, places, "o", "'"+c.typed)
		st.do(func() { st.take(press(c.key)) })
		text := ansi.Strip(st.view.Content)
		if st.seen.Screen != string(c.screen) {
			t.Errorf("%s opens as %s:\n%s", c.typed, st.seen.Screen, text)
		}
		if tabs := strings.Count(strings.Split(text, "\n")[4], "×"); c.key == "f6" && tabs != 2 {
			t.Errorf("%d tabs are open:\n%s", tabs, text)
		}
	}
}

func TestVisitedPlaceThatIsGone(t *testing.T) {
	for _, c := range []struct {
		kind history.Kind
		tab  tui.Kind
	}{{history.File, editor.Kind}, {history.File, viewer.Kind}, {history.Project, project.Kind}} {
		st, w := startVisited(t, func(w *world) { w.visited("web", "/data/gone", c.kind, c.tab) }, "o", "'gone", "enter")
		if st.seen.Screen != "quick/gone" {
			t.Errorf("%s: nobody asks:\n%s", c.tab, ansi.Strip(st.view.Content))
			continue
		}
		st.do(func() { st.take(press("y")) })
		if got := seenPlaces(t, w); len(got) != 0 {
			t.Errorf("%s: %q stays", c.tab, got)
		}
	}
}

// TestPinnedTabCountsOnceSomeoneLooksAtIt starts with a pinned file that nobody has opened yet.
func TestPinnedTabCountsOnceSomeoneLooksAtIt(t *testing.T) {
	st, w := startVisited(t, func(w *world) {
		w.must(w.files.Tabs.Update(func(all *store.Tabs) error {
			all.Tabs = []store.Tab{pinnedAt("web", viewer.Kind, "~/plain/one.txt")}
			return nil
		}))
	})
	if got := seenPlaces(t, w); len(got) != 0 {
		t.Errorf("the start counts %q", got)
	}
	st.do(func() { st.take(press("ctrl+pgup")) })
	if got, want := seenPlaces(t, w), []string{"file viewer web:" + plain + "/one.txt 1"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
