package sudo_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	sudotab "github.com/castrowithcee/qatlas-files/internal/tui/sudo"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// fake is a keeper whose states the test sets.
type fake struct {
	ask     sudo.Asker
	changed func()

	mu     sync.Mutex
	states map[string]sudo.State
	ended  []string
}

func (f *fake) Attach(ask sudo.Asker, changed func()) { f.ask, f.changed = ask, changed }
func (f *fake) State(host string) sudo.State {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.states[host]
}
func (f *fake) Open() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.states) > 0
}
func (f *fake) End(host string) { f.end(host) }
func (f *fake) EndAll()         { f.end("everywhere") }
func (f *fake) end(what string) {
	f.mu.Lock()
	f.ended = append(f.ended, what)
	f.states = nil
	f.mu.Unlock()
	f.changed()
}

func (f *fake) set(host string, s sudo.State) {
	f.mu.Lock()
	f.states = map[string]sudo.State{host: s}
	f.mu.Unlock()
	f.changed()
}

func start(t *testing.T, f *fake, language string, width int) *tuitest.Screen {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	if err := files.Appearance.Update(func(a *store.Appearance) error { a.Language = language; return nil }); err != nil {
		t.Fatal(err)
	}
	connect := func(context.Context, string) (fsys.FS, error) { return memfs.New(), nil }
	s := tuitest.NewAsync(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Host: "web1", Path: "/home/user"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: files.FolderView}), sudotab.Area(f)}})
	s.WaitFor(map[string]string{"english": "This folder is empty.", "deutsch": "Dieser Ordner ist leer."}[language])
	return s
}

type reply struct {
	text string
	err  error
}

func (f *fake) put(t *testing.T, q sudo.Question) <-chan reply {
	got := make(chan reply, 1)
	go func() {
		text, err := f.ask(t.Context(), q)
		got <- reply{string(text), err}
	}()
	return got
}

func TestPasswordQuestion(t *testing.T) {
	f := &fake{}
	s := start(t, f, "english", 80)
	q := sudo.Question{Host: "web1", Path: "/etc/shadow", Password: true, Length: 5 * time.Minute}
	got := f.put(t, q)
	s.WaitFor("Your password for sudo on web1")
	s.Type("tops3cret")
	s.Golden("password-80-en")
	s.Lacks("tops3cret", "wrong")
	s.Press("enter")
	if r := <-got; r != (reply{text: "tops3cret"}) {
		t.Errorf("got %+v", r)
	}

	q.Again, q.Length = true, sudo.OneOperation
	got = f.put(t, q)
	s.WaitFor("The last password was wrong.")
	s.Has("for this operation only")
	s.Press("esc")
	if r := <-got; !errors.Is(r.err, tui.ErrDeclined) {
		t.Errorf("got %+v", r)
	}
}

func TestQuestionWithoutPassword(t *testing.T) {
	f := &fake{}
	s := start(t, f, "deutsch", 80)
	q := sudo.Question{Path: "/root", Length: sudo.UntilClose}
	got := f.put(t, q)
	s.WaitFor("Mit sudo weitermachen?")
	s.Golden("use-80-de")
	s.Press("y")
	if r := <-got; r != (reply{}) {
		t.Errorf("got %+v", r)
	}
}

func TestHeaderAndEnd(t *testing.T) {
	f := &fake{}
	s := start(t, f, "english", 100)
	s.Lacks("sudo")
	s.Press("z")
	s.Has("sudo is not open on this host.")
	s.Press("Z")
	s.Has("sudo is not open on any host.")

	f.set("web1", sudo.State{Open: true, Left: 4*time.Minute + time.Second})
	s.WaitFor("sudo: 5 min")
	s.Press("z")
	s.WaitFor("sudo has ended.")
	s.Lacks("sudo: ")

	f.set("web1", sudo.State{Open: true})
	s.WaitFor("sudo is open")
	f.set("web1", sudo.State{Ending: true})
	s.WaitFor("sudo ends soon")
	f.set("db1", sudo.State{Open: true})
	s.WaitFor("web1: folder")
	s.Press("z")
	s.WaitFor("sudo is not open on this host.")
	s.Press("Z")
	s.WaitFor("sudo has ended.")
	if want := []string{"web1", "everywhere"}; !slices.Equal(f.ended, want) {
		t.Errorf("ended %q, want %q", f.ended, want)
	}
}
