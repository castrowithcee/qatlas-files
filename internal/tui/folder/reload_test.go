package folder_test

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// gate holds the lists of one folder back while it is shut.
type gate struct {
	files *memfs.FS
	dir   string
	open  chan struct{}
}

// shut lets after reads of the folder pass and holds the next ones until open is closed.
func (g *gate) shut(after int32) {
	g.open = make(chan struct{})
	open, seen := g.open, &atomic.Int32{}
	g.files.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op != fsys.OpList || name != g.dir {
			return nil
		}
		if seen.Add(1) <= after {
			return nil
		}
		select {
		case <-open:
			return nil
		case <-ctx.Done():
			return context.Cause(ctx)
		}
	}
}

// settled waits until the folder is read.
func (s screen) settled() {
	for strings.Contains(s.Text(), " stop ") {
		s.Receive()
	}
}

// slow shows dir of f, which is read by now, with a gate for its next lists. There is no room for the preview, whose reads
// would meet a change of the gate.
func slow(t *testing.T, f *memfs.FS, dir string) (screen, *gate) {
	t.Helper()
	files, journal, h := tuitest.Store(t, t.TempDir()), &fileops.Journal{}, hosts{"": f}
	s := screen{tuitest.NewAsync(t, tuitest.Plain, 90, 24, tui.Options{Store: files, Start: tui.Target{Path: dir}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: h.connect, View: files.FolderView, Journal: journal, Jobs: &jobs.Queue{}}),
		editor.Area(editor.Options{Connect: h.connect})}}), files, journal}
	s.WaitFor(" stop ")
	s.settled()
	return s, &gate{files: f, dir: dir}
}

// deleted waits for the next deletion and returns the names that are gone.
func (s screen) deleted(t *testing.T) string {
	t.Helper()
	for end := time.Now().Add(testwait.Scaled(10 * time.Second)); time.Now().Before(end); s.Drain() {
		if r, ok := s.journal.Last(); ok && r.Kind == fileops.Delete {
			var names []string
			for _, e := range r.Top() {
				names = append(names, e.From)
			}
			return strings.Join(names, " ")
		}
	}
	t.Fatalf("nothing is deleted:\n%s", s.Text())
	return ""
}

func TestKeysCountWhileTheFolderIsReadAgain(t *testing.T) {
	for _, act := range []struct {
		name string
		do   func(screen)
		want string
	}{
		{"down", func(s screen) { s.Press("down", "d") }, "/srv/data/backup.sh"},
		{"no move", func(s screen) { s.Press("delete") }, "/srv/data/app.conf"},
		{"click", func(s screen) { s.Click("locked.txt"); s.Press("d") }, "/srv/data/locked.txt"},
		{"range", func(s screen) { s.Press("-", "down", "-", "d") }, "/srv/data/app.conf /srv/data/backup.sh"},
		{"filter", func(s screen) { s.Press("/"); s.Type("lock"); s.Press("enter", "d") }, "/srv/data/locked.txt"},
	} {
		t.Run(act.name, func(t *testing.T) {
			f := host(t)
			s, g := slow(t, f, "/srv/data")
			s.Press("down")
			g.shut(0)
			s.Press("R")
			s.Has(" stop ", "> [ ]   app.conf")
			act.do(s)
			if got := s.deleted(t); got != act.want {
				t.Errorf("deleted %s, want %s", got, act.want)
			}
			close(g.open)
		})
	}
}

// TestReadingAgainKeepsWhatThePersonDoes ends the second reading in the middle of something.
func TestReadingAgainKeepsWhatThePersonDoes(t *testing.T) {
	f := host(t)
	s, g := slow(t, f, "/srv/data")
	again := func(keys ...string) {
		t.Helper()
		g.shut(0)
		s.Press("R")
		s.Press(keys...)
		close(g.open)
		s.settledHeld()
	}
	again("down", "down")
	s.Has("> [ ]   backup.sh")

	must(t, f.Create(t.Context(), "/srv/data/block.txt", 0o644, strings.NewReader("new")))
	again("/", "l", "o")
	s.Has("/ lo")
	s.Lacks("block.txt")
	s.Press("c", "k", "enter")
	s.Has("/ lock", "block.txt", "> [ ] r locked.txt")
	s.Lacks("app.conf")
	again("up")
	s.Has("/ lock", "> [ ]   block.txt")
	s.Press("esc")
	s.Has("> [ ]   block.txt", "app.conf")

	must(t, f.Create(t.Context(), "/srv/data/a first", 0o644, strings.NewReader("new")))
	again("up", "-", "up")
	s.Lacks("a first")
	s.Press("-")
	s.Has("a first", "2 selected", "[x]   app.conf", "[x]   backup.sh")
	s.Press("esc")
	again(":", "c", "o", "l", "u", "m", "n", "s", "enter")
	s.Has("Modified")
	s.Command("columns")
	s.Has("> [ ]   app.conf")
}

// settledHeld takes every message there is; what waits for the person shows nothing.
func (s screen) settledHeld() {
	s.settled()
	s.Drain()
}

func TestMarkedEntryIsGone(t *testing.T) {
	f := host(t)
	s, g := slow(t, f, "/srv/data")
	s.Press("down", "down")
	s.Has("> [ ]   backup.sh")
	must(t, f.Remove(t.Context(), "/srv/data/backup.sh"))
	g.shut(0)
	close(g.open)
	s.Press("R")
	s.settled()
	s.Lacks("backup.sh")
	const gone = "The marked entry is not in the list."
	s.Has(gone)
	for _, key := range []string{"d", "enter", "space", "x", "c", "r", "W"} {
		s.Press(key)
		if n := strings.Count(s.Text(), gone); n != 2 {
			t.Errorf("%s: the hint shows %d times:\n%s", key, n, s.Text())
		}
	}
	s.Has("0 selected", "srv / data")
	if _, ok := s.journal.Last(); ok {
		t.Error("something was deleted")
	}
	// It is the one that is meant as soon as it is back.
	must(t, f.Create(t.Context(), "/srv/data/backup.sh", 0o644, strings.NewReader("new")))
	s.Press("R")
	s.settled()
	s.Has("> [ ]   backup.sh")
	s.Wait(kit.ToastDuration) // the toast about its going stands on until then
	s.Lacks(gone)

	must(t, f.Remove(t.Context(), "/srv/data/backup.sh"))
	s.Press("R")
	s.settled()
	s.Click("archive/")
	s.Wait(kit.ToastDuration)
	s.Lacks(gone, "old.tar")
	s.Press("down", "d")
	if got := s.deleted(t); got != "/srv/data/app.conf" {
		t.Errorf("deleted %s", got)
	}
}

// many is a folder that comes in several parts. The entries of memfs come in the order of their names.
func many(t *testing.T) *memfs.FS {
	t.Helper()
	f := host(t)
	names := make([]string, 5000)
	for i := range names {
		names[i] = fmt.Sprintf("file-%04d", i)
	}
	must(t, f.Mkdir(t.Context(), "/srv/many", 0o755))
	must(t, f.Fill("/srv/many", names))
	must(t, f.Mkdir(t.Context(), "/srv/many/file-4000.d", 0o755))
	return f
}

func TestHalfAListTakesNoActionForTheRest(t *testing.T) {
	s, g := slow(t, many(t), "/srv/many")
	s.Press("end")
	s.Has("> [ ]   file-4999")
	g.shut(30)
	s.Press("R")
	s.Has("> [ ]   file-4999", " stop ")
	close(g.open)
	s.settled()
	s.Has("> [ ]   file-4999")

	// Back in the folder, the remembered entry comes late.
	s.Press("u")
	s.WaitFor("> [ ]   many/")
	s.settled()
	g.shut(30)
	s.Press("b")
	s.WaitFor("so far")
	s.Press("d", "enter", "space")
	s.Has("The marked entry is not in the list.", "0 selected", "so far")
	if _, ok := s.journal.Last(); ok {
		t.Fatal("something was deleted")
	}
	s.Press("R") // the list that was begun stays as well
	s.Has("so far")
	close(g.open)
	s.settled()
	s.Has("> [ ]   file-4999")

	// Whoever moves the mark meanwhile means the entry it is on, also the first one.
	for key, want := range map[string]string{"home": "file-0000", "down": "file-0001"} {
		s.Press("end", "u")
		s.WaitFor("> [ ]   many/")
		s.settled()
		g.shut(30)
		s.Press("b")
		s.WaitFor("so far")
		s.Press(key)
		s.Has("> [ ]   " + want)
		close(g.open)
		s.settled()
		s.Has("> [ ]   " + want)
	}
}

func TestStopReadingAgain(t *testing.T) {
	s, g := slow(t, host(t), "/srv/data")
	s.Press("down")
	g.shut(0)
	s.Press("R")
	s.Press("esc")
	s.Has("Stopped.", "> [ ]   app.conf")
	s.Lacks(" stop ")
	s.Press("down")
	s.Has("> [ ]   backup.sh")
	close(g.open)
}
