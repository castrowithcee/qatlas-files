package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"
)

// home points the home folder of the test to a new one, so that no test reaches the real collection.
func home(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv(DirEnv, "")
	return dir
}

func TestSnippetsPlace(t *testing.T) {
	dir := home(t)
	at := func(want string) {
		t.Helper()
		f, err := Snippets()
		if err != nil || f.Path() != want {
			t.Errorf("got %v, %v, want %s", f, err, want)
		}
	}
	at(filepath.Join(dir, ".qatlas", SnippetsName))
	own := t.TempDir()
	t.Setenv(DirEnv, own)
	at(filepath.Join(own, SnippetsName))
}

func TestSnippetsThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	home(t)
	t.Setenv(DirEnv, dir)
	f, err := Snippets()
	if err != nil {
		t.Fatal(err)
	}
	if items, _, err := f.Load(); len(items) != 0 || err != nil {
		t.Errorf("a missing collection gives %v, %v", items, err)
	}
	if _, err := os.Stat(f.Path()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("loading created the file: %v", err)
	}
	var damaged *snippets.FormatError
	var newer *snippets.NewerError
	for text, want := range map[string]any{"snippets: nonsense\n": &damaged, "version: 99\n": &newer} {
		if err := os.WriteFile(f.Path(), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := f.Load(); !errors.As(err, want) {
			t.Errorf("%q: load gives %v", text, err)
		}
		if err := f.Apply(snippets.Add(snippets.Snippet{Name: "a", Command: "true"})); !errors.As(err, want) {
			t.Errorf("%q: writing gives %v", text, err)
		}
		if got, err := os.ReadFile(f.Path()); err != nil || string(got) != text {
			t.Errorf("%q was written: %q, %v", text, got, err)
		}
	}
	// A folder where the file belongs cannot be read, on every system and as every user.
	if err := errors.Join(os.Remove(f.Path()), os.Mkdir(f.Path(), 0o700)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Load(); err == nil {
		t.Error("an unreadable collection loads")
	}
	if err := f.Apply(snippets.Add(snippets.Snippet{Name: "a", Command: "true"})); err == nil {
		t.Error("an unreadable collection is written")
	}
}
