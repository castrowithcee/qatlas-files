package folder_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/settings"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// hosts are the hosts of a test by name, "" for this device.
type hosts map[string]*memfs.FS

func (h hosts) connect(_ context.Context, name string) (fsys.FS, error) {
	if f := h[name]; f != nil {
		return archive.New(f), nil
	}
	return nil, &fsys.Error{Op: fsys.OpHome, Path: name, Kind: fsys.ErrDisconnected}
}

// when is the time of every file of a test.
var when = time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// host has the folders /srv/data and /srv/logs, and a user who is told apart from the owner of nothing.
func host(t *testing.T) *memfs.FS {
	t.Helper()
	f, ctx := memfs.New(), t.Context()
	f.Command = func(_ context.Context, cmd fsys.Command) (int, error) {
		if cmd.Stdout != nil {
			fmt.Fprintf(cmd.Stdout, "%d\n%d 4\n", memfs.UID, memfs.GID)
		}
		return 0, nil
	}
	for _, dir := range []string{"/srv", "/srv/data", "/srv/data/archive", "/srv/data/.cache", "/srv/logs"} {
		must(t, f.Mkdir(ctx, dir, 0o755))
	}
	add := func(name string, size int, mode fs.FileMode) {
		must(t, f.Create(ctx, name, 0o644, strings.NewReader(strings.Repeat("x", size))))
		must(t, f.Chmod(ctx, name, mode))
	}
	add("/srv/data/app.conf", 1300, 0o644)
	add("/srv/data/backup.sh", 220, 0o755)
	add("/srv/data/locked.txt", 12, 0o444)
	add("/srv/data/.env", 30, 0o600)
	add("/srv/data/report 2026.csv", 2<<20, 0o640)
	add("/srv/data/archive/old.tar", 5000, 0o644)
	add("/srv/logs/syslog", 700, 0o640)
	must(t, f.Symlink(ctx, "/srv/logs", "/srv/data/logs"))
	for _, name := range []string{"/srv/data/app.conf", "/srv/data/backup.sh", "/srv/data/locked.txt", "/srv/data/.env", "/srv/data/report 2026.csv",
		"/srv/data/archive", "/srv/data/.cache", "/srv/logs", "/srv/logs/syslog", "/srv/data", "/srv"} {
		must(t, f.SetModTime(ctx, name, when))
	}
	return f
}

type screen struct {
	*tuitest.Screen
	files   *store.Store
	journal *fileops.Journal
}

func start(t *testing.T, h hosts, width, height int, at tui.Target) screen {
	t.Helper()
	return startIn(t, h, tuitest.Store(t, t.TempDir()), width, height, at)
}

func startIn(t *testing.T, h hosts, files *store.Store, width, height int, at tui.Target) screen {
	t.Helper()
	return startAt(t, tuitest.Plain, h, files, width, height, at)
}

func startAt(t *testing.T, term tui.Terminal, h hosts, files *store.Store, width, height int, at tui.Target) screen {
	t.Helper()
	journal, queue := &fileops.Journal{}, &jobs.Queue{}
	return screen{tuitest.New(t, term, width, height, optionsWith(h, files, at, journal, queue)), files, journal}
}

func optionsFor(h hosts, files *store.Store, at tui.Target) tui.Options {
	return optionsWith(h, files, at, &fileops.Journal{}, &jobs.Queue{})
}

func optionsWith(h hosts, files *store.Store, at tui.Target, journal *fileops.Journal, queue *jobs.Queue) tui.Options {
	return tui.Options{Store: files, Start: at,
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: h.connect, View: files.FolderView, Projects: projects.Pins{Files: files}, Journal: journal, Jobs: queue}), jobstab.Area(queue), viewer.Area(viewer.Options{Connect: h.connect}), editor.Area(editor.Options{Connect: h.connect}), settings.Area(files, false)}}
}

var data = tui.Target{Path: "/srv/data"}

func TestGoldenFolders(t *testing.T) {
	// A link shows the time it was made at, so the screens go without one.
	device, web := host(t), host(t)
	must(t, device.Remove(t.Context(), "/srv/data/logs"))
	for _, width := range []int{60, 80, 120, 200} {
		s := start(t, hosts{"": device, "web1": web}, width, 24, data)
		s.Press("down", "space", "down", "down")
		s.Golden(fmt.Sprintf("one-%d-en", width))
		s.Press("D", "g", "end")
		for range len("/srv/data/") {
			s.Press("backspace")
		}
		s.Type("web1:/srv")
		s.Press("enter")
		s.Golden(fmt.Sprintf("two-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("two-%d-de", width))
		s.Press("D")
		s.Golden(fmt.Sprintf("one-%d-de", width))
	}
	s := start(t, hosts{"": device}, 80, 24, data)
	s.Press("g")
	s.Golden("path-80-en")
	s.Press("esc")
	s.Command("columns")
	s.Golden("columns-80-en")
	s = start(t, hosts{"": host(t)}, 80, 24, tui.Target{Host: "gone", Path: "/srv"})
	s.Golden("unreachable-80-en")
}

func TestMovingAround(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 100, 24, data)
	s.Press("enter")
	s.Has("old.tar")
	s.Press("backspace")
	s.Has("> [ ]   archive/", "app.conf")
	s.Press("u")
	s.Has("> [ ]   data/")
	s.Press("b")
	s.Has("> [ ]   archive/")
	s.Press("b")
	s.Has("old.tar")
	s.Press("]")
	s.Has("> [ ]   archive/")
	s.Press("alt+left")
	s.Has("old.tar")
	s.Click("srv")
	s.Has("> [ ]   data/")
	s.Press("u", "u")
	s.Has("There is no folder above this one.")
}

func TestLinksAndFiles(t *testing.T) {
	f := host(t)
	must(t, f.Symlink(t.Context(), "/nowhere", "/srv/logs/broken"))
	s := start(t, hosts{"": f}, 100, 24, tui.Target{Path: "/srv/data/logs"})
	s.Has("syslog")
	s.Press("enter")
	s.Has("It does not exist.")
	s.Press("down", "enter")
	s.Has("this device /srv/data/logs/syslog", "xxxx")

	s = start(t, hosts{"": f}, 100, 24, tui.Target{Path: "/srv/data/locked.txt"})
	s.Has("> [ ] r locked.txt")
	s.Press("up")
	s.Has("> [ ]   backup.sh")
	s.Press("home", "down", "down", "down")
	s.Has("> [ ] r locked.txt")
	s.Press("down", "enter")
	s.Has("syslog", "data / logs")
	s.Press("u")
	s.Has("> [ ]   logs -> /srv/logs")
}

func TestNewTabOpensTheMarkedEntry(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 100, 24, data)
	s.Press("t")
	s.Has("old.tar")
	s.Press("ctrl+pgup", "down", "t")
	s.Has("> [ ]   app.conf")
}

func TestNamesWithBackslash(t *testing.T) {
	f := host(t)
	name := `/srv/a\x2d⧵␛b`
	must(t, f.Mkdir(t.Context(), name, 0o755))
	must(t, f.Mkdir(t.Context(), name+`/in\side`, 0o755))
	s := start(t, hosts{"": f}, 100, 24, tui.Target{Path: "/srv"})
	s.Press("enter", "enter")
	s.Has("This folder is empty.")
	s.Press("u", "u")
	s.Has("> [ ]   a⧵x2d␛⧵␛␛b/")
}

func TestViewSurvivesARestart(t *testing.T) {
	files, h := tuitest.Store(t, t.TempDir()), hosts{"": host(t)}
	s := startIn(t, h, files, 120, 24, data)
	s.Lacks(".env")
	s.Press(".")
	s.Command("sort")
	s.Command("reverse order")
	s.Command("folders first")
	s.Press("i")
	s.Command("columns")
	s.Press("space")
	s.Command("columns")
	s.Has(".env", "sort: size", "descending", "[ ] folders first")
	s.Lacks("Kind", " Size")
	again := startIn(t, h, files, 120, 24, data)
	again.Has(".env", "sort: size", "descending", "[ ] folders first")
	again.Lacks("Kind", " Size")
	again.Press("i")
	again.Has("Kind")
	again.Lacks("wide enough")
	narrow := startIn(t, h, files, 80, 24, data)
	narrow.Press("i", "i")
	narrow.Has("wide enough")
}

func TestSelectionAcrossFolders(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 100, 24, data)
	s.Press("down", "space")
	s.Has("1 selected, 1.3 KiB")
	s.Press("home", "enter", "space")
	s.Has("2 selected, 6.2 KiB")
	s.Command("language")
	s.Has("2 ausgewählt, 6.2 KiB", "[x]   old.tar")
	s.Command("language")
	s.Press("u", "space")
	s.Has("3 selected, 6.2 KiB without the content of folders (1)", "[x]   app.conf")
	s.Press("home", "-", "down", "-")
	s.Has("selected, ", "• clear selection •")
	s.Press("esc")
	s.Lacks("selected, ", "• clear selection •")
	s.Has("this device / srv / data")
	s.Press("space")
	s.Click("clear selection")
	s.Lacks("selected, ")
	s.Press("space", "down", "-", "esc")
	s.Has("selected, ") // the range ends first
	s.Press("esc", "esc")
	s.Has("> [ ]   data/")
	s.Press("enter")
	s.Press("home", "down", "-", "down", "-")
	s.Has("2 selected, 1.5 KiB")
}

func TestTwoFoldersOnTwoHosts(t *testing.T) {
	web := host(t)
	s := start(t, hosts{"": host(t), "web1": web}, 120, 24, data)
	s.Press("D")
	if n := strings.Count(s.Text(), "app.conf"); n != 2 {
		t.Fatalf("the second folder does not start at the place of the first:\n%s", s.Text())
	}
	s.Press("g", "end")
	for range len("/srv/data/") {
		s.Press("backspace")
	}
	s.Type("web1:/srv/logs")
	s.Press("enter")
	s.Has("web1 / srv / logs", "syslog", "this device / srv / data", "Copies and moves go here")
	s.Press("tab", "space")
	s.Has("1 selected, 0 B")
	// The click goes to the folder it hits, and one alone only marks.
	s.Click("syslog")
	s.Click("syslog")
	s.Lacks("web1 /srv/logs/syslog")
	s.DoubleClick("syslog")
	s.Has("web1 /srv/logs/syslog")
	s.Press("ctrl+pgup", "b")
	s.Has("this device / srv / data")
	s.Press("D")
	s.Lacks("Copies and moves go here")
}

func TestBackToAFolderOnAnotherHost(t *testing.T) {
	s := start(t, hosts{"": host(t), "web1": host(t)}, 100, 24, tui.Target{Host: "web1", Path: "/srv"})
	s.Press("down", "space", "g", "end")
	for range len("web1:/srv/") {
		s.Press("backspace")
	}
	s.Type("/srv/data")
	s.Press("enter")
	s.Has("this device / srv / data", "0 selected")
	s.Press("b")
	s.Has("web1 / srv", "> [ ]   logs/")
	s.Press("]")
	s.Has("this device / srv / data")
}

func TestNamesNeverControlTheTerminal(t *testing.T) {
	f := host(t)
	must(t, f.Mkdir(t.Context(), "/srv/a\x1b]0;owned\a\n", 0o755))
	s := start(t, hosts{"": f}, 120, 24, tui.Target{Path: "/srv"})
	for range 2 {
		for _, bad := range []string{"\x1b]0;", "\a"} {
			if strings.Contains(s.View(), bad) {
				t.Errorf("the screen holds %q", bad)
			}
		}
		s.Has("owned")
		s.Press("enter") // now the name stands in the path and in the title of the tab
	}
}

func TestPathSuggestions(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 100, 24, data)
	s.Press("g")
	s.Type("a")
	s.Has("/srv/data/app.conf", "/srv/data/archive")
	s.Press("down", "down", "enter")
	s.Has("/srv/data/archive/old.tar")
	s.Press("enter")
	s.Has("data / archive", "old.tar")
	s.Press("g")
	s.Type("missing")
	s.Press("enter")
	s.Has("It does not exist.", "old.tar")
}

func TestDeniedFolderSaysWhy(t *testing.T) {
	f := host(t)
	must(t, f.Mkdir(t.Context(), "/srv/secret", 0o755))
	must(t, f.Chmod(t.Context(), "/srv/secret", 0))
	s := start(t, hosts{"": f}, 100, 24, tui.Target{Path: "/srv"})
	s.Press("end", "enter")
	s.Has("You have no permission", "srv / secret")
	s.Press("esc")
	s.Has("> [ ] r secret/")
}

// TestSlowHost proves that a host that does not answer holds up no other tab and no key, and that the wait can be
// ended.
func TestSlowHost(t *testing.T) {
	slow := host(t)
	waiting := make(chan struct{}, 8)
	slow.Before = func(ctx context.Context, op fsys.Op, path string) error {
		if op != fsys.OpList {
			return nil
		}
		waiting <- struct{}{}
		<-ctx.Done()
		return context.Cause(ctx)
	}
	files := tuitest.Store(t, t.TempDir())
	h := hosts{"": host(t), "slow": slow}
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, tui.Options{Store: files, Start: tui.Target{Host: "slow", Path: "/srv/data"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: h.connect, View: files.FolderView})}})
	s.WaitFor("Loading")
	<-waiting
	s.Press("g", "end")
	for range len("slow:/srv/data/") {
		s.Press("backspace")
	}
	s.Press("esc", "D")
	s.Press("g", "end")
	for range len("slow:/srv/data/") {
		s.Press("backspace")
	}
	s.Type("/srv/logs")
	s.Press("enter")
	s.WaitFor("syslog")
	s.Has("Loading")
	s.Press("tab", "esc")
	s.Has("Stopped.")
}

// TestLastLinkWins opens a link while the host still looks where another one leads.
func TestLastLinkWins(t *testing.T) {
	f := host(t)
	must(t, f.Symlink(t.Context(), "/srv/data", "/srv/first"))
	must(t, f.Symlink(t.Context(), "/srv/logs", "/srv/second"))
	var first atomic.Bool
	waiting := make(chan struct{})
	f.Before = func(ctx context.Context, op fsys.Op, path string) error {
		if op == fsys.OpStat && path == "/srv/first" && first.CompareAndSwap(false, true) {
			close(waiting)
			<-ctx.Done()
		}
		return ctx.Err()
	}
	files := tuitest.Store(t, t.TempDir())
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, tui.Options{Store: files, Start: tui.Target{Path: "/srv"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: hosts{"": f}.connect, View: files.FolderView})}})
	s.WaitFor("second")
	for strings.Contains(s.Text(), " stop ") {
		s.Receive()
	}
	s.Press("end", "up", "enter")
	<-waiting
	s.Press("down", "enter")
	s.WaitFor("syslog")
	s.Has("srv / second")
}

func TestLargeFolderIsUsableWhileItLoads(t *testing.T) {
	const entries = 100_000
	f := host(t)
	names := make([]string, entries)
	for i := range names {
		names[i] = fmt.Sprintf("file-%06d", i)
	}
	must(t, f.Mkdir(t.Context(), "/srv/many", 0o755))
	must(t, f.Fill("/srv/many", names))
	half, parts := make(chan struct{}), 0
	f.Before = func(ctx context.Context, op fsys.Op, path string) error {
		if op != fsys.OpList || path != "/srv/many" {
			return nil
		}
		if parts++; parts != 100 {
			return nil
		}
		select {
		case <-half:
			return nil
		case <-ctx.Done():
			return errors.New("not asked for the rest")
		}
	}
	files := tuitest.Store(t, t.TempDir())
	s := tuitest.NewAsync(t, tuitest.Plain, 100, 24, tui.Options{Store: files, Start: tui.Target{Path: "/srv/many"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: hosts{"": f}.connect, View: files.FolderView})}})
	s.WaitFor("so far")
	s.Press("down", "down", "space", "/")
	s.Type("file-00002")
	s.Press("enter", "end")
	s.Has("> [ ]   file-000029", "so far", "1 selected")
	close(half)
	for strings.Contains(s.Text(), "so far") {
		s.Receive()
	}
	s.Has("> [ ]   file-000029")
	s.Press("esc", "end")
	s.Has("> [ ]   file-099999", "1 selected")
}
