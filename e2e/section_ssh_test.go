package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const keyPassphrase = "e2e pass phrase"

// The tabs open an empty folder in the home directory, which says so once the host is connected.
const (
	emptyFolder = "empty"
	connected   = "This folder is empty."
)

// sectionSSH connects qfiles to every host in every way a person logs in.
func sectionSSH(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			c := newClient(t, s.hosts)
			known := c.setUpLogins(t, s.hosts, h)
			h.run(t, "mkdir", "/home/"+userPassword+"/"+emptyFolder)

			checkPassword(t, c, s, h)
			checkPinned(t, c, s)
			checkKeys(t, c, s, known)
		})
	}
}

// checkKeys logs in with every kind of key and meets a new and a changed host. known is the file for the new one.
func checkKeys(t *testing.T, c *client, s *scenario, known string) {
	t.Helper()
	for _, name := range []string{"agent", "jump"} {
		term := c.start(t, s.qfiles, name+":"+emptyFolder)
		term.waitNext(connected)
		term.send("q")
		term.exit(0)
	}
	term := c.start(t, s.qfiles, "passphrase:"+emptyFolder)
	term.answer("Enter passphrase", "wrong\r")
	term.answer("The last answer was wrong", keyPassphrase+"\r")
	term.waitNext(connected)
	term.send("q")
	term.exit(0)

	term = c.start(t, s.qfiles, "new:"+emptyFolder)
	term.answer("SHA256:", "y")
	term.waitNext(connected)
	term.send("q")
	term.exit(0)
	if keys, err := os.ReadFile(known); err != nil || !strings.HasPrefix(string(keys), "new ") {
		t.Errorf("ssh remembers %q, %v", keys, err)
	}

	term = c.start(t, s.qfiles, "changed:"+emptyFolder)
	term.waitNext("shows another key")
	term.send("q")
	term.exit(0)
	if strings.Contains(term.term.Output(), connected) {
		t.Error("qfiles connects to a host with a changed key")
	}
}

// checkPassword also opens a second tab and loses the connection.
func checkPassword(t *testing.T, c *client, s *scenario, h *host) {
	t.Helper()
	term := c.start(t, s.qfiles, "pw:"+emptyFolder)
	term.answer("password:", "wrong\r")
	term.answer("The last answer was wrong", s.hosts.password+"\r")
	term.waitNext(connected)
	term.send("t")
	term.waitNext("pw")
	mustRun(t, "", "docker", "exec", h.container, "sh", "-c",
		`for p in /proc/[0-9]*; do if tr '\0' ' ' <$p/cmdline 2>/dev/null | grep -q '^sshd.*: `+userPassword+`'; then kill "${p#/proc/}" || true; fi; done`)
	term.waitNext("not connected")
	if n := strings.Count(term.term.Output(), "SSH login"); n != 2 {
		t.Errorf("%d questions for one login with a wrong answer and a second tab, want 2", n)
	}
	term.send("R")
	term.answer("password:", s.hosts.password+"\r")
	term.send("!")
	term.waitNext("Run a command")
	term.send("echo back\r")
	term.waitNext("Ended with code 0.")
	term.send("q")
	term.exit(0)
	if strings.Contains(term.term.Output(), s.hosts.password) {
		t.Error("the screen shows the password")
	}
}

// checkPinned starts with a pinned tab on a host, which connects only once someone looks at it.
func checkPinned(t *testing.T, c *client, s *scenario) {
	t.Helper()
	dir := filepath.Join(c.home, ".qatlas", "files")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "tabs.yaml")
	writeFile(t, file, "tabs:\n  - host: pw\n    path: ~/"+emptyFolder+"\n", 0o600)
	defer func() { _ = os.Remove(file) }()
	here := t.TempDir()
	writeFile(t, filepath.Join(here, "only-here"), "", 0o600)
	term := c.start(t, s.qfiles, here)
	term.waitNext("■ " + emptyFolder)
	term.waitNext("only-here")
	time.Sleep(time.Second) // for a login that must not come
	if strings.Contains(term.term.Output(), "SSH login") {
		t.Error("the start logs in for a tab nobody looks at")
	}
	term.send("\x1b[5;5~") // ctrl+pgup, the previous tab
	term.answer("password:", s.hosts.password+"\r")
	term.waitNext(connected)
	term.send("q")
	term.exit(0)
}

// setUpLogins replaces the configuration by one name for every way to log in to h. It returns the file for the key
// of the host "new".
func (c *client) setUpLogins(t *testing.T, all *hosts, h *host) string {
	t.Helper()
	dir := filepath.Join(c.home, ".ssh")
	locked, other := filepath.Join(dir, "locked"), filepath.Join(dir, "other")
	key, err := os.ReadFile(all.fileKey)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, locked, string(key), 0o600)
	mustRun(t, "", "ssh-keygen", "-q", "-p", "-P", "", "-N", keyPassphrase, "-f", locked)
	mustRun(t, "", "ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-C", "", "-f", other)
	otherKey := mustRun(t, "", "ssh-keygen", "-y", "-f", other)

	known, newKnown := filepath.Join(dir, "known_hosts"), filepath.Join(dir, "known_new")
	var keys strings.Builder
	for _, k := range h.keys {
		fmt.Fprintf(&keys, "%s %s\n", h.name, k)
	}
	writeFile(t, known, keys.String()+"changed "+otherKey, 0o600)
	writeFile(t, filepath.Join(dir, "config"), fmt.Sprintf(`Include names
Host jump
  ProxyJump agent
  Port 22
Host changed
  HostKeyAlias changed
  StrictHostKeyChecking no
Host new
  HostKeyAlias new
  StrictHostKeyChecking ask
  UserKnownHostsFile %s
Host pw passphrase
  IdentityAgent none
Host *
  HostName 127.0.0.1
  Port %s
  User %s
  HostKeyAlias %s
  UserKnownHostsFile %s
  GlobalKnownHostsFile /dev/null
  StrictHostKeyChecking yes
`, newKnown, h.port, userPassword, h.name, known), 0o600)
	writeFile(t, filepath.Join(dir, "names"), "Host pw\n  PreferredAuthentications password\n"+
		"Host passphrase\n  IdentityFile "+locked+"\n", 0o600)
	return newKnown
}
