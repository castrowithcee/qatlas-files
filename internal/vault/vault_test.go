package vault

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/vault"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const pass = "correct horse"

func open(t *testing.T, dir string, idle time.Duration) *Vault {
	t.Helper()
	v, err := New(Options{Dir: dir, Idle: func() time.Duration { return idle }, WorkFactor: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Lock)
	return v
}

// created returns a new open vault with its folder and recovery key.
func created(t *testing.T, idle time.Duration) (*Vault, string, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "vault")
	v := open(t, dir, idle)
	key, err := v.Create([]byte(pass))
	if err != nil || key == "" || v.State() != Open {
		t.Fatalf("key %q, state %v, %v", key, v.State(), err)
	}
	return v, dir, key
}

func put(t *testing.T, v *Vault, name, data string) string {
	t.Helper()
	id, err := v.Put(Entry{Kind: SSHKey, Name: name, Data: []byte(data)})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func names(t *testing.T, v *Vault) []string {
	t.Helper()
	entries, err := v.List()
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, e := range entries {
		if e.Data != nil {
			t.Errorf("the list holds the data of %s", e.Name)
		}
		out = append(out, e.Name)
	}
	slices.Sort(out)
	return out
}

func wantNames(t *testing.T, v *Vault, want ...string) {
	t.Helper()
	if got := names(t, v); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestNothingExistsBeforeCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "vault")
	v := open(t, dir, 0)
	_, putErr := v.Put(Entry{Kind: SSHKey, Name: "a"})
	_, listErr := v.List()
	if v.State() != Absent || !errors.Is(putErr, ErrAbsent) || !errors.Is(listErr, ErrAbsent) || !errors.Is(v.Unlock([]byte(pass)), ErrAbsent) {
		t.Errorf("state %v, %v, %v", v.State(), putErr, listErr)
	}
	if _, err := v.Create([]byte("")); err == nil || v.State() != Absent {
		t.Errorf("an empty passphrase gives %v, state %v", err, v.State())
	}
	if _, err := os.Stat(filepath.Join(dir, "key.age")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a vault came into being: %v", err)
	}
}

func TestOpensWithPassphraseAndRecoveryKey(t *testing.T) {
	v, dir, key := created(t, 0)
	id := put(t, v, "web", "secret data")
	v.Lock()
	for _, secret := range []string{"", "wrong", key[:len(key)-1], "correct  horse"} {
		if err := v.Unlock([]byte(secret)); !errors.Is(err, ErrWrong) || v.State() != Locked {
			t.Errorf("%q: %v, state %v", secret, err, v.State())
		}
	}
	for _, secret := range []string{pass, key, " " + strings.ToLower(key[:20]) + "\n" + key[20:]} {
		if err := v.Unlock([]byte(secret)); err != nil {
			t.Fatalf("%q: %v", secret, err)
		}
		e, err := open2(t, dir, pass).Get(id)
		if err != nil || string(e.Data) != "secret data" || e.Name != "web" {
			t.Errorf("got %+v, %v", e, err)
		}
		v.Lock()
	}
}

// open2 is another qfiles with the vault open.
func open2(t *testing.T, dir, secret string) *Vault {
	t.Helper()
	v := open(t, dir, 0)
	if err := v.Unlock([]byte(secret)); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSetPassphrase(t *testing.T) {
	v, dir, key := created(t, 0)
	put(t, v, "web", "x")
	if err := v.SetPassphrase([]byte("wrong"), []byte("new")); !errors.Is(err, ErrWrong) {
		t.Errorf("got %v", err)
	}
	if err := v.SetPassphrase([]byte(pass), []byte("second")); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if err := v.Unlock([]byte(pass)); !errors.Is(err, ErrWrong) {
		t.Errorf("the old passphrase gives %v", err)
	}
	// The recovery key sets a new one without opening the vault.
	if err := v.SetPassphrase([]byte(key), []byte("third")); err != nil || v.State() != Locked {
		t.Fatalf("%v, state %v", err, v.State())
	}
	wantNames(t, open2(t, dir, "third"), "web")

	if _, err := v.NewRecoveryKey(); !errors.Is(err, ErrLocked) {
		t.Errorf("got %v", err)
	}
	if err := v.Unlock([]byte("third")); err != nil {
		t.Fatal(err)
	}
	next, err := v.NewRecoveryKey()
	if err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if err := v.Unlock([]byte(key)); !errors.Is(err, ErrWrong) {
		t.Errorf("the old recovery key gives %v", err)
	}
	if err := v.Unlock([]byte(next)); err != nil {
		t.Error(err)
	}
}

func TestEntryOfLockedVaultIsThereAfterUnlock(t *testing.T) {
	// Short texts would turn up in encrypted data by chance.
	const sshKey, unsaved, plain = "web server key", "unsaved draft", "plain text of the draft"
	v, dir, _ := created(t, 0)
	id := put(t, v, sshKey, "old")
	v.Lock()
	// The later of two waiting versions counts, whatever their files are called. Each comes from another qfiles.
	for _, data := range []string{"1", "2", "3", "4", "new"} {
		if _, err := open(t, dir, 0).Put(Entry{ID: id, Kind: SSHKey, Name: sshKey, Data: []byte(data)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := v.Put(Entry{Kind: UnsavedChange, Name: unsaved, Data: []byte(plain)}); err != nil {
		t.Fatal(err)
	}
	if s, err := v.Status(); err != nil || s != (Status{State: Locked, Waiting: 6, RecoveryKey: true}) {
		t.Errorf("got %+v, %v", s, err)
	}
	if _, err := v.List(); !errors.Is(err, ErrLocked) {
		t.Errorf("got %v", err)
	}
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	wantNames(t, v, unsaved, sshKey)
	if e, err := v.Get(id); err != nil || string(e.Data) != "new" {
		t.Errorf("got %q, %v", e.Data, err)
	}
	if s, _ := v.Status(); s.Waiting != 0 {
		t.Errorf("%d entries still wait", s.Waiting)
	}
	assertEncrypted(t, dir, unsaved, plain, sshKey)
}

// assertEncrypted fails where a file below dir holds one of the texts or is open to others.
func assertEncrypted(t *testing.T, dir string, texts ...string) {
	t.Helper()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if testwait.OpenToOthers(info) {
			t.Errorf("%s has mode %v", path, info.Mode())
		}
		if d.IsDir() {
			return nil
		}
		b, err := os.ReadFile(path)
		for _, text := range texts {
			if bytes.Contains(b, []byte(text)) {
				t.Errorf("%s holds %q", path, text)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPasswordsAndUnknownKindsAreRefused(t *testing.T) {
	v, _, _ := created(t, 0)
	for _, e := range []Entry{{Kind: "password", Name: "a"}, {Name: "a"}, {Kind: SSHKey}} {
		if _, err := v.Put(e); err == nil {
			t.Errorf("%+v is accepted", e)
		}
	}
	// An entry of a newer qfiles waits for that and is not lost.
	if _, err := v.kit.AddPending([]byte(`{"id":"x","kind":"future","name":"later"}`)); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	wantNames(t, v)
	if s, err := v.Status(); err != nil || s.Waiting != 1 {
		t.Errorf("got %+v, %v", s, err)
	}
}

func TestTwoInstances(t *testing.T) {
	v, dir, _ := created(t, 0)
	other := open(t, dir, 0)
	if _, err := other.Create([]byte("mine")); err == nil || other.State() != Locked {
		t.Errorf("a second vault: %v, state %v", err, other.State())
	}
	if err := other.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, one := range []*Vault{v, other} {
		wg.Go(func() {
			for range 5 {
				if _, err := one.Put(Entry{Kind: SSHKey, Name: "n"}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	wantNames(t, v, slices.Repeat([]string{"n"}, 10)...)

	// What a locked qfiles adds and an open one deletes shows in the other.
	entries, _ := v.List()
	for _, e := range entries {
		if err := other.Delete(e.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := v.Delete(entries[0].ID); err != nil {
		t.Errorf("deleting twice: %v", err)
	}
	put(t, open(t, dir, 0), "waiting", "x")
	wantNames(t, v, "waiting")
	wantNames(t, other, "waiting")
	if _, err := v.Get(entries[0].ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestInterruptedCreate(t *testing.T) {
	v, dir, _ := created(t, 0)
	v.Lock()
	// The key file is the last the kit writes, and the recovery key comes after it.
	for _, name := range []string{"recovery.age", "key.age"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
		if name == "recovery.age" {
			if s, err := v.Status(); err != nil || s.RecoveryKey || s.State != Locked {
				t.Errorf("got %+v, %v", s, err)
			}
		}
	}
	again := open(t, dir, 0)
	if again.State() != Absent {
		t.Fatalf("state %v", again.State())
	}
	if _, err := again.Create([]byte("again")); err != nil {
		t.Fatal(err)
	}
	wantNames(t, open2(t, dir, "again"))
}

func TestDamagedFileIsNamedAndLeftAlone(t *testing.T) {
	for _, name := range []string{"entries.age", "key.age", "pending"} {
		v, dir, _ := created(t, 0)
		put(t, v, "web", "x")
		v.Lock()
		path := filepath.Join(dir, name)
		if name == "pending" {
			put(t, v, "waiting", "x")
			files, err := filepath.Glob(filepath.Join(path, "*.age"))
			if err != nil || len(files) != 1 {
				t.Fatal(files, err)
			}
			path = files[0]
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		b = b[:len(b)-3]
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		err = v.Unlock([]byte(pass))
		if err == nil || errors.Is(err, ErrWrong) && name != "key.age" || v.State() != Locked {
			t.Errorf("%s: %v, state %v", name, err, v.State())
		}
		if name != "key.age" && (!errors.Is(err, kit.ErrDamaged) || !strings.Contains(err.Error(), path)) {
			t.Errorf("%s: %v", name, err)
		}
		if now, _ := os.ReadFile(path); !bytes.Equal(now, b) {
			t.Errorf("%s was written", name)
		}
	}
}

func TestUnreadableFolderIsAnErrorOfStatus(t *testing.T) {
	testwait.NotOnWindows(t, "Windows takes a file in place of the folder for nothing at all")
	// A file in place of the folder fails for root as well.
	dir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(dir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := open(t, dir, 0).Status(); err == nil {
		t.Error("no error")
	}
}

func TestLockDropsKeyAndContent(t *testing.T) {
	v, _, _ := created(t, 0)
	id := put(t, v, "web", "x")
	changes := 0
	v.Watch(func() { changes++ })
	v.Lock()
	if _, err := v.kit.Identity(); !errors.Is(err, kit.ErrLocked) {
		t.Errorf("the key is still there: %v", err)
	}
	if _, err := v.kit.Document(); !errors.Is(err, kit.ErrLocked) {
		t.Errorf("the content is still there: %v", err)
	}
	if _, err := v.Get(id); !errors.Is(err, ErrLocked) {
		t.Errorf("got %v", err)
	}
	if v.State() != Locked || v.timer != nil || changes != 1 {
		t.Errorf("state %v, %d changes", v.State(), changes)
	}
}

func TestLocksWithoutUse(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const idle = 10 * time.Minute
		v, _, _ := created(t, idle)
		id := put(t, v, "web", "x")
		for range 3 {
			time.Sleep(idle - time.Minute)
			if _, err := v.Get(id); err != nil {
				t.Fatal(err)
			}
		}
		time.Sleep(idle - time.Second)
		if v.State() != Open {
			t.Error("locked too early")
		}
		time.Sleep(checkEvery + time.Second)
		if v.State() != Locked {
			t.Error("still open")
		}
		if err := v.Unlock([]byte(pass)); err != nil {
			t.Fatal(err)
		}
		// After a sleep of the device the time is over before the timer fires.
		v.mu.Lock()
		v.used = v.used.Add(-idle)
		v.mu.Unlock()
		if s, err := v.Status(); err != nil || s.State != Locked {
			t.Errorf("got %+v, %v", s, err)
		}

		forever, _, _ := created(t, 0)
		time.Sleep(100 * time.Hour)
		if forever.State() != Open {
			t.Error("locked although it stays open")
		}
	})
}

// TestClockIsFine fails with any clock that ticks too rarely to tell two versions apart. The smallest of many steps
// counts, because the system can pause the test at any time.
func TestClockIsFine(t *testing.T) {
	smallest := time.Hour
	for range 50 {
		from := now()
		to := now()
		for to.Equal(from) {
			to = now()
		}
		smallest = min(smallest, to.Sub(from))
	}
	if smallest > 100*time.Microsecond {
		t.Errorf("the clock moves on in steps of %v", smallest)
	}
}

// TestLastVersionCountsWithoutAPause puts two versions of each entry straight after each other.
func TestLastVersionCountsWithoutAPause(t *testing.T) {
	v, dir, _ := created(t, 0)
	v.Lock()
	// The waiting entry of another qfiles is one this Vault cannot remove.
	other := open(t, dir, 0)
	var ids []string
	for range 60 {
		id := put(t, v, "draft", "old")
		if _, err := other.Put(Entry{ID: id, Kind: SSHKey, Name: "draft", Data: []byte("new")}); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	old := 0
	for _, id := range ids {
		e, err := v.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if string(e.Data) != "new" {
			old++
		}
	}
	if old != 0 {
		t.Errorf("%d of %d entries hold the older version", old, len(ids))
	}
}

// TestChangesOfLockedVault puts an entry again and again and takes another one out while the vault is locked.
func TestChangesOfLockedVault(t *testing.T) {
	v, dir, _ := created(t, 0)
	kept, gone := put(t, v, "kept", "first"), put(t, v, "gone", "x")
	v.Lock()
	for _, text := range []string{"second", "third"} {
		if _, err := v.Put(Entry{ID: kept, Kind: UnsavedChange, Name: "kept", Data: []byte(text)}); err != nil {
			t.Fatal(err)
		}
	}
	short := put(t, v, "short", "x")
	// The waiting entry of another qfiles is one this Vault cannot remove.
	other := open(t, dir, 0)
	for _, id := range []string{gone, short} {
		if err := other.Discard(id); err != nil {
			t.Fatal(err)
		}
	}
	if s, err := v.Status(); err != nil || s.Waiting != 4 {
		t.Errorf("got %+v, %v", s, err)
	}
	if err := v.Unlock([]byte(pass)); err != nil {
		t.Fatal(err)
	}
	wantNames(t, v, "kept")
	if e, err := v.Get(kept); err != nil || string(e.Data) != "third" {
		t.Errorf("got %+v, %v", e, err)
	}
}

// TestEntryOfAnotherKindStays stands for an earlier qfiles that meets a kind it does not know.
func TestEntryOfAnotherKindStays(t *testing.T) {
	stranger := Entry{ID: "1", Kind: "from-tomorrow", Name: "stranger", Data: []byte("x")}
	raw, err := document{Schema: schema, Entries: []Entry{stranger}}.encode()
	if err != nil {
		t.Fatal(err)
	}
	waiting, err := json.Marshal(stranger)
	if err != nil {
		t.Fatal(err)
	}
	d, done, err := read(raw, []kit.Pending{{Name: "waiting", Payload: waiting}})
	if err != nil || len(done) != 0 {
		t.Errorf("took %q, %v", done, err)
	}
	d.put(Entry{ID: "2", Kind: SSHKey, Name: "key"})
	if raw, err = d.encode(); err != nil {
		t.Fatal(err)
	}
	d, _, err = read(raw, nil)
	if err != nil || len(d.Entries) != 2 || d.Entries[0].Name != "stranger" || string(d.Entries[0].Data) != "x" {
		t.Errorf("got %+v, %v", d, err)
	}
}

// TestVaultFromBeforeTokens reads a document as the first qfiles with a vault wrote it.
func TestVaultFromBeforeTokens(t *testing.T) {
	d, _, err := read([]byte(`{"schema":1,"entries":[{"id":"1","kind":"ssh-key","name":"web","changed":"2026-01-02T03:04:05Z","data":"eA=="}]}`), nil)
	if err != nil || len(d.Entries) != 1 || string(d.Entries[0].Data) != "x" {
		t.Fatalf("got %+v, %v", d, err)
	}
	d.put(Entry{ID: "2", Kind: GitToken, Name: "mine"})
	if err := d.Entries[1].check(); err != nil || d.Schema != 1 {
		t.Errorf("schema %d, %v", d.Schema, err)
	}
}
