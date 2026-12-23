package hostinstall

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// programOf is a program built from the module with this name, which has to be as long as that of qfiles. It is this
// test itself with another name inside.
func programOf(t *testing.T, name string) []byte {
	t.Helper()
	if len(name) != len(module) {
		t.Fatalf("%q does not fit in place of %q", name, module)
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	return bytes.ReplaceAll(self, []byte(module), []byte(name))
}

// noLinks is a device whose file system has no hard links.
type noLinks struct{ *local.FS }

func (noLinks) Link(context.Context, string, string) error { return errors.New("no hard links") }

func TestHardName(t *testing.T) {
	program := programOf(t, module)
	older := append(bytes.Clone(program), "older"...)
	series := programOf(t, "github.com/castrowithcee/qatlas-other")
	foreign := programOf(t, "github.com/somebody-else/qatlas-files")
	for _, c := range []struct {
		name string
		// was is what lies there before under the name file.
		file string
		was  []byte
		// linked is whether qsn leads to the program afterwards, else what was there stays. taken is what has the name.
		linked bool
		taken  string
		files  hardLinker
	}{
		{name: "missing", linked: true, files: local.New()},
		{name: "missing without hard links", files: noLinks{local.New()}},
		{name: "an older program", file: "qsn.exe", was: older, linked: true, files: local.New()},
		{name: "an older program without hard links", file: "qsn.exe", was: older, files: noLinks{local.New()}},
		{name: "another tool of the series", file: "qsn.exe", was: series, files: local.New()},
		{name: "a program of somebody else", file: "qsn.exe", was: foreign, taken: "qsn.exe", files: local.New()},
		{name: "a file", file: "qsn.exe", was: []byte("mine"), taken: "qsn.exe", files: local.New()},
		{name: "an empty file", file: "qsn.exe", was: []byte{}, taken: "qsn.exe", files: local.New()},
		{name: "a script", file: "qsn.cmd", was: []byte("mine"), taken: "qsn.cmd", files: local.New()},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			put(t, dir, "qfiles.exe", program)
			lies, want := "qsn.exe", c.was
			if c.file != "" {
				lies = c.file
				put(t, dir, lies, c.was)
			}
			if c.linked {
				want = program
			}
			taken := ""
			if c.taken != "" {
				taken = fsys.ParsePath(filepath.Join(dir, c.taken))
			}
			// The second time there is nothing left to do.
			for range 2 {
				if got := hardName(t.Context(), c.files, fsys.ParsePath(filepath.Join(dir, "qfiles.exe")), "qsn"); got != taken {
					t.Errorf("taken by %q, want %q", got, taken)
				}
			}
			holds(t, dir, lies, want, c.linked)
		})
	}
}

func put(t *testing.T, dir, name string, content []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), content, 0o755); err != nil {
		t.Fatal(err)
	}
}

// holds checks that dir has the program and name with want in it, which is another name of the program where it is
// linked, and nothing else. Without want there is no name.
func holds(t *testing.T, dir, name string, want []byte, linked bool) {
	t.Helper()
	count := 1
	if want != nil {
		count = 2
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s has %d bytes, %v, want %d", name, len(got), err, len(want))
		} else if same := sameFile(t, filepath.Join(dir, "qfiles.exe"), filepath.Join(dir, name)); same != linked {
			t.Errorf("%s is the program: %v, want %v", name, same, linked)
		}
	}
	if left, err := os.ReadDir(dir); err != nil || len(left) != count {
		t.Errorf("the folder has %v, %v, want %d files", left, err, count)
	}
}

func sameFile(t *testing.T, a, b string) bool {
	t.Helper()
	first, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	return os.SameFile(first, second)
}
