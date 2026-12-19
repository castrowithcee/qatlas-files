package viewer_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/editor"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const config = `# Where the service listens.
listen:
  host: "127.0.0.1"
  port: 8080
paths: [/srv/data, /srv/logs] # a comment at the end of a line that goes on beyond the right edge of most terminals
`

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func device(t *testing.T, files map[string]string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	for name, content := range files {
		must(t, f.Create(t.Context(), name, 0o644, strings.NewReader(content)))
		must(t, f.SetModTime(t.Context(), name, time.Date(2026, 5, 17, 9, 30, 0, 0, time.Local)))
	}
	return f
}

func options(files fsys.FS, name string) tui.Options {
	connect := func(context.Context, string) (fsys.FS, error) { return files, nil }
	return tui.Options{Start: tui.Target{Kind: viewer.Kind, Path: name},
		Areas: []func(*tui.Shell) tui.Area{viewer.Area(viewer.Options{Connect: connect, Every: time.Millisecond})}}
}

func show(t *testing.T, files fsys.FS, name string, width, height int) *tuitest.Screen {
	t.Helper()
	return tuitest.New(t, tuitest.Plain, width, height, options(files, name))
}

func lines(from, to int) string {
	var b strings.Builder
	for i := from; i <= to; i++ {
		fmt.Fprintf(&b, "line %d of the log\n", i)
	}
	return b.String()
}

func TestGolden(t *testing.T) {
	var raw strings.Builder
	for i := range 300 {
		raw.WriteByte(byte(i))
	}
	f := device(t, map[string]string{"/app.yaml": config, "/data.bin": raw.String()})
	for _, width := range []int{60, 80, 120} {
		s := show(t, f, "/app.yaml", width, 20)
		s.Golden(fmt.Sprintf("text-%d-en", width))
		s.Press("w", "i")
		s.Command("language")
		s.Golden(fmt.Sprintf("text-%d-de", width))
		show(t, f, "/data.bin", width, 20).Golden(fmt.Sprintf("bytes-%d-en", width))
	}
	s := tuitest.New(t, tui.Terminal{Profile: 3, Charset: 1}, 80, 20, options(f, "/app.yaml"))
	s.Press("/")
	s.Type("srv")
	s.Press("enter")
	s.Golden("search-80-color")
	s = show(t, f, "/app.yaml", 80, 20)
	s.Press("g")
	s.Type("12x")
	s.Golden("place-80-en")
}

func TestMoving(t *testing.T) {
	s := show(t, device(t, map[string]string{"/log": lines(1, 100_000)}), "/log", 80, 20)
	s.Has("    1  line 1 of", "0 %")
	s.Press("down", "down")
	s.Lacks(" 2  line 2 of")
	s.Has(" 3  line 3 of")
	s.Press("up", "up", "up", "pgdown", "pgup")
	s.Has("    1  line 1 of")
	s.Press("end")
	s.Has("line 100000 of", "100 %")
	s.Lacks("100000  line")
	for range 3000 {
		s.Press("pgup")
	}
	s.Has("line 69990 of")
	s.Press("home")
	s.Has("    1  line 1 of")
	s.Press("g")
	s.Type("50%")
	s.Press("enter")
	s.Has("50 %", "line 50253 of")
	s.Press("H")
	s.Has("6c 69 6e 65") // "line"
	s.Press("g")
	s.Type("0x100")
	s.Press("enter")
	s.Has("00000100 ")
	s.Lacks("000000f0")
}

// TestNumbersGoOn scrolls from the start through several parts of the file.
func TestNumbersGoOn(t *testing.T) {
	s := show(t, device(t, map[string]string{"/log": lines(1, 60_000)}), "/log", 80, 60)
	for range 800 {
		s.Press("pgdown")
	}
	for n := range 60_000 {
		if strings.Contains(s.Text(), fmt.Sprintf("%d  line %d of", n, n)) {
			if n < 40_000 {
				t.Errorf("the screen begins at line %d", n)
			}
			return
		}
	}
	t.Errorf("no line has its number:\n%s", s.Text())
}

func TestWrappedAndLongLines(t *testing.T) {
	long := strings.Repeat("0123456789", 2000) + "end"
	s := show(t, device(t, map[string]string{"/min.txt": long + "\nnext\n"}), "/min.txt", 60, 12)
	s.Press("w", "end")
	s.Has("789end", "  2  next")
	s.Press("w", "home", "right")
	s.Has("  1  89012345")
	s.Press("/")
	s.Type("9end")
	s.Press("enter")
	s.Has("9end", "  2 ")
}

// TestContentNeverControlsTheTerminal shows bytes that would change the terminal, as text, as bytes and as a match.
func TestContentNeverControlsTheTerminal(t *testing.T) {
	evil := "a\x1b]0;owned\a \x1b[2J\x1b[31m\x9b31m \u009b \u202etxt\r\x00\b\x7f b\n"
	f := device(t, map[string]string{"/evil": evil, "/clean.go": strings.ReplaceAll(evil, "\x00", "")})
	for _, name := range []string{"/evil", "/clean.go"} {
		s := show(t, f, name, 80, 20)
		check := func() {
			t.Helper()
			for _, bad := range []string{"\x1b]0;", "\x1b[2J", "\x1b[31m", "\a", "\x9b", "\u009b", "\u202e", "\r", "\x00", "\b", "\x7f"} {
				if strings.Contains(s.View(), bad) {
					t.Errorf("%s: the screen holds %q", name, bad)
				}
			}
		}
		check()
		s.Press("H")
		check()
		s.Press("w")
		check()
		s.Press("/")
		s.Type("owned")
		s.Press("enter")
		check()
		s.Has("owned")
	}
	s := show(t, f, "/clean.go", 120, 20)
	s.Has(`a\x1b]0;owned\a`, `\x9b31m \u009b \u202etxt\r\b\x7f b`)
}

func TestSearch(t *testing.T) {
	s := show(t, device(t, map[string]string{"/log": lines(1, 100_000)}), "/log", 80, 20)
	s.Press("]")
	s.Has("Search for a text first.")
	s.Press("/")
	s.Type("LINE 77777 OF")
	s.Press("enter")
	s.Has("line 77777 of", "line 77778 of")
	s.Press("]")
	s.Has("line 77777 of")
	s.Press("/")
	s.Type("nowhere")
	s.Press("enter")
	s.Has("Nothing found for “nowhere”.", "line 77777 of")
	s.Press("/")
	s.Type("0 of")
	s.Press("enter", "home", "]")
	s.Press("[")
	s.Has("of the log")
}

func TestSearchCanBeStopped(t *testing.T) {
	f := device(t, map[string]string{"/log": strings.Repeat(lines(1, 100_000), 2)})
	waiting := make(chan struct{}, 1)
	reads := 0
	s := tuitest.NewAsync(t, tuitest.Plain, 80, 20, options(f, "/log"))
	s.WaitFor("line 1 of")
	f.Before = func(ctx context.Context, op fsys.Op, _ string) error {
		if op != fsys.OpRead {
			return nil
		}
		if reads++; reads < 20 {
			return nil
		}
		waiting <- struct{}{}
		<-ctx.Done()
		return context.Cause(ctx)
	}
	s.Press("/")
	s.Type("nowhere")
	s.Press("enter")
	s.WaitFor("searching")
	<-waiting
	s.Press("down")
	s.Has("line 2 of")
	s.Press("esc")
	s.Has("Stopped.")
	s.Lacks("searching")
}

// replace gives the file a new content, as another program would.
func replace(t *testing.T, f *memfs.FS, name, content string) {
	t.Helper()
	must(t, f.Create(t.Context(), name+".new", 0o644, strings.NewReader(content)))
	must(t, f.RenameOver(t.Context(), name+".new", name))
}

func TestFollowing(t *testing.T) {
	f := device(t, map[string]string{"/log": lines(1, 50)})
	var lost atomic.Bool
	f.Before = func(context.Context, fsys.Op, string) error {
		if lost.Load() {
			return fsys.ErrDisconnected
		}
		return nil
	}
	s := tuitest.NewAsync(t, tuitest.Plain, 80, 20, options(f, "/log"))
	s.WaitFor("line 1 of")
	s.Press("L")
	s.WaitFor("line 50 of")
	s.Has("following")
	replace(t, f, "/log", lines(1, 60))
	s.WaitFor("line 60 of")
	s.Has("60  line 60 of")

	s.Press("pgup")
	s.Has("following goes on at the end")
	replace(t, f, "/log", lines(1, 90))
	s.WaitFor("1.7 KiB") // the new size
	s.Lacks("line 90 of")
	s.Press("end")
	s.WaitFor("line 90 of")

	// The name is gone for a moment while the log is turned over.
	must(t, f.Rename(t.Context(), "/log", "/log.1"))
	for range 5 {
		s.Receive()
	}
	must(t, f.Create(t.Context(), "/log", 0o644, strings.NewReader("a new log\n")))
	s.WaitFor("a new log")
	s.Has("The file was cut or replaced.")
	s.Lacks("line 90 of")
	replace(t, f, "/log", "\x00\x01")
	s.WaitFor("00000000  00 01")
	replace(t, f, "/log", "")
	s.WaitFor("This file is empty.")
	replace(t, f, "/log", "first\n")
	s.WaitFor("first")

	lost.Store(true)
	s.WaitFor("Following has ended")
	s.Has("The connection to the host is lost.", "first")
}

// TestNothingButFilesIsOpened counts every call that could open something.
func TestNothingButFilesIsOpened(t *testing.T) {
	special := specialFS{device(t, nil), t}
	for _, name := range []string{"/pipe", "/link"} {
		s := show(t, special, name, 80, 20)
		s.Has("It never opens devices", "device, pipe or socket")
		s.Press("L", "H", "/", "g", "R")
		s.Has("It never opens")
	}
}

// specialFS holds only a pipe and a link to it.
type specialFS struct {
	fsys.FS
	t *testing.T
}

func (s specialFS) Lstat(ctx context.Context, name string) (fsys.Info, error) {
	if name == "/link" {
		return fsys.Info{Name: "link", Mode: fs.ModeSymlink | 0o777, Link: "/pipe"}, nil
	}
	return s.Stat(ctx, name)
}

func (s specialFS) Stat(context.Context, string) (fsys.Info, error) {
	return fsys.Info{Name: "pipe", Mode: fs.ModeNamedPipe | 0o644}, nil
}

func (s specialFS) Open(context.Context, string) (fsys.File, error) {
	s.t.Error("the pipe was opened")
	return nil, fsys.ErrUnsupported
}

func TestHelp(t *testing.T) {
	f := device(t, map[string]string{"/log": "x"})
	opts := options(f, "/log")
	opts.Areas = append(opts.Areas, editor.Area(editor.Options{Unsaved: recovery.New(t.TempDir(), nil)})) // the help names its key
	s := tuitest.New(t, tuitest.Plain, 120, 60, opts)
	for _, want := range []string{"Moving in a file", "In einer Datei bewegen"} {
		s.Press("?")
		s.Has(want)
		s.Lacks("{", "}")
		s.Press("esc")
		s.Command("language")
	}
}

func TestUnreadableFile(t *testing.T) {
	f := device(t, map[string]string{"/secret": "x"})
	must(t, f.Chmod(t.Context(), "/secret", 0))
	s := show(t, f, "/secret", 80, 20)
	s.Has("Could not read this file: You have no permission for this.")
	must(t, f.Chmod(t.Context(), "/secret", 0o600))
	s.Press("R")
	s.Has("  1  x")
}

// TestHugeFile opens a file of 5 GiB, most of which takes no room on the disk.
func TestHugeFile(t *testing.T) {
	const size = 5 << 30
	name := filepath.Join(t.TempDir(), "huge")
	f, err := os.Create(name)
	must(t, err)
	testwait.Sparse(t, f)
	must(t, f.Truncate(size))
	for at, text := range map[int64]string{0: "the start", size / 2: "the middle", size - 7: "the end"} {
		_, err := f.WriteAt([]byte(text), at)
		must(t, err)
	}
	must(t, f.Close())
	began := time.Now()
	s := show(t, local.New(), fsys.ParsePath(name), 100, 20)
	s.Has("the start", "5.0 GiB", "0 %")
	s.Press("end")
	s.Has("the end", "100 %", "13ffffff0")
	s.Press("g")
	s.Type("50%")
	s.Press("enter")
	s.Has("the middle", "50 %", "0a0000000")
	if took := time.Since(began); took > testwait.Scaled(time.Second) {
		t.Errorf("took %v", took)
	}
}

func TestPreview(t *testing.T) {
	ctx := t.Context()
	f := device(t, map[string]string{"/app.yaml": config, "/empty": "", "/raw": "\x00\x01"})
	must(t, f.Mkdir(ctx, "/many", 0o755))
	names := make([]string, 3000)
	for i := range names {
		names[i] = fmt.Sprintf("file-%04d", i)
	}
	must(t, f.Fill("/many", names))
	must(t, f.Mkdir(ctx, "/few", 0o755))
	must(t, f.Mkdir(ctx, "/few/z", 0o755))
	must(t, f.Create(ctx, "/few/a", 0o644, strings.NewReader("")))
	must(t, f.Symlink(ctx, "/few", "/link"))
	must(t, f.Symlink(ctx, "/nowhere", "/broken"))
	for name, want := range map[string]string{
		"/app.yaml": "# Where the service listens.", "/empty": "This file is empty.", "/raw": "00000000  00 01", "/few": "Entries: 2|z/|a",
		"/link": "Entries: 2|z/|a", "/many": "Entries: more than 1000|file-", "/broken": "It does not exist.",
	} {
		var p viewer.Preview
		info, err := f.Lstat(ctx, name)
		must(t, err)
		cmd := p.Show(f, fsys.Location{Path: name}, info)
		p.Take(cmd().(viewer.Previewed))
		got := strings.Join(viewer.DrawPlain(&p, 40, 5), "|")
		if !strings.HasPrefix(got, want) || strings.Count(got, "|") > 4 {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
		if p.Show(f, fsys.Location{Path: name}, info) != nil {
			t.Errorf("%s is read twice", name)
		}
	}
}

// TestPreviewStops moves on while a slow host still reads the entry before.
func TestPreviewStops(t *testing.T) {
	f := device(t, map[string]string{"/a": "first", "/b": "second"})
	reading, stopped := make(chan struct{}), make(chan error, 1)
	f.Before = func(ctx context.Context, op fsys.Op, path string) error {
		if op == fsys.OpOpen && path == "/a" {
			close(reading)
			<-ctx.Done()
			stopped <- ctx.Err()
			return ctx.Err()
		}
		return nil
	}
	var p viewer.Preview
	info := func(name string) fsys.Info { i, err := f.Stat(t.Context(), name); must(t, err); return i }
	slow, late := p.Show(f, fsys.Location{Path: "/a"}, info("/a")), make(chan tea.Msg, 1)
	go func() { late <- slow() }()
	<-reading
	next := p.Show(f, fsys.Location{Path: "/b"}, info("/b"))
	if err := <-stopped; !errors.Is(err, context.Canceled) {
		t.Errorf("the first one ends with %v", err)
	}
	p.Take((<-late).(viewer.Previewed))
	p.Take(next().(viewer.Previewed))
	if got := viewer.DrawPlain(&p, 40, 5); len(got) != 1 || got[0] != "second" {
		t.Errorf("the preview shows %q", got)
	}
}
