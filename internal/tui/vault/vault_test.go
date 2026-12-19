package vault_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	vaulttab "github.com/castrowithcee/qatlas-files/internal/tui/vault"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const pass = "correct horse"

func secrets(t *testing.T, dir string) *vault.Vault {
	t.Helper()
	v, err := vault.New(vault.Options{Dir: dir, Idle: func() time.Duration { return 0 }, WorkFactor: 2,
		// The golden screens show the time of synctest.
		Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Lock)
	return v
}

// created returns a locked vault with its recovery key.
func created(t *testing.T) (*vault.Vault, string) {
	t.Helper()
	v := secrets(t, filepath.Join(t.TempDir(), "vault"))
	key, err := v.Create([]byte(pass))
	if err != nil {
		t.Fatal(err)
	}
	v.Lock()
	return v, key
}

// world is what the interface under test works with.
type world struct {
	vault  *vault.Vault
	door   *vaulttab.Door
	files  *store.Store
	device *memfs.FS
	// git answers requests to Git hosts.
	git  func(*http.Request) (*http.Response, error)
	opts tui.Options
}

type web struct{ *world }

func (w web) RoundTrip(r *http.Request) (*http.Response, error) { return w.git(r) }

func start(t *testing.T, v *vault.Vault, width int) (*tuitest.Screen, *vaulttab.Door) {
	t.Helper()
	s, w := startWorld(t, v, width)
	return s, w.door
}

func startWorld(t *testing.T, v *vault.Vault, width int) (*tuitest.Screen, *world) {
	t.Helper()
	w := &world{vault: v, files: tuitest.Store(t, t.TempDir()), device: memfs.New()}
	w.door = vaulttab.New(v, w.files.Keys, accounts.New(v, w.files.Accounts, web{w}), w.device)
	connect := func(context.Context, string) (fsys.FS, error) { return memfs.New(), nil }
	w.opts = tui.Options{Store: w.files, Start: tui.Target{Path: "/srv"},
		Areas: []func(*tui.Shell) tui.Area{folder.Area(folder.Options{Connect: connect, View: w.files.FolderView}), w.door.Area}}
	return tuitest.New(t, tuitest.Plain, width, 24, w.opts), w
}

func answer(s *tuitest.Screen, text string) {
	s.Type(text)
	s.Press("enter")
}

func TestNothingAsksWithoutAVault(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vault")
	v := secrets(t, dir)
	s, d := start(t, v, 100)
	s.Lacks("vault open", "vault locked", "Passphrase")
	if err := d.Need(context.Background()); !errors.Is(err, vault.ErrAbsent) {
		t.Errorf("got %v", err)
	}
	s.Press("ctrl+l")
	s.Has("There is no vault.")
	s.Command("vault")
	s.Has("qfiles works without one", "n creates the vault")
	if _, err := os.Stat(dir); err == nil {
		t.Error("the folder came into being")
	}
}

func TestCreateShowsTheRecoveryKeyOnce(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vault")
	v := secrets(t, dir)
	s, _ := start(t, v, 100)
	s.Command("vault")
	s.Press("n")
	// Leaving on the way creates nothing.
	answer(s, pass)
	s.Press("esc")
	if v.State() != vault.Absent {
		t.Fatalf("state %v", v.State())
	}
	s.Press("n")
	answer(s, "")
	s.Has("must not be empty")
	answer(s, pass)
	answer(s, "other")
	s.Has("were not the same")
	answer(s, pass)
	s.Lacks(pass)
	answer(s, pass)
	s.Has("Write down the recovery key", "AGE-SECR")
	// The key is read off the screen as a person does, with its spaces and over two lines.
	_, rest, _ := strings.Cut(s.Text(), "Keep it away from")
	_, rest, _ = strings.Cut(rest, "this device.")
	rest, _, _ = strings.Cut(rest, "[ close ]")
	key := strings.Map(func(r rune) rune {
		if r == '-' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' {
			return r
		}
		return ' '
	}, rest)
	s.Press("esc")
	s.Lacks("AGE-SECR")
	s.WaitFor("The vault is empty.")
	if err := secrets(t, dir).Unlock([]byte(key)); err != nil {
		t.Errorf("%q: %v", key, err)
	}
}

func TestUnlockShowsWaitingEntriesAndLockDropsThem(t *testing.T) {
	v, _ := created(t)
	for _, e := range []vault.Entry{{Kind: vault.SSHKey, Name: "id_web"}, {Kind: vault.UnsavedChange, Name: "web1:/etc/hosts"}} {
		if _, err := v.Put(e); err != nil {
			t.Fatal(err)
		}
	}
	s, _ := start(t, v, 100)
	s.Lacks("vault locked")
	s.Command("vault")
	s.Has("The vault is locked.", "wait until the vault opens: 2")
	s.Press("d")
	s.Has("The vault is locked. ")
	s.Lacks("id_web", "Delete")

	s.Press("ctrl+l")
	answer(s, "wrong")
	s.Has("That does not fit.")
	answer(s, pass)
	s.WaitFor("id_web")
	s.Has("SSH keys", "Unsaved changes", "web1:/etc/hosts")
	s.Lacks("vault open")

	// Locking from a tab takes the entries off the page behind it as well.
	s.ClickArea("Files")
	s.Press("ctrl+l")
	s.WaitFor("The vault is locked.")
	s.Command("vault")
	s.Has("The vault is locked.")
	s.Lacks("id_web", "/etc/hosts")
}

func TestLockThatComesByItself(t *testing.T) {
	v, _ := created(t)
	if _, err := v.Put(vault.Entry{Kind: vault.SSHKey, Name: "id_web"}); err != nil {
		t.Fatal(err)
	}
	s, _ := start(t, v, 100)
	s.Command("vault")
	s.Press("ctrl+l")
	answer(s, pass)
	s.WaitFor("id_web")
	s.Press("d")
	s.Has("Delete id_web")
	v.Lock()
	s.WaitFor("The vault is locked.")
	s.Lacks("id_web")

	// The recovery key on the screen does not outlive the lock.
	s.Press("ctrl+l")
	answer(s, pass)
	s.Press("g", "y")
	s.Has("AGE-SECR")
	v.Lock()
	for strings.Contains(s.Text(), "AGE-SECR") {
		s.Receive()
	}
	s.Has("The vault is locked.")
}

func TestNeedSeesAVaultOfAnotherInstance(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vault")
	v := secrets(t, dir)
	s, d := start(t, v, 100)
	if _, err := secrets(t, dir).Create([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	got := make(chan error, 1)
	go func() { got <- d.Need(context.Background()) }()
	s.WaitFor("Passphrase or recovery key:")
	answer(s, pass)
	if err := <-got; err != nil {
		t.Error(err)
	}
}

func TestDelete(t *testing.T) {
	v, _ := created(t)
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	if _, err := v.Put(vault.Entry{Kind: vault.SSHKey, Name: "id_web"}); err != nil {
		t.Fatal(err)
	}
	s, _ := start(t, v, 100)
	s.Command("vault")
	s.Press("up", "d")
	s.Has("No entry is marked.")
	s.Press("down", "d")
	s.Has("Delete id_web from the vault?")
	s.Press("esc")
	if entries, err := v.List(); err != nil || len(entries) != 1 {
		t.Fatalf("got %v, %v", entries, err)
	}
	s.Press("d", "y")
	s.WaitFor("The vault is empty.")
	if entries, err := v.List(); err != nil || len(entries) != 0 {
		t.Errorf("got %v, %v", entries, err)
	}
}

func TestNewPassphraseWithTheRecoveryKey(t *testing.T) {
	v, key := created(t)
	s, _ := start(t, v, 100)
	s.Command("vault")
	s.Press("p")
	answer(s, "second")
	answer(s, "second")
	answer(s, "wrong")
	s.Has("That does not fit.")
	answer(s, key)
	s.Has("The new passphrase counts now.")
	if err := v.Unlock([]byte(pass)); !errors.Is(err, vault.ErrWrong) {
		t.Errorf("got %v", err)
	}
	if err := v.Unlock([]byte("second")); err != nil {
		t.Fatal(err)
	}
	s.Press("g", "y")
	s.Has("Write down the recovery key")
	v.Lock()
	if err := v.Unlock([]byte(key)); !errors.Is(err, vault.ErrWrong) {
		t.Errorf("the old recovery key gives %v", err)
	}
}

func TestNeedAsksOnceForSeveralCallers(t *testing.T) {
	v, _ := created(t)
	s, d := start(t, v, 100)
	ctx, stop := context.WithCancel(context.Background())
	got := make(chan error, 2)
	go func() { got <- d.Need(ctx) }()
	s.WaitFor("Passphrase or recovery key:")
	stop()
	if err := <-got; !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	for range 2 {
		go func() { got <- d.Need(context.Background()) }()
	}
	s.Receive() // the first prompt goes
	s.WaitFor("Passphrase or recovery key:")
	answer(s, "wrong")
	s.WaitFor("That does not fit.")
	answer(s, pass)
	for range 2 {
		if err := <-got; err != nil {
			t.Error(err)
		}
	}
	v.Lock()
	go func() { got <- d.Need(context.Background()) }()
	s.WaitFor("Passphrase or recovery key:")
	s.Press("esc")
	if err := <-got; !errors.Is(err, tui.ErrDeclined) {
		t.Errorf("got %v", err)
	}
}

func TestDamagedVault(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vault")
	v := secrets(t, dir)
	if _, err := v.Create([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if err := os.WriteFile(filepath.Join(dir, "entries.age"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, _ := start(t, v, 160)
	s.Command("vault")
	s.Press("ctrl+l")
	answer(s, pass)
	s.Has("The vault reports:", "entries.age")
}

// TestGoldenVault runs in a bubble, whose clock always starts at the same time.
func TestGoldenVault(t *testing.T) {
	zone := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = zone })
	synctest.Test(t, goldenVault)
}

func goldenVault(t *testing.T) {
	open := func(s *tuitest.Screen, v *vault.Vault) {
		for _, e := range []vault.Entry{{Kind: vault.SSHKey, Name: "id_web"}, {Kind: vault.UnsavedChange, Name: "web1:/etc/hosts"}} {
			if _, err := v.Put(e); err != nil {
				t.Fatal(err)
			}
		}
		s.Press("ctrl+l")
		answer(s, pass)
		s.WaitFor("id_web")
	}
	for name, c := range map[string]struct {
		width  int
		german bool
		keys   func(*tuitest.Screen, *vault.Vault)
	}{
		"none-80-en": {80, false, nil}, "none-80-de": {80, true, nil},
		"locked-80-en": {80, false, func(*tuitest.Screen, *vault.Vault) {}}, "locked-80-de": {80, true, func(*tuitest.Screen, *vault.Vault) {}},
		"ask-80-en":  {80, false, func(s *tuitest.Screen, _ *vault.Vault) { s.Press("ctrl+l") }},
		"open-80-en": {80, false, open}, "open-80-de": {80, true, open}, "open-160-en": {160, false, open},
	} {
		v := secrets(t, filepath.Join(t.TempDir(), "vault"))
		if c.keys != nil {
			v, _ = created(t)
		}
		s, _ := start(t, v, c.width)
		if c.german {
			s.Command("language")
		}
		s.Command("vault")
		if c.keys != nil {
			c.keys(s, v)
		}
		s.Golden(name)
	}
}

// TestSecretsAreOverwritten goes every way a typed secret can take and looks at the bytes afterwards.
func TestSecretsAreOverwritten(t *testing.T) {
	s, w := startWorld(t, secrets(t, filepath.Join(t.TempDir(), "vault")), 100)
	given := w.door.Watch()
	check := func(what string, want ...string) {
		t.Helper()
		if len(given.Texts) != len(want) {
			t.Fatalf("%s: got %q, want %q", what, given.Texts, want)
		}
		for i, text := range want {
			if given.Texts[i] != text {
				t.Errorf("%s: got %q, want %q", what, given.Texts[i], text)
			}
			if strings.Trim(string(given.Bytes[i]), "\x00") != "" {
				t.Errorf("%s: %q stays in memory", what, text)
			}
		}
		given.Texts, given.Bytes = nil, nil
	}
	s.Command("vault")
	s.Press("n")
	answer(s, pass)
	answer(s, pass)
	s.Has("AGE-SECR")
	check("create", pass)

	s.Press("esc", "ctrl+l", "ctrl+l")
	answer(s, "wrong")
	answer(s, pass)
	check("unlock", "wrong", pass)

	s.Press("p")
	answer(s, "second")
	answer(s, "second")
	answer(s, "wrong")
	// The new passphrase lives on for the next try.
	if string(given.Bytes[1]) != "second" {
		t.Errorf("the new passphrase is %q", given.Bytes[1])
	}
	s.Press("esc")
	check("a change given up", "wrong", "second")
	s.Press("p")
	answer(s, "second")
	answer(s, "second")
	answer(s, pass)
	check("change", pass, "second")
}

func TestRepeated(t *testing.T) {
	first, again := []byte("same"), []byte("same")
	if !vaulttab.Repeated(first, again) || string(first) != "same" || strings.Trim(string(again), "\x00") != "" {
		t.Errorf("the same: %q, %q", first, again)
	}
	again = []byte("other")
	if vaulttab.Repeated(first, again) || strings.Trim(string(first)+string(again), "\x00") != "" {
		t.Errorf("another: %q, %q", first, again)
	}
}
