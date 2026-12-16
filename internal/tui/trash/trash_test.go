package trash_test

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/trash"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

const bin = memfs.HomeDir + "/.local/share/Trash"

// host has a folder /srv with three entries, and two in the trash from long ago.
func host(t *testing.T) *memfs.FS {
	t.Helper()
	f, ctx := memfs.New(), t.Context()
	old := time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)
	for _, dir := range []string{"/srv", "/srv/logs", memfs.HomeDir + "/.local", memfs.HomeDir + "/.local/share", bin, bin + "/files", bin + "/info", bin + "/files/logs.2"} {
		must(t, f.Mkdir(ctx, dir, 0o700))
	}
	write := func(name, text string) {
		must(t, f.Create(ctx, name, 0o640, strings.NewReader(text)))
		must(t, f.SetModTime(ctx, name, old))
	}
	write("/srv/app.conf", "a=1")
	write("/srv/backup.sh", "exit 0")
	write(bin+"/files/notes.txt", strings.Repeat("x", 5000))
	write(bin+"/info/notes.txt.trashinfo", "[Trash Info]\nPath=/srv/notes.txt\nDeletionDate=2026-06-01T10:00:00\n")
	write(bin+"/info/logs.2.trashinfo", "[Trash Info]\nPath=/srv/logs\nDeletionDate=2026-06-02T11:30:00\n")
	write(bin+"/files/stray", "?")
	must(t, f.SetModTime(ctx, "/srv/logs", old))
	return f
}

func start(t *testing.T, f *memfs.FS, width int, at tui.Target) *tuitest.Screen {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	must(t, files.FolderView.Update(func(v *store.FolderView) error { v.Preview = false; return nil }))
	connect := func(context.Context, string) (fsys.FS, error) { return f, nil }
	queue := &jobs.Queue{}
	return tuitest.New(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: at, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}, Jobs: queue}),
		trash.Area(trash.Options{Connect: connect, Jobs: queue}), jobstab.Area(queue), viewer.Area(viewer.Options{Connect: connect})}})
}

var srv = tui.Target{Path: "/srv"}

func there(t *testing.T, f *memfs.FS, name string) bool {
	t.Helper()
	_, err := f.Lstat(t.Context(), name)
	return err == nil
}

func TestGoldenDeleteAndUndo(t *testing.T) {
	f := host(t)
	s := start(t, f, 100, srv)
	s.Press("down", "d")
	s.WaitFor("Done: delete app.conf")
	for strings.Contains(s.Text(), "  app.conf ") {
		s.Receive()
	}
	s.Has("> [ ]   backup.sh")
	s.Press("delete")
	s.WaitFor("Done: delete backup.sh")
	for strings.Contains(s.Text(), "  backup.sh ") {
		s.Receive()
	}
	s.Press("ctrl+z")
	s.Has("Undo the last operation: delete backup.sh?", "It goes back to /srv.")
	s.Golden("undo-100-en")
	s.Press("y")
	s.WaitFor("Done: undo: delete backup.sh")
	s.Press("alt+z", "y")
	s.WaitFor("Done: undo: delete app.conf")
	s.WaitFor("  app.conf ")
	s.Press("alt+z")
	s.Has("There is nothing to undo.")
	if !there(t, f, "/srv/app.conf") || !there(t, f, "/srv/backup.sh") {
		t.Error("the files did not come back")
	}
}

func TestGoldenNoTrashAsks(t *testing.T) {
	f := host(t)
	f.Before = func(_ context.Context, op fsys.Op, name string) error {
		if op == fsys.OpCreate {
			return fsys.ErrNoSpace
		}
		return nil
	}
	s := start(t, f, 80, srv)
	s.Press("down", "space", "down", "space", "d")
	s.WaitFor("2 entries cannot go to the trash. The disk is full.")
	s.Golden("forgood-80-en")
	s.Wait(time.Second)
	s.Press("esc")
	s.WaitFor("Stopped: delete 2 entries")
	if !there(t, f, "/srv/app.conf") || !there(t, f, "/srv/backup.sh") {
		t.Fatal("deleted without a yes")
	}
	s.Press("home", "down", "d")
	s.WaitFor("app.conf cannot go to the trash.")
	s.Wait(time.Second)
	s.Press("y")
	s.WaitFor("Done: delete app.conf")
	if there(t, f, "/srv/app.conf") {
		t.Error("the file is still there")
	}
	s.Press("alt+z")
	s.Has("Nothing of it can come back.")
}

func TestGoldenTrash(t *testing.T) {
	for _, width := range []int{60, 80, 120} {
		s := start(t, host(t), width, srv)
		s.Command("trash")
		s.Press("space")
		s.Golden(map[int]string{60: "list-60-en", 80: "list-80-en", 120: "list-120-en"}[width])
		s.Command("language")
		s.Golden(map[int]string{60: "list-60-de", 80: "list-80-de", 120: "list-120-de"}[width])
	}
}

func TestRestoreAndEmpty(t *testing.T) {
	f := host(t)
	s := start(t, f, 100, srv)
	s.Command("trash")
	s.Press("down", "b")
	s.WaitFor("Done: restore notes.txt")
	for strings.Contains(s.Text(), "5 KiB") {
		s.Receive()
	}
	if info, err := f.Lstat(t.Context(), "/srv/notes.txt"); err != nil || info.Mode != fs.FileMode(0o640) || info.Size != 5000 {
		t.Errorf("got %+v, %v", info, err)
	}
	s.Press("home", "b")
	s.WaitFor("The folder logs is there already.")
	s.Has("rename")
	s.Lacks("merge", "replace")
	s.Wait(time.Second)
	s.Press("r")
	s.WaitFor("Done: restore logs")
	if !there(t, f, "/srv/logs (2)") {
		t.Error("the folder did not come back")
	}
	for strings.Contains(s.Text(), "logs/") {
		s.Receive()
	}
	s.Press("b")
	s.WaitFor("Not complete: restore stray")
	s.Press("E")
	s.Has("Empty the trash, with stray on this device?", "This cannot be undone.")
	s.Press("esc")
	if !there(t, f, bin+"/files/stray") {
		t.Fatal("emptied without a yes")
	}
	s.Press("E", "y")
	s.WaitFor("The trash is empty.")
	if there(t, f, bin+"/files/stray") {
		t.Error("the entry is still there")
	}
}

// asRoot lets the trash of root be read only while open is set.
type asRoot struct {
	*memfs.FS
	open bool
}

func (a *asRoot) Can(c fsys.Capability) bool { return c == fsys.CanRoot || a.FS.Can(c) }

func (a *asRoot) Lstat(ctx context.Context, name string) (fsys.Info, error) {
	info, err := a.FS.Lstat(ctx, name)
	if strings.HasPrefix(name, "/root") {
		info.UID = 0
		if !fsys.WithRoot(ctx) || !a.open {
			return info, &fsys.Error{Op: fsys.OpLstat, Path: name, Kind: fsys.ErrPermission}
		}
	}
	return info, err
}

func TestTrashOfRootShowsWhileSudoIsOpen(t *testing.T) {
	f, ctx := &asRoot{FS: host(t), open: true}, t.Context()
	at := ""
	for _, name := range []string{"root", ".local", "share", "Trash", "files"} {
		at += "/" + name
		must(t, f.Mkdir(ctx, at, 0o700))
	}
	must(t, f.Mkdir(ctx, "/etc", 0o755))
	must(t, f.Create(ctx, "/etc/passwd", 0o644, strings.NewReader("root:x:0:0:root:/root:/bin/sh\n")))
	must(t, f.Create(ctx, at+"/secret", 0o600, strings.NewReader("x")))
	s := tuitest.New(t, tuitest.Plain, 100, 24, tui.Options{Store: tuitest.Store(t, t.TempDir()), Start: tui.Target{Kind: trash.Kind}, Areas: []func(*tui.Shell) tui.Area{
		trash.Area(trash.Options{Connect: func(context.Context, string) (fsys.FS, error) { return f, nil }, Jobs: &jobs.Queue{}, Root: func(string) bool { return f.open }}),
		folder.Area(folder.Options{})}})
	s.Has("secret", "notes.txt")
	f.open = false
	s.Press("down")
	s.Lacks("secret")
	s.Has("notes.txt")
}

func TestTrashIsThatOfTheLastTab(t *testing.T) {
	s := start(t, host(t), 100, srv)
	s.Press("g", "end")
	for range len("/srv/") {
		s.Press("backspace")
	}
	s.Type("web1:/srv")
	s.Press("enter")
	s.Command("trash")
	s.Has("Trash: web1")
	s.Press("esc", "b")
	s.Command("trash")
	s.Has("Trash: this device")
}
