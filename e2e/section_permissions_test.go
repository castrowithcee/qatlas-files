package e2e

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const keyF2 = "\x1bOQ"

// sectionPermissions changes what belongs to root, and what lies in /etc, on every host.
func sectionPermissions(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			h.changeTree(t, c, s)
			h.changeSystem(t, c, s)
		})
	}
}

// changeTree gives a tree of root to another user. A link leads out of it.
func (h *host) changeTree(t *testing.T, c *client, s *scenario) {
	t.Helper()
	dir := strings.TrimSpace(h.asRoot(t, "sh", "-c", `d=$(mktemp -d /srv/qf.XXXXXX); chmod 755 "$d"; cd "$d"; mkdir -p first/sub outside
echo 1 >first/one; echo 2 >first/sub/two; echo 3 >outside/three; chmod 4755 first/one; ln -s ../outside first/out; ln -s ../outside/three first/away; echo "$d"`))
	t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
	state := func() string {
		return h.asRoot(t, "sh", "-c", `cd "$1" && stat -c '%n %U %G %a' first first/one first/sub first/sub/two outside outside/three`, "sh", dir)
	}
	term := c.start(t, s.qfiles, h.name+":"+dir)
	term.waitNext("outside/")
	term.send("a")
	term.waitNext("everything in the folders too")
	// Its content as well, another owner, the same group, then the values for folders and those for files.
	term.send(" \t" + userNoPasswd + "\t\t\x150750\t\t\t\t\t\x15?640" + keyF2)
	term.waitNext("Change 4 entries?")
	term.send("y")
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	want := strings.ReplaceAll("first USER root 750\nfirst/one USER root 4640\nfirst/sub USER root 750\nfirst/sub/two USER root 640\n", "USER", userNoPasswd) +
		"outside root root 755\noutside/three root root 644\n"
	got := ""
	defer func() {
		if got != want {
			t.Logf("the host has\n%s", got)
		}
	}()
	testwait.Until(t, stepTimeout, "the new owner and permissions", func() bool { got = state(); return got == want })
	term.waitNext("Done")
	term.send("q")
	term.exit(0)
}

// changeSystem deletes a file in /etc, reached through a link, after a no and a yes to the warning.
func (h *host) changeSystem(t *testing.T, c *client, s *scenario) {
	t.Helper()
	const file = "/etc/qfiles-e2e"
	place := hostPlace(t, h, "/home/"+userPassword)
	h.asRoot(t, "touch", file)
	h.run(t, "ln", "-s", "/etc", place.dir+"/link")
	there := func() bool {
		return strings.TrimSpace(h.asRoot(t, "sh", "-c", "ls "+file+" 2>/dev/null || true")) != ""
	}
	term := c.start(t, s.qfiles, place.at+"/link/qfiles-e2e")
	term.waitNext("rw-r--r-- root:root")
	term.send("d")
	term.answer("System folder", "\x1b")
	term.waitNext("Stopped")
	if !there() {
		t.Fatal("the file is gone after a no")
	}
	term.send("q")
	term.exit(0)

	term = c.start(t, s.qfiles, place.at+"/link/qfiles-e2e")
	term.waitNext("rw-r--r-- root:root")
	term.send("d")
	term.answer("System folder", "y")
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	testwait.Until(t, stepTimeout, "the file to go", func() bool { return !there() })
	term.waitNext("Done")
	term.send("q")
	term.exit(0)
	h.asRoot(t, "sh", "-c", "rm -r /root/.local/share/Trash/files/qfiles-e2e /root/.local/share/Trash/info/qfiles-e2e.trashinfo")
}
