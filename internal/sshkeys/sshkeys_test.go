package sshkeys

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	files "github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const pass = "correct horse"

// world is an open vault with its keys and a person who opens it again.
type world struct {
	*testing.T
	dir   string
	vault *vault.Vault
	keys  *Keys
	// asked counts the questions, which answer ends.
	asked  int
	answer func() error
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{T: t, dir: t.TempDir()}
	kept, err := store.Open(w.dir)
	w.ok(err)
	w.vault, err = vault.New(vault.Options{Dir: filepath.Join(kept.Local(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	w.ok(err)
	_, err = w.vault.Create([]byte(pass))
	w.ok(err)
	t.Cleanup(w.vault.Lock)
	w.answer = func() error { return w.vault.Unlock([]byte(pass)) }
	w.keys = New(w.vault, kept.Keys, func(context.Context) error {
		if w.vault.State() == vault.Open {
			return nil
		}
		w.asked++
		return w.answer()
	})
	return w
}

func (w *world) ok(err error) {
	w.Helper()
	if err != nil {
		w.Fatal(err)
	}
}

func (w *world) generate(name string, hosts ...string) store.Key {
	w.Helper()
	key, err := w.keys.Generate(name, hosts)
	w.ok(err)
	return key
}

// login is a connection to the agent for hosts, or nil where there is none.
func (w *world) login(own string, hosts ...string) agent.ExtendedAgent {
	w.Helper()
	l := w.keys.For(w.Context(), hosts, own)
	if l == nil {
		return nil
	}
	here, there := net.Pipe()
	done := make(chan struct{})
	go func() { defer close(done); l.Serve(there) }()
	w.Cleanup(func() { _ = here.Close(); <-done })
	return agent.NewClient(here)
}

func (w *world) names(a agent.Agent) []string {
	w.Helper()
	keys, err := a.List()
	w.ok(err)
	var out []string
	for _, k := range keys {
		out = append(out, k.Comment)
	}
	return out
}

func public(t *testing.T, key store.Key) ssh.PublicKey {
	t.Helper()
	out, _, _, _, err := ssh.ParseAuthorizedKey([]byte(key.Public))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (w *world) signs(a agent.Agent, key ssh.PublicKey) {
	w.Helper()
	data := []byte("a login")
	sig, err := a.Sign(key, data)
	w.ok(err)
	w.ok(key.Verify(data, sig))
}

// ownAgent is an ssh-agent of the person with one key.
func (w *world) ownAgent() (socket string, key ssh.PublicKey) {
	w.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	w.ok(err)
	ring := agent.NewKeyring()
	w.ok(ring.Add(agent.AddedKey{PrivateKey: private, Comment: "own"}))
	dir, err := os.MkdirTemp("", "qf")
	w.ok(err)
	w.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket = filepath.Join(dir, "agent")
	l, err := net.Listen("unix", socket)
	w.ok(err)
	w.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() { defer conn.Close(); _ = agent.ServeAgent(ring, conn) }()
		}
	}()
	signer, err := ssh.NewSignerFromKey(private)
	w.ok(err)
	return socket, signer.PublicKey()
}

func TestPrivateHalfStaysInTheVault(t *testing.T) {
	w := newWorld(t)
	key := w.generate("my key\nsecond line", "web1")
	if !strings.HasPrefix(key.Public, "ssh-ed25519 ") || strings.Contains(key.Public, "\n") {
		t.Errorf("public half %q", key.Public)
	}
	w.signs(w.login("", "web1"), public(t, key))
	e, err := w.vault.Get(key.ID)
	w.ok(err)
	body := bytes.Split(e.Data, []byte("\n"))[2]
	err = filepath.WalkDir(w.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		text, err := os.ReadFile(path)
		if bytes.Contains(text, []byte("PRIVATE KEY")) || bytes.Contains(text, body) {
			t.Errorf("%s holds the private half", path)
		}
		return err
	})
	w.ok(err)
}

func TestOfferedKeys(t *testing.T) {
	w := newWorld(t)
	if w.login("", "web1") != nil {
		t.Error("an agent without any key")
	}
	w.generate("any")
	w.generate("web", "web1", "web2")
	w.generate("db", "db1")
	socket, _ := w.ownAgent()
	for _, c := range []struct {
		hosts []string
		open  []string
		// locked is nil where ssh is left alone.
		locked []string
	}{
		{[]string{"web1"}, []string{"web", "own", "any"}, []string{"own", "web"}},
		{[]string{"deploy@WEB2:2222"}, []string{"web", "own", "any"}, []string{"own", "web"}},
		{[]string{"cache", "db1"}, []string{"db", "own", "any"}, []string{"own", "db"}},
		{[]string{"cache"}, []string{"own", "any"}, nil},
	} {
		w.ok(w.vault.Unlock([]byte(pass)))
		if got := w.names(w.login(socket, c.hosts...)); !slices.Equal(got, c.open) {
			t.Errorf("%q with an open vault: %q, want %q", c.hosts, got, c.open)
		}
		w.vault.Lock()
		a := w.login(socket, c.hosts...)
		if a == nil || c.locked == nil {
			if a != nil || c.locked != nil {
				t.Errorf("%q with a locked vault: %v, want %q", c.hosts, a, c.locked)
			}
		} else if got := w.names(a); !slices.Equal(got, c.locked) {
			t.Errorf("%q with a locked vault: %q, want %q", c.hosts, got, c.locked)
		}
	}
	if w.asked != 0 {
		t.Error("offering a key opens the vault")
	}
}

func TestLockedVaultOpensForTheKeyAHostTakes(t *testing.T) {
	w := newWorld(t)
	first, second := w.generate("first", "web1"), w.generate("second", "web1")
	socket, own := w.ownAgent()
	w.vault.Lock()
	a := w.login(socket, "web1")
	w.signs(a, own)
	if w.asked != 0 {
		t.Error("a key of the person opens the vault")
	}
	w.signs(a, public(t, first))
	if w.asked != 1 {
		t.Errorf("asked %d times, want 1", w.asked)
	}

	// A no counts for the whole login, and the keys of the person still work.
	w.vault.Lock()
	w.answer = func() error { return errors.New("no") }
	a = w.login(socket, "web1")
	for _, key := range []store.Key{first, second} {
		if _, err := a.Sign(public(t, key), nil); err == nil {
			t.Error("a locked vault signs")
		}
	}
	w.signs(a, own)
	if w.asked != 2 {
		t.Errorf("asked %d times, want 2", w.asked)
	}
}

// TestNobodyIsAskedForAKey covers a login in the background and one that has asked before.
func TestNobodyIsAskedForAKey(t *testing.T) {
	w := newWorld(t)
	key := w.generate("web", "web1")
	w.vault.Lock()
	refuses := func(l files.Login) {
		t.Helper()
		if _, err := (&served{login: l.(*login)}).Sign(public(t, key), nil); !errors.Is(err, fsys.ErrUnasked) {
			t.Errorf("error %v", err)
		}
	}
	refuses(w.keys.For(fsys.Quiet(t.Context()), []string{"web1"}, ""))
	if w.asked != 0 {
		t.Errorf("asked %d times, want 0", w.asked)
	}

	l := w.keys.For(t.Context(), []string{"web1"}, "")
	l.Prepare()
	if w.asked != 1 || w.vault.State() != vault.Open {
		t.Errorf("asked %d times, want 1", w.asked)
	}
	w.signs(&served{login: l.(*login)}, public(t, key))
	w.vault.Lock()
	refuses(l)
	if w.asked != 1 {
		t.Errorf("asked %d times, want 1", w.asked)
	}
}

// TestNoCountsForTheOperation says no once for all logins of an operation, also for those at the same time.
func TestNoCountsForTheOperation(t *testing.T) {
	w := newWorld(t)
	key := w.generate("web", "web1", "web2")
	w.vault.Lock()
	yes := w.answer
	no := errors.New("no")
	w.answer = func() error { return no }
	sign := func(ctx context.Context, host string) error {
		_, err := (&served{login: w.keys.For(ctx, []string{host}, "").(*login)}).Sign(public(t, key), nil)
		return err
	}
	wantAsked := func(n int) {
		t.Helper()
		if w.asked != n {
			t.Errorf("asked %d times, want %d", w.asked, n)
		}
	}

	one, end := fsys.AsOne(t.Context())
	var all sync.WaitGroup
	for _, host := range []string{"web1", "web1", "web2"} {
		all.Go(func() {
			if err := sign(one, host); !errors.Is(err, no) {
				t.Errorf("error %v", err)
			}
		})
	}
	all.Wait()
	wantAsked(1)
	w.ok(w.vault.Unlock([]byte(pass)))
	w.ok(sign(one, "web1"))
	w.vault.Lock()
	end()

	// A login that ends during the question leaves it open.
	one, end = fsys.AsOne(t.Context())
	defer end()
	given, cancel := context.WithCancel(one)
	w.answer = func() error { cancel(); return given.Err() }
	if err := sign(given, "web1"); !errors.Is(err, context.Canceled) {
		t.Errorf("error %v", err)
	}
	wantAsked(2)
	w.answer = yes
	w.ok(sign(one, "web1"))
	wantAsked(3)
}

func TestAgentTakesNoOrders(t *testing.T) {
	w := newWorld(t)
	key := w.generate("web", "web1")
	a := w.login("", "web1")
	_, private, err := ed25519.GenerateKey(rand.Reader)
	w.ok(err)
	for name, err := range map[string]error{"add": a.Add(agent.AddedKey{PrivateKey: private}), "remove": a.Remove(public(t, key)),
		"remove all": a.RemoveAll(), "lock": a.Lock([]byte("x")), "unlock": a.Unlock([]byte("x"))} {
		if err == nil {
			t.Errorf("%s works", name)
		}
	}
	w.signs(a, public(t, key))
}

func TestImport(t *testing.T) {
	w := newWorld(t)
	_, private, err := ed25519.GenerateKey(rand.Reader)
	w.ok(err)
	block, err := ssh.MarshalPrivateKeyWithPassphrase(private, "", []byte("secret"))
	w.ok(err)
	text := pem.EncodeToMemory(block)
	for _, wrong := range []string{"", "other"} {
		if _, err := w.keys.Import("id", nil, text, []byte(wrong)); !errors.Is(err, ErrPassphrase) {
			t.Errorf("passphrase %q: %v", wrong, err)
		}
	}
	key, err := w.keys.Import("id", []string{"web1"}, text, []byte("secret"))
	w.ok(err)
	signer, err := ssh.NewSignerFromKey(private)
	w.ok(err)
	w.signs(w.login("", "web1"), signer.PublicKey())

	if _, err := w.keys.Import("again", nil, text, []byte("secret")); !errors.Is(err, ErrKnown) {
		t.Errorf("the same key again: %v", err)
	}
	if _, err := w.keys.Import("public", nil, []byte(key.Public), nil); !errors.Is(err, ErrNoKey) {
		t.Errorf("a public key: %v", err)
	}

	w.ok(w.keys.Assign(key.ID, []string{"db1"}))
	if w.login("", "web1") != nil || w.login("", "db1") == nil {
		t.Error("the hosts have not changed")
	}
	w.ok(w.keys.Delete(key.ID))
	if known, err := w.keys.List(); err != nil || len(known) != 0 {
		t.Errorf("after the end: %v, %v", known, err)
	}
	if _, err := w.vault.Get(key.ID); !errors.Is(err, vault.ErrNotFound) {
		t.Errorf("the vault still has the key: %v", err)
	}
}

func TestParseHosts(t *testing.T) {
	got, bad := ParseHosts(" web1, deploy@Web2:22  web1 fe80::1,")
	if want := []string{"web1", "web2", "fe80::1"}; !slices.Equal(got, want) || bad != "" {
		t.Errorf("hosts %q, %q, want %q", got, bad, want)
	}
	for _, text := range []string{"web1 -oProxyCommand=x", "a/b"} {
		if _, bad := ParseHosts(text); bad == "" {
			t.Errorf("%q is taken", text)
		}
	}
}
