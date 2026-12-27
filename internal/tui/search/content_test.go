package search_test

import (
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/search"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// onDevice has some text in the folder /srv/app of this device, which qfiles searches itself.
func onDevice(t *testing.T) *memfs.FS {
	t.Helper()
	f, ctx := host(t), t.Context()
	must(t, f.Create(ctx, "/srv/app/notes.txt", 0o644, strings.NewReader("first\n\t\tthe Port is closed\nport port\n")))
	must(t, f.Create(ctx, "/srv/app/wide.txt", 0o644, strings.NewReader(strings.Repeat("x", 90)+" port after\n")))
	must(t, f.Create(ctx, "/srv/app/long.log", 0o644, strings.NewReader(strings.Repeat("nothing\n", 100_000)+"a port far down\n")))
	return f
}

func startContent(t *testing.T, f *memfs.FS, width int, kind tui.Kind, async bool) *tuitest.Screen {
	t.Helper()
	connect := func(context.Context, string) (fsys.FS, error) { return f, nil }
	files := tuitest.Store(t, t.TempDir())
	run := tuitest.New
	if async {
		run = tuitest.NewAsync
	}
	return run(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Kind: kind, Path: "/srv/app"}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: connect, View: files.FolderView, Journal: &fileops.Journal{}}),
		viewer.Area(viewer.Options{Connect: connect}),
		search.Area(search.Options{Connect: connect, Folder: folder.Kind, File: viewer.Kind}),
	}})
}

func TestGoldenContent(t *testing.T) {
	s := startContent(t, onDevice(t), 80, folder.Kind, false)
	s.Press("E")
	s.Golden("content-ask-80-en")
	s.Type("port")
	s.Press("tab")
	// Files are searched at the same time, so only the matches of one come in a fixed order.
	s.Type("notes*")
	s.Press("enter")
	s.Golden("content-80-en")
	s.Command("language")
	s.Golden("content-80-de")
	s = startContent(t, onDevice(t), 120, search.ContentKind, false)
	s.Type("far down")
	s.Press("enter")
	s.Golden("content-preview-120-en")
}

func TestOpeningMatches(t *testing.T) {
	s := startContent(t, onDevice(t), 80, folder.Kind, false)
	s.Press("E")
	s.Type("far down")
	s.Press("enter", "enter")
	s.Has("long.log", "a port far down", "100000  nothing")
	s.Lacks("matches: 1")
	s.Press("ctrl+pgup")
	s.Has("matches: 1 in files: 1", "100001 a port far down")
	s.Press("O")
	s.Has("> [ ]   long.log")
}

func TestContentOptions(t *testing.T) {
	s := startContent(t, onDevice(t), 80, search.ContentKind, false)
	s.Press("enter")
	s.Has("Type what to look for.")
	s.Type("PORT")
	s.Press("tab")
	s.Type("[")
	s.Has("This is no valid pattern.")
	s.Press("backspace")
	s.Type("*.txt !wide*")
	s.Press("enter")
	s.Has("matches: 2", "*.txt !wide*")
	s.Press("/", "tab", "tab", "right", "space", "ctrl+s")
	s.Has("matches: 0", "match case")
	s.Press("/")
	s.Type("(x")
	s.Press("tab", "tab", "space", "ctrl+s")
	s.Has("The expression is not valid")
	s.Press("/", "esc", "I", ".")
	s.Has("with hidden ones", "with ignored ones")
}

func TestContentOfHostWithoutCommands(t *testing.T) {
	f := onDevice(t)
	connect := func(context.Context, string) (fsys.FS, error) { return f, nil }
	s := tuitest.New(t, tuitest.Plain, 80, 24, tui.Options{Store: tuitest.Store(t, t.TempDir()), Start: tui.Target{Kind: search.ContentKind, Host: "web1", Path: "/srv/app"},
		Areas: []func(*tui.Shell) tui.Area{search.Area(search.Options{Connect: connect, Folder: "folder", File: viewer.Kind}), viewer.Area(viewer.Options{Connect: connect})}})
	s.Type("port")
	s.Press("enter")
	s.Has("This host cannot search.")
}

func TestStoppingContent(t *testing.T) {
	f := onDevice(t)
	f.Before = func(ctx context.Context, op fsys.Op, name string) error {
		if op == fsys.OpOpen && name == "/srv/app/wide.txt" {
			<-ctx.Done()
		}
		return nil
	}
	s := startContent(t, f, 80, search.ContentKind, true)
	s.Type("port")
	s.Press("enter")
	s.WaitFor("notes.txt")
	s.Press("esc")
	s.Has("stopped, not everything was searched", "notes.txt")
}
