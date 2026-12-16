package folder_test

import (
	"context"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

func read(t *testing.T, f *memfs.FS, name string) string {
	t.Helper()
	h, err := f.Open(context.Background(), name)
	must(t, err)
	info, err := h.Stat(context.Background())
	must(t, err)
	text, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(context.Background(), h), 0, info.Size))
	must(t, err)
	return string(text)
}

// sideBySide shows /srv/data of this device beside /srv/logs of web1.
func sideBySide(t *testing.T, h hosts, width int) screen {
	t.Helper()
	s := start(t, h, width, 30, tui.Target{Host: "web1", Path: "/srv/logs"})
	s.Press("D", "tab", "g", "end")
	for range len("web1:/srv/logs/") {
		s.Press("backspace")
	}
	s.Type("/srv/data")
	s.Press("enter")
	s.Has("app.conf", "syslog")
	return s
}

// shows waits until the screen names text n times, since the folders are read again right after a job ends.
func (s screen) shows(text string, n int) {
	for strings.Count(s.Text(), text) != n {
		s.Receive()
	}
}

func TestCopyAndMoveOver(t *testing.T) {
	device, web := host(t), host(t)
	s := sideBySide(t, hosts{"": device, "web1": web}, 120)
	s.Press("down", "space", "down", "space", ">")
	s.WaitFor("Done: copy 2 entries to web1:/srv/logs")
	s.shows("backup.sh", 2)
	s.Lacks("[x]   ", "2 selected", "jobs: ")
	if read(t, web, "/srv/logs/app.conf") != read(t, device, "/srv/data/app.conf") {
		t.Error("the copy differs")
	}

	s.Press("down", "f6")
	s.WaitFor("Done: move locked.txt to web1:/srv/logs")
	s.shows("locked.txt", 2) // in the message and at the destination
	if r, _ := s.journal.Last(); r.Kind != fileops.Move || r.Host != "web1" || r.Entries[0].From != "/srv/data/locked.txt" {
		t.Errorf("got %+v", r)
	}
}

func TestCopyAndPaste(t *testing.T) {
	device := host(t)
	s := start(t, hosts{"": device}, 100, 30, data)
	s.Press("v")
	s.Has("Nothing is remembered.")
	s.Press("f6")
	s.Has("There is no other folder.")
	s.Press("down", "c")
	s.Has("app.conf: v copies it into another folder.")
	s.Press("v")
	s.WaitFor("Done: copy app.conf to /srv/data")
	s.WaitFor("app (2).conf")

	s.Press("x")
	s.Has("v moves it into another folder.")
	s.Press("home", "t")
	s.Has("old.tar")
	s.Press("v")
	s.WaitFor("Done: move app.conf to /srv/data/archive")
	s.shows("app.conf", 2) // in the message and in the folder
	s.Press("v")
	s.Has("Nothing is remembered.")
	s.Press("ctrl+pgup")
	s.Lacks("  app.conf")
}

func TestGoldenConflicts(t *testing.T) {
	device, web := host(t), host(t)
	for _, name := range []string{"app.conf", "backup.sh", "locked.txt"} {
		must(t, web.Create(t.Context(), "/srv/logs/"+name, 0o644, strings.NewReader("old")))
		must(t, web.SetModTime(t.Context(), "/srv/logs/"+name, when.AddDate(0, -1, 0)))
	}
	must(t, web.Mkdir(t.Context(), "/srv/logs/archive", 0o755))
	must(t, web.SetModTime(t.Context(), "/srv/logs/archive", when))
	var lists atomic.Int32
	web.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpList && name == "/srv/logs" {
			time.Sleep(20 * time.Millisecond) // long enough that the job ends on the screen first
			lists.Add(1)
		}
		return nil
	}
	s := sideBySide(t, hosts{"": device, "web1": web}, 80)
	s.Press("space", ">")
	s.WaitFor("The folder archive is there already.")
	s.Golden("conflict-folder-80-en")
	s.Wait(time.Second) // a question that comes up by itself takes no key at once
	// The job has listed the folder before it asked. The next list is the one after its end, which one Receive takes whole.
	before := lists.Load()
	s.Press("m")
	s.WaitFor("Done: copy archive")
	for lists.Load() == before {
		s.Receive()
	}
	// The files of one job go side by side and ask in any order, so the first one goes alone.
	s.Press("X", "down", "space", "down", "down")
	s.Command("language")
	s.Press(">")
	s.WaitFor("app.conf gibt es dort schon.")
	s.Golden("conflict-file-80-de")
	s.Wait(time.Second)
	s.Press("r")
	s.WaitFor("Fertig: Kopiere app.conf")
	s.Press("space", "up", "space", ">")
	s.WaitFor("gibt es dort schon.")
	s.Wait(time.Second)
	s.Press("a", "o")
	s.WaitFor("Fertig: Kopiere 2 Einträge")
	if read(t, web, "/srv/logs/app.conf") != "old" || len(read(t, web, "/srv/logs/app (2).conf")) != 1300 || len(read(t, web, "/srv/logs/locked.txt")) != 12 {
		t.Error("the answers did not count")
	}

	s.Command("language")
	s.Press("home", ">")
	s.WaitFor("The folder archive is there already.")
	s.Wait(time.Second)
	s.Press("esc")
	s.WaitFor("Stopped: copy archive")
}

// TestWorkWhileAJobRuns holds a copy up and uses the interface meanwhile.
func TestWorkWhileAJobRuns(t *testing.T) {
	device, web := host(t), host(t)
	hold := make(chan struct{})
	web.Before = func(ctx context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpCreate {
			select {
			case <-hold:
			case <-ctx.Done():
			}
		}
		return nil
	}
	s := sideBySide(t, hosts{"": device, "web1": web}, 100)
	s.Press("down", ">")
	s.WaitFor("jobs: 1, 0%")
	s.Press("home", "enter")
	s.Has("old.tar")
	s.Press("t", "g")
	s.Has("Go to path")
	s.Press("esc", "q")
	s.Has("Jobs are still running.", "copy app.conf to web1:/srv/logs")
	s.Press("esc")
	if s.Quit {
		t.Fatal("qfiles quit without a yes")
	}
	s.Click("jobs: 1")
	s.Has("running", "0 of 1 files, 0 B of 1.3 KiB", "/srv/data/app.conf")
	s.Press("x")
	s.WaitFor("Stopped: copy app.conf")
	close(hold)
	s.Press("s")
	s.WaitFor("Done: copy app.conf")
	s.Press("q")
	if !s.Quit {
		t.Error("qfiles still asks")
	}
}

func TestFailedJobStaysInTheHeader(t *testing.T) {
	web := host(t)
	web.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpCreate {
			return fsys.ErrPermission
		}
		return nil
	}
	s := sideBySide(t, hosts{"": host(t), "web1": web}, 100)
	s.Press("down", ">")
	s.WaitFor("Not complete: copy app.conf to web1:/srv/logs. The area Jobs shows why.")
	s.Press("home")
	s.Click("job failed")
	s.Has("/srv/data/app.conf: You have no permission for this.")
	s.Press("esc")
	s.Lacks("job failed")
}
