package e2e

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// keepTime is how long a change may wait before it is kept.
const keepTime = 2 * time.Second

// endWith sends a signal to the program and waits for its end.
func (p *terminal) endWith(signal syscall.Signal) {
	p.t.Helper()
	if err := syscall.Kill(p.term.Pid(), signal); err != nil {
		p.t.Fatal(err)
	}
	if _, err := p.term.Wait(testwait.Scaled(stepTimeout)); err != nil {
		p.t.Fatal(err)
	}
}

// sectionRecovery ends qfiles in every way that is not the choice of the person.
func sectionRecovery(t *testing.T, s *scenario) {
	for name, signal := range map[string]syscall.Signal{"kill": syscall.SIGKILL, "hangup": syscall.SIGHUP, "term": syscall.SIGTERM} {
		t.Run(name, func(t *testing.T) {
			c := newClient(t, nil)
			file := filepath.Join(c.home, "notes")
			writeFile(t, file, "old\n", 0o600)
			term := c.start(t, s.qfiles, file)
			term.waitNext("> [ ]   notes")
			term.send("\r")
			term.waitNext(atStart)
			term.send("my ")
			term.waitNext("modified")
			if signal == syscall.SIGKILL {
				time.Sleep(testwait.Scaled(keepTime))
			}
			term.endWith(signal)

			term = c.start(t, s.qfiles, c.home)
			term.waitNext("were not saved when")
			term.send("\r")
			term.waitNext(atStart)
			term.send(keyF2)
			term.waitNext("Saved: notes")
			if got, err := os.ReadFile(file); err != nil || string(got) != "my old\n" {
				t.Errorf("the file holds %q, %v", got, err)
			}
			term.send("\x03")
			term.exit(0)
			noChangeLeft(t, c)
		})
	}
}

// noChangeLeft fails where qfiles still keeps a change.
func noChangeLeft(t *testing.T, c *client) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(c.home, ".qatlas", "files", "local", "unsaved"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) || len(entries) != 0 {
		t.Errorf("qfiles still keeps %v, %v", entries, err)
	}
}

// sectionRecoveryHosts kills qfiles while it edits a file only root can read, with and without a vault.
func sectionRecoveryHosts(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			const file = "/root/e2e-recovery"
			inFile, typed := rand.Text(), rand.Text()
			h.asRoot(t, "sh", "-c", `umask 077; echo "$2" >"$1"`, "sh", file, inFile)
			t.Cleanup(func() { h.asRoot(t, "rm", file) })
			c := newClient(t, s.hosts)
			edit := func() {
				t.Helper()
				term := c.start(t, s.qfiles, h.name+":"+file)
				term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
				term.waitNext("rw------- root:root")
				term.send("\r")
				term.waitNext(atStart)
				term.send(typed)
				term.waitNext("modified")
				time.Sleep(testwait.Scaled(keepTime))
				term.endWith(syscall.SIGKILL)
				for _, mark := range []string{inFile, typed} {
					if out, _ := c.run(t, "", "find", c.home, "-type", "f", "-exec", "grep", "-l", mark, "{}", "+"); out != "" {
						t.Errorf("this device holds the text in %s", out)
					}
				}
			}
			edit()
			noChangeLeft(t, c)

			newVaultKeys(t, filepath.Join(c.home, ".qatlas", "files")).vault.Lock()
			edit()
			term := c.start(t, s.qfiles, c.home)
			term.waitNext("were not saved when")
			term.send("\r")
			term.answer("Passphrase or recovery key", vaultPassphrase+"\r")
			term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
			// The cursor stands on the first character.
			term.waitNext(typed[1:])
			term.waitNext(atStart)
			term.send(keyF2)
			term.waitNext("Saved: e2e-recovery")
			if got := h.asRoot(t, "cat", file); got != typed+inFile+"\n" {
				t.Errorf("the file holds %q", got)
			}
			term.send("\x03")
			term.exit(0)
			noChangeLeft(t, c)
		})
	}
}
