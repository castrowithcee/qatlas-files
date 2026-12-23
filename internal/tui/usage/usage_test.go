package usage_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/usage"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// host has a folder /srv with a closed one in it.
func host(t *testing.T) *memfs.FS {
	t.Helper()
	f := memfs.New()
	for _, dir := range []string{"/srv", "/srv/logs", "/srv/logs/old", "/srv/closed"} {
		must(t, f.Mkdir(t.Context(), dir, 0o755))
	}
	for name, size := range map[string]int{"/srv/app.conf": 10, "/srv/logs/today": 300_000, "/srv/logs/old/all": 5_000_000, "/srv/closed/secret": 700_000} {
		must(t, f.Create(t.Context(), name, 0o644, strings.NewReader(strings.Repeat("x", size))))
	}
	must(t, f.Chmod(t.Context(), "/srv/closed", 0))
	return f
}

// rooted gives the rights of root to every call that does not refuse them.
type rooted struct{ *memfs.FS }

func (r rooted) Can(c fsys.Capability) bool { return c == fsys.CanRoot || r.FS.Can(c) }

func (r rooted) List(ctx context.Context, name string) (fsys.Listing, error) {
	l, err := r.FS.List(ctx, name)
	if errors.Is(err, fsys.ErrPermission) && !fsys.WithOwnRights(ctx) {
		if err := r.Chmod(ctx, name, 0o755); err != nil {
			return nil, err
		}
		return r.FS.List(ctx, name)
	}
	return l, err
}

type starter func(*testing.T, tui.Terminal, int, int, tui.Options) *tuitest.Screen

func start(t *testing.T, f fsys.FS, width int, with starter) *tuitest.Screen {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	must(t, files.FolderView.Update(func(v *store.FolderView) error { v.Preview = false; return nil }))
	connect := func(context.Context, string) (fsys.FS, error) { return f, nil }
	journal, queue := &fileops.Journal{}, &jobs.Queue{}
	return with(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Path: "/"}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: journal, Jobs: queue}),
		usage.Area(usage.Options{Connect: connect, Journal: journal, Jobs: queue}), viewer.Area(viewer.Options{Connect: connect})}})
}

// count counts /srv from the folder above it.
func count(t *testing.T, f fsys.FS, width int) *tuitest.Screen {
	t.Helper()
	s := start(t, f, width, tuitest.New)
	s.Press("end", "%")
	return s
}

func TestGoldenUsage(t *testing.T) {
	for _, width := range []int{60, 120} {
		s := count(t, rooted{host(t)}, width)
		s.Golden(fmt.Sprintf("usage-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("usage-%d-de", width))
	}
}

func TestMoving(t *testing.T) {
	s := count(t, host(t), 100)
	s.Has("≥ 5.1 MiB in this folder", "logs/", "closed/  (not readable)", "app.conf", "100 %", "free of 1.0 GiB", "this device /srv", "Not readable: 1")
	s.Lacks("with sudo")
	s.Press("enter")
	s.Has("5.1 MiB in this folder", "old/", "today", "this device /srv/logs")
	s.Lacks("≥ 5.1", "app.conf")
	s.Press("enter", "u", "u")
	s.Has("> [ ]", "app.conf")
	s.Press("u")
	s.Has("This is the folder that was counted.")
	s.Press("end", "enter")
	s.Has("this device /srv/closed", "not readable")
	s.Press("u", "up", "enter")
	s.Has("app.conf", "SIZE", "MODIFIED")
}

func TestCountingTheFolderThatShows(t *testing.T) {
	s := start(t, host(t), 100, tuitest.New)
	s.Press("end", "enter", "end", "%")
	s.Has("app.conf", "logs/", "in this folder")
}

func TestCountingWithSudo(t *testing.T) {
	s := count(t, rooted{host(t)}, 120)
	s.Has("y counts again with sudo.")
	s.Press("y")
	s.Has("5.7 MiB in this folder")
	s.Lacks("≥", "not readable", "with sudo")
	s.Press("y")
	s.Has("There is nothing sudo could add here.")
}

func TestCountingOnWindows(t *testing.T) {
	f := host(t)
	f.Windows = true
	s := count(t, rooted{f}, 120)
	s.Has("y counts again with administrator rights.", "y try administrator rights")
	s.Lacks("sudo")
	s.Press("y")
	s.Has("5.7 MiB in this folder")
	s.Press("y")
	s.Has("Administrator rights add nothing here")
}

func TestDeleting(t *testing.T) {
	f := host(t)
	s := count(t, f, 120)
	s.Press("enter", "d")
	s.WaitFor("What you deleted is in the trash.")
	s.Has("296.0 KiB in this folder", "today")
	s.Lacks("old/", "Something has changed")
	if _, err := f.Lstat(t.Context(), "/srv/logs/old"); !errors.Is(err, fsys.ErrNotExist) {
		t.Errorf("the folder is still there: %v", err)
	}
	s.Press("u")
	s.Has("≥ 300.0 KiB in this folder")
	s.Press("ctrl+pgup", "alt+z", "y")
	s.Press("ctrl+pgdown")
	s.WaitFor("Something has changed since.")
	if _, err := f.Lstat(t.Context(), "/srv/logs/old/all"); err != nil {
		t.Error(err)
	}
}

// TestDeletingTooEarly presses the key before the entries of the folder are there.
func TestDeletingTooEarly(t *testing.T) {
	f := host(t)
	must(t, f.Mkdir(t.Context(), "/srv/logs/logs", 0o755))
	seen := make(chan struct{})
	f.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/srv/logs" {
			select {
			case <-seen:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}
	s := start(t, f, 100, tuitest.NewAsync)
	s.WaitFor("srv")
	s.Press("end", "%")
	s.WaitFor("> [ ] 4.0 KiB")
	close(seen)
	s.WaitFor("7 entries are counted.")
	// The mark stays on the file that was the largest entry before the count reached the folder.
	s.Press("home", "enter", "d")
	s.Has("No entry is marked.")
	s.WaitFor("today")
}

func TestStopping(t *testing.T) {
	f := host(t)
	f.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/srv/logs/old" {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}
	s := start(t, f, 100, tuitest.NewAsync)
	s.WaitFor("srv")
	s.Press("end", "%")
	s.WaitFor("Counting… 5 entries so far")
	s.Press("d")
	s.Has("qfiles is still counting.")
	s.Press("esc")
	s.WaitFor("Stopped, so the sums are only the least.")
	s.Has("logs/")
	f.Before = nil
	s.Press("R")
	s.WaitFor("6 entries are counted.")
}

func TestFailing(t *testing.T) {
	f := host(t)
	s := count(t, f, 100)
	must(t, f.Rename(t.Context(), "/srv", "/other"))
	s.Press("R")
	s.Has("Could not count everything: It does not exist.")
}
