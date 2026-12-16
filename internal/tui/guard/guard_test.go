package guard_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/guard"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	guardtab "github.com/castrowithcee/qatlas-files/internal/tui/guard"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

func TestGoldenWarning(t *testing.T) {
	f, ctx := memfs.New(), t.Context()
	if err := f.Mkdir(ctx, "/etc", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.conf", "b.conf"} {
		if err := f.Create(ctx, "/etc/"+name, 0o644, strings.NewReader("x")); err != nil {
			t.Fatal(err)
		}
		if err := f.SetModTime(ctx, "/etc/"+name, time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)); err != nil {
			t.Fatal(err)
		}
	}
	there := func(name string) bool { _, err := f.Lstat(ctx, "/etc/"+name); return err == nil }
	k, files, queue := guard.New(), tuitest.Store(t, t.TempDir()), &jobs.Queue{}
	guarded := k.FS("", f)
	connect := func(context.Context, string) (fsys.FS, error) { return guarded, nil }
	// A question waits for its answer, so commands run beside the test.
	s := tuitest.NewAsync(t, tuitest.Plain, 80, 24, tui.Options{Store: files, Start: tui.Target{Path: "/etc"}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}, Jobs: queue}), guardtab.Area(k),
		jobstab.Area(queue), viewer.Area(viewer.Options{Connect: connect})}})
	s.WaitFor("b.conf")
	// The names show before the folder is read to its end.
	for strings.Contains(s.Text(), "so far") {
		s.Receive()
	}
	s.Press("d")
	s.WaitFor("This changes something in /etc")
	s.Golden("warning-80-en")
	s.Wait(time.Second)
	s.Press("esc")
	s.WaitFor("Stopped: delete a.conf")
	if !there("a.conf") {
		t.Fatal("deleted after a no")
	}
	s.Press("home", "n")
	s.Type("new")
	s.Press("enter")
	s.WaitFor("This changes something in /etc")
	s.Command("language")
	s.Wait(time.Second)
	s.Press("esc")
	s.WaitFor("Nothing was changed.")
	if there("new") {
		t.Fatal("created after a no")
	}
	s.WaitFor("[ ]   a.conf")
	s.Press("home", "d")
	s.WaitFor("This changes something in /etc")
	s.Wait(time.Second)
	s.Press("w")
	s.WaitFor("Done: delete a.conf")
	s.WaitFor("> [ ]   b.conf")
	s.Press("d")
	s.WaitFor("Done: delete b.conf")
	if there("a.conf") || there("b.conf") {
		t.Error("the files are still there")
	}
}
