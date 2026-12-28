package external

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func room(t *testing.T, c *Copies) (r *Room, file string) {
	t.Helper()
	for _, key := range []string{"TMPDIR", "TMP"} {
		t.Setenv(key, t.TempDir())
	}
	r, err := c.Room(false)
	must(t, err)
	file, err = r.Put("/srv/-notes.txt", []byte("one"))
	must(t, err)
	return r, file
}

func TestCopyIsPrivateAndGoesAway(t *testing.T) {
	c := &Copies{}
	r, file := room(t, c)
	for path, want := range map[string]fs.FileMode{r.Dir: 0o700, file: 0o600} {
		if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != want {
			t.Errorf("%s: %v, want mode %v", path, err, want)
		}
	}
	other, _ := room(t, c)
	must(t, os.WriteFile(filepath.Join(r.Dir, ".-notes.txt.swp"), nil, 0o600))
	must(t, r.Close())
	c.Close()
	for _, dir := range []string{r.Dir, other.Dir} {
		if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s is still there: %v", dir, err)
		}
	}
}

func TestTake(t *testing.T) {
	c := &Copies{}
	defer c.Close()
	r, file := room(t, c)
	// Many editors write a new file and give it the old name.
	must(t, os.WriteFile(file+".new", []byte("two"), 0o600))
	must(t, os.Rename(file+".new", file))
	if got, err := r.Take(file, 3); err != nil || string(got) != "two" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := r.Take(file, 2); !errors.Is(err, ErrTooLarge) {
		t.Errorf("got %v", err)
	}
	must(t, os.Remove(file))
	must(t, os.Symlink("/dev/null", file))
	if _, err := r.Take(file, 3); !errors.Is(err, ErrCopy) {
		t.Errorf("got %v", err)
	}
}

func TestSecretCopyLiesInMemoryOrNowhere(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "relative")
	r, err := (&Copies{}).Room(true)
	dirs := memoryDirs()
	if len(dirs) == 0 {
		if !errors.Is(err, ErrNoMemory) {
			t.Errorf("got %v", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	if filepath.Dir(r.Dir) != dirs[0] {
		t.Errorf("the copy lies in %s", r.Dir)
	}
}
