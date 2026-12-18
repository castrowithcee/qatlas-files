package e2e

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/sshkeys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

const vaultPassphrase = "e2e-vault-passphrase"

// sectionKeys logs in with keys that are nowhere but in the vault.
func sectionKeys(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			c := newClient(t, s.hosts)
			for _, e := range c.env {
				name, value, _ := strings.Cut(e, "=")
				t.Setenv(name, value)
			}
			v := newVaultKeys(t, filepath.Join(c.home, "vault"))
			t.Run("only the vault", func(t *testing.T) { checkOnlyVault(t, c, h, v) })
			t.Run("own agent", func(t *testing.T) { checkOwnAgent(t, c, h, v) })
			t.Run("forwarded agent", func(t *testing.T) { checkForwarded(t, c, h, v) })
		})
	}
	t.Run("qfiles", func(t *testing.T) { checkKeysInQfiles(t, s, s.hosts.all[0]) })
}

// vaultKeys is a vault whose person opens it when asked.
type vaultKeys struct {
	vault *vault.Vault
	keys  *sshkeys.Keys
	asked int
}

func newVaultKeys(t *testing.T, dir string) *vaultKeys {
	t.Helper()
	files, err := store.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	v := &vaultKeys{}
	v.vault, err = vault.New(vault.Options{Dir: filepath.Join(files.Local(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.vault.Create([]byte(vaultPassphrase)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.vault.Lock)
	v.keys = sshkeys.New(v.vault, files.Keys, func(context.Context) error {
		if v.vault.State() == vault.Open {
			return nil
		}
		v.asked++
		return v.vault.Unlock([]byte(vaultPassphrase))
	})
	return v
}

// configure gives the client a configuration without any key file that begins with options.
func (c *client) configure(t *testing.T, options string) {
	t.Helper()
	config := filepath.Join(c.home, ".ssh", "config")
	text, err := os.ReadFile(config + agentOnly)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, config, options+string(text), 0o600)
}

// allow lets a public key in on the host.
func (h *host) allow(t *testing.T, public string) {
	t.Helper()
	h.run(t, "sh", "-c", `echo "$1" >>"$HOME/.ssh/authorized_keys"`, "sh", public)
}

func connectWith(t *testing.T, v *vaultKeys, h *host) *ssh.Pool {
	t.Helper()
	pool, err := ssh.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	pool.AttachKeys(v.keys)
	ctx, stop := context.WithTimeout(t.Context(), testwait.Scaled(stepTimeout))
	defer stop()
	if err := pool.Connect(ctx, h.name); err != nil {
		t.Fatal(err)
	}
	return pool
}

func checkOnlyVault(t *testing.T, c *client, h *host, v *vaultKeys) {
	c.configure(t, "IdentityAgent none\n")
	key, err := v.keys.Generate("vault key", []string{h.name})
	if err != nil {
		t.Fatal(err)
	}
	h.allow(t, key.Public)
	v.vault.Lock()
	pool := connectWith(t, v, h)
	if v.asked != 1 {
		t.Errorf("asked %d times for the passphrase, want 1", v.asked)
	}
	for _, dir := range []string{c.home, os.TempDir()} {
		noPrivateKey(t, dir)
	}
	pool.Close()
	// With IdentitiesOnly, ssh takes a key of an agent only where it knows the public half.
	c.configure(t, "IdentityAgent none\nIdentitiesOnly yes\n")
	connectWith(t, v, h)
	if err := v.keys.Assign(key.ID, nil); err != nil {
		t.Fatal(err)
	}
}

// noPrivateKey looks through the folders of qfiles and the client below dir. Those of the hosts hold the keys of the
// test itself.
func noPrivateKey(t *testing.T, dir string) {
	t.Helper()
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if rel, _ := filepath.Rel(dir, path); dir == os.TempDir() && rel != "." && !strings.HasPrefix(rel, "qf") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err != nil || info.Size() > 1<<20 {
			return nil
		}
		if text, _ := os.ReadFile(path); bytes.Contains(text, []byte("PRIVATE KEY")) {
			t.Errorf("%s holds a private key", path)
		}
		return nil
	})
}

// checkOwnAgent needs no vault for a host none of its keys is for.
func checkOwnAgent(t *testing.T, c *client, h *host, v *vaultKeys) {
	c.configure(t, "")
	v.vault.Lock()
	before := v.asked
	connectWith(t, v, h)
	if v.asked != before || v.vault.State() != vault.Locked {
		t.Error("the login opens the vault")
	}
}

func checkForwarded(t *testing.T, c *client, h *host, v *vaultKeys) {
	c.configure(t, "ForwardAgent yes\n")
	if err := v.vault.Unlock([]byte(vaultPassphrase)); err != nil {
		t.Fatal(err)
	}
	known, err := v.keys.List()
	if err != nil || len(known) != 1 {
		t.Fatalf("keys %+v, %v", known, err)
	}
	if err := v.keys.Assign(known[0].ID, []string{h.name}); err != nil {
		t.Fatal(err)
	}
	pool := connectWith(t, v, h)
	var out, said strings.Builder
	code, err := pool.Host(h.name).Run(t.Context(), fsys.Command{Args: []string{"ssh-add", "-L"}, Stdout: &out, Stderr: &said})
	if err != nil || code != 0 {
		t.Fatalf("ssh-add: code %d, %v, %s", code, err, said.String())
	}
	own, err := c.run(t, "", "ssh-add", "-L")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(out.String()) != strings.TrimSpace(own) || strings.Contains(out.String(), strings.Fields(known[0].Public)[1]) {
		t.Errorf("the host sees\n%s\nwant the keys of the person alone\n%s", out.String(), own)
	}
}

// close closes a dialog. The page below it may be on the screen already, and the escape key waits a moment for what
// could follow it, so there is nothing to wait for but time.
func (p *terminal) close() {
	p.t.Helper()
	p.send("\x1b")
	time.Sleep(time.Second)
}

// checkKeysInQfiles makes a vault and a key in the interface and logs in with it.
func checkKeysInQfiles(t *testing.T, s *scenario, h *host) {
	c := newClient(t, s.hosts)
	c.configure(t, "IdentityAgent none\n")
	term := c.start(t, s.qfiles, c.home)
	term.waitFor("bin/")
	term.send("mv")
	term.waitNext("creates the vault")
	term.send("n")
	term.waitNext("New passphrase")
	term.send(vaultPassphrase + "\r")
	term.waitNext("once more")
	term.send(vaultPassphrase + "\r")
	term.waitNext("Write down the recovery key")
	term.close()
	term.send("n")
	term.waitNext("Hosts")
	term.send("web\t" + h.name + "\r")
	term.waitNext("ssh-ed25519")
	index := filepath.Join(c.home, ".qatlas", "files", "local", "keys.yaml")
	text, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	_, public, _ := strings.Cut(string(text), "public: ")
	public, _, _ = strings.Cut(public, "\n")
	h.allow(t, public)
	term.close()
	term.send("q")
	term.exit(0)

	const empty = "empty-keys"
	h.run(t, "mkdir", "/home/"+userPassword+"/"+empty)
	term = c.start(t, s.qfiles, h.name+":"+empty)
	term.answer("Passphrase or recovery key", vaultPassphrase+"\r")
	term.waitNext(connected)
	term.send("q")
	term.exit(0)
	noPrivateKey(t, c.home)
}
