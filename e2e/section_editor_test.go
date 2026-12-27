package e2e

import (
	"crypto/rand"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// atStart is what the editor says once a file is open.
const atStart = "line 1, column 1"

// sectionEditor edits a file of this device.
func sectionEditor(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	editIn(t, c, s, localPlace(t, c, c.home))
}

// sectionEditorHosts edits files on every host, also those of root.
func sectionEditorHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			p := hostPlace(t, h, "/home/"+userPassword)
			editIn(t, c, s, p)
			reopen(t, c, s, p)
			h.editHosts(t, c, s)
			h.editSecret(t, c, s)
			h.loseEditor(t, c, s, p)
		})
	}
}

// read returns the content of the file name at p, byte for byte.
func (p place) read(t *testing.T, name string) string {
	t.Helper()
	out, err := p.sh(`cat "$1/`+name+`"`, p.dir)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (p place) run(t *testing.T, script string) {
	t.Helper()
	if _, err := p.sh(`cd "$1" && `+script, p.dir); err != nil {
		t.Fatal(err)
	}
}

// saveWith types text and saves. The wait before makes sure that the last toast has gone, so that the same one is written
// to the screen again.
func saveWith(term *terminal, text string) {
	term.t.Helper()
	time.Sleep(testwait.Scaled(kit.ToastDuration))
	term.send(text)
	term.waitNext("●")
	term.send(keySave)
}

// quitEditor closes the tab of a saved editor and quits, since ctrl+c only copies in a text.
func quitEditor(term *terminal) {
	term.t.Helper()
	term.send("\x1d\x03") // ctrl+], then ctrl+c
	term.exit(0)
}

// editIn changes a file with a byte order mark and mixed line breaks, and then one that changes from outside.
func editIn(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	p.run(t, `printf '\357\273\277one\r\ntwo\nthree' >notes`)
	term := c.start(t, s.qfiles, p.at+"/notes")
	term.waitNext("> [ ]   notes")
	term.send("\r")
	term.waitNext(atStart)
	term.send(keySave)
	term.waitNext("Saved: notes")
	if got := p.read(t, "notes"); got != "\xef\xbb\xbfone\r\ntwo\nthree" {
		t.Errorf("saving without a change made it %q", got)
	}
	saveWith(term, "my ")
	term.waitNext("Saved: notes")
	if got := p.read(t, "notes"); got != "\xef\xbb\xbfmy one\r\ntwo\nthree" {
		t.Errorf("the file holds %q", got)
	}

	p.run(t, "echo outside >notes")
	saveWith(term, "new ")
	term.answer("has changed since it was read", "\x1b")
	term.waitNext("Not saved")
	if got := p.read(t, "notes"); got != "outside\n" {
		t.Errorf("the file was overwritten with %q", got)
	}
	term.send(keySave)
	term.answer("has changed since it was read", "e")
	term.waitNext("Saved: notes")
	if got := p.read(t, "notes"); got != "\xef\xbb\xbfmy new one\r\ntwo\nthree" {
		t.Errorf("the file holds %q", got)
	}
	// Everything is saved, so quitting asks nothing.
	quitEditor(term)
}

// reopen finds the file an earlier qfiles has edited in the quick access.
func reopen(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	term := c.start(t, s.qfiles, t.TempDir())
	term.waitNext("This folder is empty.")
	term.send("o")
	term.waitNext("Type to search")
	term.send(p.at + "/notes\r")
	term.waitNext(atStart)
	quitEditor(term)
}

// nature is everything that saving must keep beside the content.
func (h *host) nature(t *testing.T, file string) string {
	t.Helper()
	return h.asRoot(t, "sh", "-c", `stat -c '%U:%G %a %i' "$1"; stat -c %C "$1" 2>/dev/null || echo no context
if command -v getfattr >/dev/null; then getfattr --absolute-names -d -m - "$1"; fi`, "sh", file)
}

// editHosts changes /etc/hosts with sudo, then once more after a change from outside. The file is a mount of its own in a
// container, so nothing can take its place.
func (h *host) editHosts(t *testing.T, c *client, s *scenario) {
	t.Helper()
	const file = "/etc/hosts"
	old, nature := h.asRoot(t, "cat", file), h.nature(t, file)
	t.Cleanup(func() { mustRun(t, old, "docker", "exec", "--interactive", h.container, "sh", "-c", "cat >"+file) })
	check := func(want string) {
		t.Helper()
		if got := h.asRoot(t, "cat", file); got != want {
			t.Errorf("%s holds %q, want %q", file, got, want)
		}
		if got := h.nature(t, file); got != nature {
			t.Errorf("%s was %s and is %s", file, nature, got)
		}
	}
	term := c.start(t, s.qfiles, h.name+":"+file)
	term.waitNext("rw-r--r-- root:root")
	term.send("\r")
	term.waitNext(atStart)
	saveWith(term, "# mine ")
	term.answer("System folder", "y")
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	term.waitNext("Saved: hosts")
	check("# mine " + old)

	h.asRoot(t, "sh", "-c", "echo '# outside' >>"+file)
	saveWith(term, "too ")
	term.answer("has changed since it was read", "e")
	term.answer("System folder", "y")
	term.waitNext("Saved: hosts")
	check("# mine too " + old)
	quitEditor(term)
}

// editSecret changes a file only root can read, and looks for its content on this device.
func (h *host) editSecret(t *testing.T, c *client, s *scenario) {
	t.Helper()
	const file = "/root/e2e-editor"
	mark := rand.Text()
	h.asRoot(t, "sh", "-c", `umask 077; echo "$2" >"$1"`, "sh", file, mark)
	t.Cleanup(func() { h.asRoot(t, "rm", file) })
	nature := h.nature(t, file)
	kept := func() {
		t.Helper()
		if out, _ := c.run(t, "", "find", c.home, "-type", "f", "-exec", "grep", "-l", mark, "{}", "+"); out != "" {
			t.Errorf("this device holds the content in %s", out)
		}
	}
	term := c.start(t, s.qfiles, h.name+":"+file)
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	term.waitNext("rw------- root:root")
	term.send("\r")
	term.waitNext(atStart)
	kept()
	saveWith(term, "my ")
	term.waitNext("Saved: e2e-editor")
	if got := h.asRoot(t, "cat", file); got != "my "+mark+"\n" || h.nature(t, file) != nature {
		t.Errorf("the file holds %q and is %s", got, h.nature(t, file))
	}
	kept()
	quitEditor(term)
	kept()
}

// loseEditor takes the connection away while a file is saved, and saves it again over a new one.
func (h *host) loseEditor(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	signal := func(name, program string) {
		t.Helper()
		h.asRoot(t, "sh", "-c", `for p in /proc/[0-9]*; do
if grep -q "^Name:.$2" "$p/status" && grep -q "^Uid:.$(id -u "$3")" "$p/status"; then kill -s "$1" "${p#/proc/}"; fi
done 2>/dev/null; true`, "sh", name, program, userPassword)
	}
	p.run(t, "echo old >lost")
	term := c.start(t, s.qfiles, p.at+"/lost")
	term.waitNext("> [ ]   lost")
	term.send("\r")
	term.waitNext(atStart)
	// The service stands still, so that the save is under way when the connection goes.
	signal("STOP", "sftp-server")
	saveWith(term, "my ")
	term.waitNext("saving")
	signal("KILL", "sshd")
	signal("KILL", "sftp-server")
	term.waitNext("Not saved")
	if got := p.read(t, "lost"); got != "old\n" {
		t.Errorf("the file holds %q", got)
	}
	term.send(keySave)
	term.waitNext("Saved: lost")
	testwait.Until(t, stepTimeout, "the new content", func() bool { return p.read(t, "lost") == "my old\n" })
	quitEditor(term)
}
