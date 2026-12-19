package store

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// TestFormatsNamesEveryFile fails for a new file in Store that Formats does not name.
func TestFormatsNamesEveryFile(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	v := reflect.ValueOf(s).Elem()
	for i := 0; i < v.NumField(); i++ {
		if path := v.Field(i).MethodByName("Path"); path.IsValid() {
			rel, err := filepath.Rel(dir, path.Call(nil)[0].String())
			if err != nil {
				t.Fatal(err)
			}
			files[filepath.ToSlash(rel)] = true
		}
	}
	formats := Formats()
	if len(files) != len(formats) {
		t.Errorf("Store has %d files, Formats names %d", len(files), len(formats))
	}
	for name := range files {
		if _, ok := formats[name]; !ok {
			t.Errorf("Formats does not name %s", name)
		}
	}
}

func TestStored(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("config.yaml", "# a comment\nversion: 2\nclone_dir: ~/x\n")
	write("favorites.yaml", "favorites: []\n")
	write("projects.yaml", "")
	write("tabs.yaml", "version: 7\n")
	write("local/tui.yaml", "version: nope\n")
	write("local/folders.yaml", "[: broken")
	write("local/keys.yaml", "- a list\n")
	want := map[string]int{"config.yaml": 2, "favorites.yaml": 1, "projects.yaml": 1, "tabs.yaml": 7}
	if got := Stored(dir); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestUpdatesFileKeepsTheSkippedRelease(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if u, _, err := s.Updates.Load(); err != nil || u.Skipped != "" {
		t.Fatalf("fresh: %+v, %v", u, err)
	}
	if err := s.Updates.Update(func(u *Updates) error { u.Skipped = "v0.2.0"; return nil }); err != nil {
		t.Fatal(err)
	}
	if u, _, err := s.Updates.Load(); err != nil || u.Skipped != "v0.2.0" {
		t.Fatalf("saved: %+v, %v", u, err)
	}
	if err := s.Updates.Update(func(u *Updates) error { u.Skipped = ""; return nil }); err != nil {
		t.Fatal(err)
	}
	if u, _, err := s.Updates.Load(); err != nil || u.Skipped != "" {
		t.Fatalf("cleared: %+v, %v", u, err)
	}
}
