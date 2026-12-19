package recovery

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const pass = "correct horse"

var origin = document.Origin{Exists: true, BOM: true, Sum: "sum of the file"}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newVault(t *testing.T, dir string) *vault.Vault {
	t.Helper()
	v, err := vault.New(vault.Options{Dir: filepath.Join(dir, "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	must(t, err)
	t.Cleanup(v.Lock)
	return v
}

// start is a qfiles that uses dir, and kill ends one as SIGKILL does: the lock goes, the files stay.
func start(t *testing.T, dir string) *Store {
	t.Helper()
	return New(filepath.Join(dir, "unsaved"), newVault(t, dir))
}

func kill(t *testing.T, s *Store) {
	t.Helper()
	s.work.Wait()
	must(t, s.lock.Close())
}

func keep(t *testing.T, s *Slot, c Change, text string) {
	t.Helper()
	must(t, s.Keep(s.Next(), c, Content{Text: []byte(text), Origin: origin}))
}

func left(t *testing.T, s *Store, want int) []Change {
	t.Helper()
	out, err := s.Left()
	if err != nil || len(out) != want {
		t.Fatalf("%d changes are left, want %d: %+v, %v", len(out), want, out, err)
	}
	return out
}

// assertNowhere fails where a file below dir holds text, also in the form the files write it, or is open to others.
func assertNowhere(t *testing.T, dir, text string) {
	t.Helper()
	must(t, filepath.WalkDir(dir, func(at string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		if testwait.OpenToOthers(info) {
			t.Errorf("%s has the mode %v", at, info.Mode())
		}
		if strings.HasSuffix(at, lockEnding) {
			return nil // Windows lets nobody read it meanwhile
		}
		data, err := os.ReadFile(at)
		if bytes.Contains(data, []byte(text)) || bytes.Contains(data, []byte(`"text"`)) || bytes.Contains(data, []byte(origin.Sum)) {
			t.Errorf("%s holds the text", at)
		}
		return err
	}))
}

func TestChangeOfKilledProgram(t *testing.T) {
	dir := t.TempDir()
	one, other := start(t, dir), start(t, dir)
	const text = "\xef\xbb\xbf\r\nodd \xff bytes\x00"
	slot := one.Slot("a")
	keep(t, slot, Change{Host: "web1", Path: "/a"}, "before")
	keep(t, slot, Change{Host: "web1", Path: "/a"}, text)
	must(t, os.WriteFile(filepath.Join(one.dir, one.name+".1"+halfEnding), []byte("half"), 0o600))
	// While its qfiles runs, the change belongs to that alone.
	left(t, other, 0)
	left(t, one, 0)
	kill(t, one)
	c := left(t, other, 1)[0]
	if c.Host != "web1" || c.Path != "/a" || c.Protected || time.Since(c.Kept) > time.Minute {
		t.Errorf("got %+v", c)
	}
	if got, err := other.Content(c); err != nil || string(got.Text) != text || got.Origin != origin {
		t.Errorf("got %q, %v", got.Text, err)
	}
	must(t, other.Drop(c))
	must(t, other.Drop(c))
	left(t, other, 0)
	if entries, err := os.ReadDir(one.dir); err != nil || len(entries) != 0 {
		t.Errorf("there still are %v, %v", entries, err)
	}
}

func TestOrderlyEnd(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir)
	given, kept := s.Slot("given"), s.Slot("kept")
	keep(t, given, Change{Path: "/given"}, "x")
	keep(t, kept, Change{Path: "/kept"}, "y")
	given.Drop(given.Next())
	s.Close()
	if c := left(t, start(t, dir), 1)[0]; c.Path != "/kept" {
		t.Errorf("got %+v", c)
	}
	if err := given.Keep(given.Next(), Change{Path: "/given"}, Content{}); !errors.Is(err, os.ErrClosed) {
		t.Errorf("after the end: %v", err)
	}
}

// TestLateKeep lets a write come after the change was given up.
func TestLateKeep(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir)
	slot := s.Slot("a")
	keep(t, slot, Change{Path: "/a"}, "1")
	late, drop := slot.Next(), slot.Next()
	slot.Drop(drop)
	s.work.Wait()
	must(t, slot.Keep(late, Change{Path: "/a"}, Content{}))
	kill(t, s)
	left(t, start(t, dir), 0)
}

func TestProtectedTextIsOnlyInTheVault(t *testing.T) {
	const secret = "only root knows"
	for _, locked := range []bool{false, true} {
		dir := t.TempDir()
		s := start(t, dir)
		c := Change{Path: "/etc/secret", Protected: true}
		slot := s.Slot("a")
		if err := slot.Keep(slot.Next(), c, Content{Text: []byte(secret)}); !errors.Is(err, vault.ErrAbsent) || s.Vault() {
			t.Fatalf("without a vault: %v", err)
		}
		_, err := s.vault.Create([]byte(pass))
		must(t, err)
		// A file that becomes protected takes the text with it.
		keep(t, slot, Change{Path: "/etc/secret"}, "public")
		if locked {
			s.vault.Lock()
		}
		keep(t, slot, c, "x")
		keep(t, slot, c, secret)
		assertNowhere(t, dir, secret)
		kill(t, s)

		next := start(t, dir)
		c = left(t, next, 1)[0]
		if _, err := next.Content(c); !errors.Is(err, vault.ErrLocked) || !c.Protected {
			t.Errorf("locked: %v, %+v", err, c)
		}
		must(t, next.vault.Unlock([]byte(pass)))
		if got, err := next.Content(c); err != nil || string(got.Text) != secret || got.Origin != origin {
			t.Errorf("got %q, %v", got.Text, err)
		}
		// Discarding works while the vault is locked.
		next.vault.Lock()
		must(t, next.Drop(c))
		left(t, next, 0)
		must(t, next.vault.Unlock([]byte(pass)))
		if entries, err := next.vault.List(); err != nil || len(entries) != 0 {
			t.Errorf("the vault still holds %+v, %v", entries, err)
		}
	}
}

// TestProtectionThatFails keeps what was there until the new version is.
func TestProtectionThatFails(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir)
	slot := s.Slot("a")
	keep(t, slot, Change{Path: "/a"}, "before")
	if err := slot.Keep(slot.Next(), Change{Path: "/a", Protected: true}, Content{Text: []byte("after")}); !errors.Is(err, vault.ErrAbsent) {
		t.Fatalf("without a vault: %v", err)
	}
	if got, err := s.Content(Change{ID: slot.id}); err != nil || string(got.Text) != "before" {
		t.Errorf("got %q, %v", got.Text, err)
	}
	_, err := s.vault.Create([]byte(pass))
	must(t, err)
	keep(t, slot, Change{Path: "/a", Protected: true}, "secret")
	keep(t, slot, Change{Path: "/a"}, "public")
	if entries, err := s.vault.List(); err != nil || len(entries) != 0 {
		t.Errorf("the vault still holds %+v, %v", entries, err)
	}
	kill(t, s)
	left(t, start(t, dir), 1)
}

// TestUnknownFilesStay leaves alone what another version or a person has put there.
func TestUnknownFilesStay(t *testing.T) {
	dir := t.TempDir()
	s := start(t, dir)
	must(t, os.MkdirAll(s.dir, 0o700))
	for name, text := range map[string]string{"new.a.json": `{"format":99}`, "bad.a.json": "{", "notes.txt": "x"} {
		must(t, os.WriteFile(filepath.Join(s.dir, name), []byte(text), 0o600))
	}
	out, err := s.Left()
	if len(out) != 0 || err == nil || !strings.Contains(err.Error(), "format 99") || !strings.Contains(err.Error(), "bad.a.json") {
		t.Errorf("got %+v, %v", out, err)
	}
	if entries, _ := os.ReadDir(s.dir); len(entries) != 3 {
		t.Errorf("there are %v", entries)
	}
}
