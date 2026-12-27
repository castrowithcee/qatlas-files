package e2e

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// makePair makes two files to swap, and seePair shows what is in them and every other name.
const (
	makePair = `echo 1 >"$1/first"; echo 2 >"$1/second"`
	seePair  = `cd "$1" && cat first second && ls -A`
)

// swapNames swaps two names in the list of qfiles and takes that back. answer gives qfiles what it asks for.
func swapNames(t *testing.T, c *client, s *scenario, p place, answer func(*terminal)) {
	t.Helper()
	p.run(t, makePair)
	holds := func(want string) {
		t.Helper()
		testwait.Until(t, stepTimeout, "the names in "+p.at, func() bool {
			got, err := p.sh(seePair, p.dir)
			return err == nil && got == want+"first\nsecond\n"
		})
	}
	term := c.start(t, s.qfiles, p.at)
	term.waitNext("second")
	term.send(" \x1b[B r")
	term.waitNext("was first")
	term.send(strings.Repeat("\x1b[3~", len("first")) + "second\x1b[B" + strings.Repeat("\x7f", len("second")) + "first" + keySave)
	term.waitNext("Nothing is replaced")
	holds("1\n2\n")
	term.send("y")
	if answer != nil {
		answer(term)
	}
	holds("2\n1\n")
	term.waitNext("Done")
	term.send("\x1ay")
	holds("1\n2\n")
	// A second "Done" in the place of the first one may never be written, so the list of the jobs tells.
	term.send("mj")
	term.waitNext("undo: rename")
	term.send("q")
	term.exit(0)
}

// sectionRename proves that a list renames several entries of this device.
func sectionRename(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	swapNames(t, c, s, localPlace(t, c, c.home), nil)
}

// sectionRenameHosts proves the same on every host, with the rights of the user and with sudo.
func sectionRenameHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			swapNames(t, c, s, hostPlace(t, h, "/home/"+userPassword), nil)
			dir := strings.TrimSpace(h.asRoot(t, "mktemp", "-d", "/srv/qf.XXXXXX"))
			h.asRoot(t, "chmod", "755", dir)
			t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
			ofRoot := place{at: h.name + ":" + dir, dir: dir, sh: func(script, dir string) (string, error) {
				return runCommand(t, nil, "", "docker", "exec", h.container, "sh", "-c", script, "sh", dir)
			}}
			swapNames(t, c, s, ofRoot, func(term *terminal) {
				term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
			})
		})
	}
}
