package e2e

import (
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// outsideConfig opens every file in the external editor.
	outsideConfig = "version: 2\nstandard_editor: external\nopen_with:\n  - {name: Painter, command: paint, files: [\"*.png\"]}\n"
	// fakeEditor notes its copy and its user, and adds a line from the terminal. "fail" and "kill" break it off after a
	// change.
	fakeEditor = `#!/bin/sh
for copy; do :; done
echo "$(id -u) $copy" >>"$HOME/copies"
echo "editor ready"
read -r line
printf '%s\n' "$line" >>"$copy"
case $line in fail) exit 1 ;; kill) kill -9 $$ ;; esac
`
	fakePainter = "#!/bin/sh\necho \"$(id -u) $1\" >>\"$HOME/copies\"\nprintf '\\000painted' >>\"$1\"\n"
)

// newOutsideClient is a client with an editor called editor, which qfiles has to find.
func newOutsideClient(t *testing.T, h *hosts, editor string) *client {
	t.Helper()
	c := newClient(t, h)
	bin, files := filepath.Join(c.home, "bin"), filepath.Join(c.home, ".qatlas", "files")
	for _, dir := range []string{bin, files} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(bin, editor), fakeEditor, 0o700)
	writeFile(t, filepath.Join(bin, "paint"), fakePainter, 0o700)
	writeFile(t, filepath.Join(files, "config.yaml"), outsideConfig, 0o600)
	return c
}

// checkCopies returns the copies the programs had, one for each line of noted, and checks that none is left.
func checkCopies(t *testing.T, noted, uid string, count int, exists func(string) bool) []string {
	t.Helper()
	var out []string
	for line := range strings.Lines(noted) {
		who, at, _ := strings.Cut(strings.TrimSpace(line), " ")
		if who != uid {
			t.Errorf("the program ran as user %s", who)
		}
		if exists(at) || exists(filepath.Dir(at)) {
			t.Errorf("the copy %s is left", at)
		}
		out = append(out, at)
	}
	if len(out) != count {
		t.Errorf("%d programs ran, want %d:\n%s", len(out), count, noted)
	}
	return out
}

func (c *client) checkCopies(t *testing.T, count int) []string {
	t.Helper()
	noted, err := os.ReadFile(filepath.Join(c.home, "copies"))
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := c.run(t, "", "id", "-u")
	return checkCopies(t, string(noted), strings.TrimSpace(uid), count, func(path string) bool { _, err := os.Lstat(path); return err == nil })
}

// sectionExternal edits files of this device. Without VISUAL and EDITOR the first editor on PATH opens.
func sectionExternal(t *testing.T, s *scenario) {
	c := newOutsideClient(t, nil, "micro")
	editOutside(t, c, s, localPlace(t, c, c.home))
	c.checkCopies(t, 5)
}

// sectionExternalHosts edits files on every host, also those of root, and works on the host itself as root.
func sectionExternalHosts(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			c := newOutsideClient(t, s.hosts, "mine")
			c.env = append(c.env, "EDITOR=mine")
			editOutside(t, c, s, hostPlace(t, h, "/home/"+userPassword))
			h.editSecretOutside(t, c, s)
			c.checkCopies(t, 6)
			h.editAsRoot(t, c, s)
		})
	}
}

// editOutside changes a file, breaks the editor off, meets a change from outside and changes a picture.
func editOutside(t *testing.T, c *client, s *scenario, p place) {
	t.Helper()
	p.run(t, `printf 'one\n' >notes; printf '\211PNG\000' >picture.png`)
	// Every step has a qfiles of its own: only its first screen surely names the marked file.
	begin := func() *terminal {
		t.Helper()
		term := c.start(t, s.qfiles, p.at+"/notes")
		term.waitNext("> [ ]   notes")
		term.send("\r")
		term.waitNext("editor ready")
		return term
	}
	check := func(name, want string) {
		t.Helper()
		if got := p.read(t, name); got != want {
			t.Errorf("%s holds %q, want %q", name, got, want)
		}
	}
	for _, step := range []struct{ line, says string }{{"two", "Saved: notes"}, {"fail", "failed, and notes stays as it was"}, {"kill", "failed, and notes stays as it was"}} {
		term := begin()
		term.send(step.line + "\r")
		term.waitToast(step.says)
		check("notes", "one\ntwo\n")
		term.send("\x03")
		term.exit(0)
	}

	term := begin()
	p.run(t, "echo outside >notes")
	term.send("three\r")
	term.answer("has changed since it was read", "e")
	term.waitToast("Saved: notes")
	check("notes", "one\ntwo\nthree\n")
	quitEditor(term) // the text that could not be saved went on in the editor of qfiles

	term = c.start(t, s.qfiles, p.at+"/picture.png")
	term.waitNext("> [ ]   picture.png")
	term.send("j")
	term.waitNext("Painter")
	term.send("painter\r")
	term.waitToast("Saved: picture.png")
	check("picture.png", "\x89PNG\x00\x00painted")
	term.send("\x03")
	term.exit(0)
}

// editSecretOutside changes a file only root can read. Its copy lies in memory.
func (h *host) editSecretOutside(t *testing.T, c *client, s *scenario) {
	t.Helper()
	const file = "/root/e2e-external"
	mark := rand.Text()
	h.asRoot(t, "sh", "-c", `umask 077; echo "$2" >"$1"`, "sh", file, mark)
	t.Cleanup(func() { h.asRoot(t, "rm", file) })
	nature := h.nature(t, file)
	term := c.start(t, s.qfiles, h.name+":"+file)
	term.answer("Your password for sudo on "+h.name, s.hosts.password+"\r")
	term.waitNext("rw------- root:root")
	term.send("\r")
	term.waitNext("editor ready")
	term.send("mine\r")
	term.waitToast("Saved: e2e-external")
	if got := h.asRoot(t, "cat", file); got != mark+"\nmine\n" || h.nature(t, file) != nature {
		t.Errorf("the file holds %q and is %s", got, h.nature(t, file))
	}
	term.send("\x03")
	term.exit(0)
	if noted, _ := os.ReadFile(filepath.Join(c.home, "copies")); !strings.HasPrefix(lastCopy(string(noted)), "/dev/shm/") {
		t.Errorf("the copy was not in memory:\n%s", noted)
	}
	if out, _ := c.run(t, "", "find", c.home, "-type", "f", "-exec", "grep", "-l", mark, "{}", "+"); out != "" {
		t.Errorf("this device holds the content in %s", out)
	}
}

func lastCopy(noted string) string {
	fields := strings.Fields(noted)
	return fields[len(fields)-1]
}

// editAsRoot runs qfiles on the host for someone who is logged in as root. The editor is then root too.
func (h *host) editAsRoot(t *testing.T, c *client, s *scenario) {
	t.Helper()
	const dir, file = "/root/e2e-outside", "/root/e2e-outside/notes"
	mustRun(t, "", "docker", "cp", s.qfiles, h.container+":/e2e/qfiles")
	h.asRoot(t, "sh", "-c", `mkdir -p "$1/files" && printf %s "$2" >"$1/files/config.yaml" && printf %s "$3" >"$1/edit" && chmod 700 "$1/edit" && echo one >"$1/notes"`,
		"sh", dir, outsideConfig, fakeEditor)
	t.Cleanup(func() { h.asRoot(t, "rm", "-r", dir) })
	docker, err := exec.LookPath("docker")
	if err != nil {
		t.Fatal(err)
	}
	term := c.start(t, docker, "exec", "--interactive", "--tty", "--env", "TERM=xterm-256color", "--env", "LANG=C.UTF-8", "--env", "HOME="+dir,
		"--env", "QFILES_DIR="+dir+"/files", "--env", "EDITOR="+dir+"/edit", h.container, "/e2e/qfiles", file)
	term.waitNext("> [ ]   notes")
	term.send("\r")
	term.waitNext("editor ready")
	term.send("two\r")
	term.waitToast("Saved: notes")
	if got := h.asRoot(t, "cat", file); got != "one\ntwo\n" {
		t.Errorf("the file holds %q", got)
	}
	term.send("\x03")
	term.exit(0)
	checkCopies(t, h.asRoot(t, "cat", dir+"/copies"), "0", 1, func(path string) bool {
		return h.asRoot(t, "sh", "-c", `if [ -e "$1" ]; then echo there; fi`, "sh", path) != ""
	})
}
