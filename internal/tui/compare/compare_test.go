package compare_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/compare"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

type hosts map[string]*memfs.FS

func (h hosts) connect(_ context.Context, name string) (fsys.FS, error) {
	if f := h[name]; f != nil {
		return f, nil
	}
	return nil, &fsys.Error{Op: fsys.OpHome, Path: name, Kind: fsys.ErrDisconnected}
}

func host(t *testing.T, files map[string]string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/etc", 0o755))
	for name, text := range files {
		put(t, f, name, text)
	}
	return f
}

func put(t *testing.T, f *memfs.FS, name, text string) {
	t.Helper()
	must(t, f.Create(t.Context(), "/etc/"+name, 0o644, strings.NewReader(text)))
	must(t, f.SetModTime(t.Context(), "/etc/"+name, time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)))
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// start compares the file app.conf of this device with a file of web1.
func start(t *testing.T, h hosts, width int, now string) *tuitest.Screen {
	t.Helper()
	s, all := open(t, h, width, tuitest.New)
	s.Run(all.Files(fsys.Location{Path: "/etc/app.conf"}, fsys.Location{Host: "web1", Path: "/etc/" + now}))
	return s
}

// open shows the folder /etc of this device.
func open(t *testing.T, h hosts, width int, start func(*testing.T, tui.Terminal, int, int, tui.Options) *tuitest.Screen) (*tuitest.Screen, *compare.Comparisons) {
	t.Helper()
	files := tuitest.Store(t, t.TempDir())
	shelf := &folder.Shelf{}
	all := compare.New(h.connect, shelf)
	s := start(t, tuitest.Plain, width, 24, tui.Options{Store: files, Start: tui.Target{Path: "/etc"}, Areas: []func(*tui.Shell) tui.Area{
		folder.Area(folder.Options{Connect: h.connect, View: files.FolderView, Compare: all.Files, CompareFolders: all.Folders, Shelf: shelf, Jobs: &jobs.Queue{}}),
		all.Area,
		viewer.Area(viewer.Options{Connect: h.connect}),
	}})
	return s, all
}

func config(change ...string) string {
	text := ""
	for i := range 60 {
		text += fmt.Sprintf("key%d = %d\n", i+1, i*i)
	}
	return strings.NewReplacer(change...).Replace(text)
}

func TestGoldenCompare(t *testing.T) {
	h := hosts{"": host(t, map[string]string{"app.conf": config()}),
		"web1": host(t, map[string]string{"app.conf": config("key5 = 16", "key5 = 17\nextra = \x1b[31m", "key40 = 1521\n", "", "key60 = 3481\n", "key60 = 3481")})}
	for _, width := range []int{60, 120} {
		s := start(t, h, width, "app.conf")
		s.Golden(fmt.Sprintf("lines-%d-en", width))
		s.Command("language")
		s.Golden(fmt.Sprintf("lines-%d-de", width))
	}
}

func TestMoving(t *testing.T) {
	h := hosts{"": host(t, map[string]string{"app.conf": config()}),
		"web1": host(t, map[string]string{"app.conf": config("key5 = 16", "key5 = 17", "key40 = 1521\n", "")})}
	s := start(t, h, 80, "app.conf")
	at := func(want string) {
		t.Helper()
		for line := range strings.SplitSeq(s.Text(), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), ">") {
				if !strings.Contains(line, want) {
					t.Errorf("the mark is on %q, want %q", line, want)
				}
				return
			}
		}
		t.Errorf("no mark on\n%s", s.Text())
	}
	at("-key5 = 16")
	s.Press("]")
	at("-key40 = 1521")
	s.Press("]")
	at("-key5 = 16")
	s.Press("[")
	at("-key40 = 1521")
	s.Press("/")
	s.Type("KEY6")
	s.Press("enter")
	at("key6 = 25")
	s.Has("next match")
	s.Press("/")
	s.Type("nowhere")
	s.Press("enter")
	s.Has("Nothing found for “nowhere”.")
	s.Press("esc", "]")
	at("-key40 = 1521")

	must(t, h["web1"].Remove(t.Context(), "/etc/app.conf"))
	s.Press("R")
	s.Has("web1: /etc/app.conf:", "tries again")
	put(t, h["web1"], "app.conf", config())
	s.Press("R")
	s.Has("The files are the same.")
	s.Press("]")
	s.Has("There are no lines that differ.")
}

func TestWhatHasNoLines(t *testing.T) {
	web := host(t, map[string]string{"crlf": "a\r\nb\r\n", "bom": "\xef\xbb\xbfa\nb\n", "binary": "a\x00", "empty": ""})
	must(t, web.Mkdir(t.Context(), "/etc/folder", 0o755))
	h := hosts{"": host(t, map[string]string{"app.conf": "a\nb\n"}), "web1": web}
	for name, want := range map[string][]string{
		"crlf":   {"The lines are the same.", "The line endings differ: LF and CRLF."},
		"bom":    {"The lines are the same.", "Only the second file starts with a byte order mark"},
		"binary": {"The files differ. The first difference is at byte 1 (0x1)."},
		"empty":  {"-a", "-b"},
		"folder": {"web1: /etc/folder: This is no file."},
		"gone":   {"web1: /etc/gone:"},
	} {
		start(t, h, 100, name).Has(want...)
	}
}

func TestChoosingInAFolder(t *testing.T) {
	device := host(t, map[string]string{"app.conf": "a\n", "other.conf": "b\n"})
	must(t, device.Mkdir(t.Context(), "/etc/dir", 0o755))
	s := start(t, hosts{"": device, "web1": host(t, map[string]string{"app.conf": "a\n"})}, 120, "app.conf")
	s.Has("The files are the same.")
	s.Press("ctrl+]", "end", "=")
	s.Has("Select two files or two folders to compare")
	s.Press("home", "space", "down", "space", "=")
	s.Has("A file cannot be compared with a folder.")
	s.Press("home", "space", "end", "space", "=")
	s.Has("- this device: /etc/app.conf", "+ this device: /etc/other.conf")
	s.Press("ctrl+]", "esc", "D", "=")
	s.Has("Both sides show the same folder.")
	s.Press("end", "space", "tab", "home", "down", "space", "=")
	s.Has("- this device: /etc/other.conf", "+ this device: /etc/app.conf")
}
