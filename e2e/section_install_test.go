package e2e

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// The places of qfiles on a host, for one user and for all.
const (
	ownProgram    = "/home/" + userPassword + "/.local/bin/qfiles"
	sharedProgram = "/usr/local/bin/qfiles"
)

// sectionInstallHosts installs qfiles on every host from here, starts it there, removes it and updates one for all users.
// The hosts find no name of the internet meanwhile.
func sectionInstallHosts(t *testing.T, s *scenario) {
	dir := buildReleases(t)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			h.cutOff(t)
			one := *s.hosts
			one.all = []*host{h}
			c := newClient(t, &one)
			h.refuseForeign(t, c, dir)

			h.run(t, "mkdir", "/home/"+userPassword+"/only-there")
			t.Cleanup(func() { h.run(t, "rmdir", "/home/"+userPassword+"/only-there") })
			term := c.listHosts(t, dir, "trusted")
			term.send("I")
			term.answer("Install qfiles v0.1.1 on "+h.name+"?", "y")
			h.waitVersion(t, ownProgram, "v0.1.1")
			term.waitToast("Done: Install qfiles v0.1.1")
			term.send("s")
			term.waitNext("only-there")
			term.send("q")
			term.waitNext("CONNECTION")
			h.removeQfiles(t, term)
			h.updateShared(t, term, dir, s.hosts.password)
			term.send("q")
			term.exit(0)
		})
	}
}

// cutOff takes the names of the internet away from the host until the test ends.
func (h *host) cutOff(t *testing.T) {
	t.Helper()
	h.asRoot(t, "sh", "-c", "cat /etc/resolv.conf >/root/resolv && echo 'nameserver 127.0.0.1' >/etc/resolv.conf")
	t.Cleanup(func() { h.asRoot(t, "sh", "-c", "cat /root/resolv >/etc/resolv.conf && rm /root/resolv") })
	if got := h.asRoot(t, "sh", "-c", "getent hosts github.com || echo unknown"); got != "unknown\n" {
		t.Fatalf("the host still reaches %s", got)
	}
}

// listHosts shows the list of hosts in a qfiles v0.1.1, with a server whose releases are signed by key.
func (c *client) listHosts(t *testing.T, dir, key string) *terminal {
	t.Helper()
	qfiles := filepath.Join(dir, "v0.1.1")
	term := c.start(t, filepath.Join(dir, "fakerelease"), "serve", filepath.Join(dir, key), "v0.1.1="+qfiles, "--", qfiles, c.home)
	term.waitFor("bin/")
	term.send(":")
	term.waitNext("ommand")
	term.send("hosts\r")
	term.waitNext(userPassword + "@127.0.0.1")
	return term
}

// refuseForeign is an installation from a release that someone else has signed.
func (h *host) refuseForeign(t *testing.T, c *client, dir string) {
	t.Helper()
	term := c.listHosts(t, dir, "foreign")
	term.send("I")
	term.answer("Install qfiles v0.1.1 on "+h.name+"?", "y")
	term.waitToast("Not complete: Install qfiles v0.1.1")
	term.send("q")
	term.exit(0)
	if left := h.run(t, "sh", "-c", "ls -A ~/.local/bin 2>/dev/null; true"); left != "" {
		t.Fatalf("a release with a foreign signature leaves %q", left)
	}
}

func (h *host) waitVersion(t *testing.T, program, version string) {
	t.Helper()
	testwait.Until(t, 2*stepTimeout, version+" on "+h.name, func() bool {
		return h.run(t, "sh", "-c", `"$1" version 2>/dev/null; true`, "sh", program) == "qfiles "+version+"\n"
	})
}

func (h *host) removeQfiles(t *testing.T, term *terminal) {
	t.Helper()
	term.send(":")
	term.waitNext("ommand")
	term.send("remove qfiles\r")
	term.answer("Remove qfiles v0.1.1 from "+h.name+"?", "y")
	term.waitToast("qfiles is gone from " + h.name)
	left := h.run(t, "sh", "-c", `cd && find .local -name '*qfiles*'; ls -d .qatlas/files`)
	if left != ".qatlas/files\n" {
		t.Errorf("after the removal the host has %q", left)
	}
}

// updateShared brings the qfiles of all users up to date, which needs sudo.
func (h *host) updateShared(t *testing.T, term *terminal, dir, password string) {
	t.Helper()
	mustRun(t, "", "docker", "cp", filepath.Join(dir, "v0.1.0"), h.container+":"+sharedProgram)
	h.asRoot(t, "chown", "root:root", sharedProgram)
	h.asRoot(t, "chmod", "755", sharedProgram)
	t.Cleanup(func() {
		h.asRoot(t, "rm", "-f", sharedProgram, "/usr/local/bin/qsn", "/usr/local/bin/qsnip", "/usr/local/share/man/man1/qfiles.1")
	})
	term.send("R")
	// The terminal may get the cell in two parts.
	term.waitNext("(v0.1.1 is out)")
	term.send("I")
	term.answer("Update qfiles on "+h.name+" from v0.1.0 to v0.1.1?", "y")
	term.answer("System folder", "y")
	term.answer("Your password for sudo on "+h.name, password+"\r")
	h.waitVersion(t, sharedProgram, "v0.1.1")
	term.waitToast("Done: Install qfiles v0.1.1")
	if got := h.asRoot(t, "readlink", "/usr/local/bin/qsn", "/usr/local/bin/qsnip"); got != "qfiles\nqfiles\n" {
		t.Errorf("after the update the short names are %q", got)
	}
	if got := h.asRoot(t, "sh", "-c", `stat -c '%U:%G %a' "$1"; ls -A /usr/local/bin | grep '^\.'; ls /usr/local/share/man/man1`, "sh", sharedProgram); got != "root:root 755\nqfiles.1\n" {
		t.Errorf("after the update the host has %q", got)
	}
	if found := strings.TrimSpace(h.run(t, "sh", "-c", `ls "$1" 2>/dev/null; true`, "sh", ownProgram)); found != "" {
		t.Errorf("the update also makes %s", found)
	}
}
