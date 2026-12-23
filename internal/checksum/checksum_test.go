package checksum

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// spy is a host without some programs, and notes the files that are read through it.
type spy struct {
	fsys.FS
	lacks []string
	read  *[]string
	// before runs ahead of every program.
	before func(args []string)
}

func (s spy) Run(ctx context.Context, c fsys.Command) (int, error) {
	for _, program := range s.lacks {
		if slices.Contains(c.Args, program) {
			return 0, &fsys.Error{Op: fsys.OpRun, Path: program, Kind: fsys.ErrNotExist}
		}
	}
	if s.before != nil {
		s.before(c.Args)
	}
	return s.FS.Run(ctx, c)
}

func (s spy) Open(ctx context.Context, name string) (fsys.File, error) {
	*s.read = append(*s.read, path.Base(name))
	return s.FS.Open(ctx, name)
}

func sumOf(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func write(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(fsys.Native("", name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// awkward are names of files, as hard as this system takes them.
func awkward() []string {
	names := []string{"-c", "größe 1", " space", "empty"}
	if !local.New().Can(fsys.WindowsNames) {
		names = append(names, "back\\slash", "line\nbreak", "return\r", " space ", "*star", "$(id)'\"", "\\n")
	}
	for i := range 40 {
		names = append(names, strings.Repeat("x", i+1))
	}
	return names
}

// TestEveryWaySumsTheSame uses names a program writes in another way, or could take for an option.
func TestEveryWaySumsTheSame(t *testing.T) {
	dir := fsys.ParsePath(t.TempDir())
	names := awkward()
	var paths []string
	for _, name := range names {
		text := "content of " + name
		if name == "empty" {
			text = ""
		}
		write(t, path.Join(dir, name), text)
		paths = append(paths, path.Join(dir, name))
	}
	var read []string
	for way, files := range map[string]fsys.FS{
		"sha256sum": spy{FS: local.New(), lacks: []string{"shasum"}, read: &read}, "shasum": spy{FS: local.New(), lacks: []string{"sha256sum"}, read: &read},
		"no program": without{local.New()}, "local": local.New(),
	} {
		t.Run(way, func(t *testing.T) {
			if _, remote := files.(spy); remote {
				testwait.NotOnWindows(t, testwait.NoCommands)
				if _, err := exec.LookPath(way); err != nil {
					t.Skip("this device has no " + way)
				}
			}
			p := &jobs.Progress{}
			got, err := Sum(t.Context(), files, way != "local", paths, p)
			if err != nil || p.Failed() || len(read) > 0 {
				t.Fatalf("%v, failed %v, read here %q", err, p.Failed(), read)
			}
			for i, r := range got {
				want := sumOf("content of " + names[i])
				if names[i] == "empty" {
					want = sumOf("")
				}
				if r.Path != paths[i] || r.Sum != want || r.Err != nil {
					t.Errorf("%q gives %+v, want %s", names[i], r, want)
				}
			}
		})
	}
}

// without is a host without any program.
type without struct{ fsys.FS }

func (without) Run(_ context.Context, c fsys.Command) (int, error) {
	return 0, &fsys.Error{Op: fsys.OpRun, Path: c.Args[0], Kind: fsys.ErrNotExist}
}

// TestWhatTheProgramCannotRead is read here, where a way may have more rights.
func TestWhatTheProgramCannotRead(t *testing.T) {
	files := memfs.New()
	for _, name := range []string{"/a", "/b"} {
		if err := files.Create(t.Context(), name, 0o644, strings.NewReader("text of "+name)); err != nil {
			t.Fatal(err)
		}
	}
	files.Command = func(_ context.Context, c fsys.Command) (int, error) {
		if !slices.Contains(c.Args, "xargs") {
			_, err := c.Stdout.Write([]byte(ofNothing + "  /dev/null\n"))
			return 0, err
		}
		_, err := c.Stdout.Write([]byte(sumOf("text of /a") + " */a\nnonsense\n"))
		return 123, err
	}
	var read []string
	got, err := Sum(t.Context(), spy{FS: files, read: &read}, true, []string{"/a", "/b"}, &jobs.Progress{})
	if err != nil || got[0].Sum != sumOf("text of /a") || got[1].Sum != sumOf("text of /b") || !slices.Equal(read, []string{"b"}) {
		t.Errorf("got %+v, %v, read here %q", got, err, read)
	}
}

func TestChangedAndGone(t *testing.T) {
	for _, remote := range []bool{false, true} {
		dir := fsys.ParsePath(t.TempDir())
		name := func(s string) string { return path.Join(dir, s) }
		for _, s := range []string{"same", "grows", "goes"} {
			write(t, name(s), s)
		}
		if err := os.Mkdir(fsys.Native("", name("folder")), 0o755); err != nil {
			t.Fatal(err)
		}
		change := func() {
			write(t, name("grows"), "grows more")
			_ = os.Remove(fsys.Native("", name("goes")))
		}
		files := fsys.FS(changing{local.New(), change})
		if remote {
			if files.Can(fsys.WindowsNames) {
				continue
			}
			files = spy{FS: local.New(), read: &[]string{}, before: func([]string) { change() }}
		}
		p := &jobs.Progress{}
		got, err := Sum(t.Context(), files, remote, []string{name("same"), name("grows"), name("goes"), name("folder"), name("never")}, p)
		if err != nil || got[0].Sum != sumOf("same") || !p.Failed() {
			t.Fatalf("remote %v: %+v, %v", remote, got, err)
		}
		for i, want := range []error{fsys.ErrChanged, fsys.ErrNotExist, fsys.ErrUnsupported, fsys.ErrNotExist} {
			if r := got[i+1]; r.Sum != "" || !errors.Is(r.Err, want) {
				t.Errorf("remote %v: %+v, want %v", remote, r, want)
			}
		}
	}
}

// changing changes files before one is read.
type changing struct {
	fsys.FS
	change func()
}

func (c changing) Open(ctx context.Context, name string) (fsys.File, error) {
	if path.Base(name) == "same" {
		c.change()
	}
	return c.FS.Open(ctx, name)
}

func TestStopping(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	files := memfs.New()
	if err := files.Create(ctx, "/a", 0o644, strings.NewReader(strings.Repeat("x", 3*blockSize))); err != nil {
		t.Fatal(err)
	}
	files.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpRead {
			stop()
		}
		return nil
	}
	if got, err := Sum(ctx, files, false, []string{"/a"}, &jobs.Progress{}); !errors.Is(err, context.Canceled) || got != nil {
		t.Errorf("got %+v, %v", got, err)
	}
}
