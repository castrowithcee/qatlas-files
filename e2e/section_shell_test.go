package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// sectionShell opens a shell in the shown folder, comes back to the list, and lets the calling shell follow at the end.
func sectionShell(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	// bash drops a PS1 it inherits, so the shell gets its prompt from a file.
	writeFile(t, filepath.Join(c.home, "shrc"), "PS1='ready> '\n", 0o600)
	c.env = append(c.env, "ENV="+filepath.Join(c.home, "shrc"))
	for _, dir := range []string{"bin", "work", "work/inner"} {
		if err := os.MkdirAll(filepath.Join(c.home, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(s.qfiles, filepath.Join(c.home, "bin", "qfiles")); err != nil {
		t.Fatal(err)
	}
	term := c.start(t, "/bin/bash", "-c", `eval "$(qfiles shell-init bash)"; qfiles "$HOME/work"; echo "left in ${PWD#"$HOME"}."`)
	term.waitFor("inner")
	term.send("$")
	// What is typed before the shell reads is lost.
	term.waitFor("ready> ")
	term.send("echo shell in ${PWD#\"$HOME\"}.; mkdir made-there; exit\r")
	term.waitFor("shell in /work.")
	term.waitFor("made-there/")
	term.send("\x1b[H\r") // the first folder, inner
	term.waitFor("This folder is empty.")
	term.send("q")
	term.waitFor("left in /work/inner.")
	term.exit(0)

	picked := filepath.Join(c.home, "picked")
	if err := os.Mkdir(picked, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one.txt", "two.txt"} {
		writeFile(t, filepath.Join(picked, name), "", 0o600)
	}
	keepSnippet(t, c)
	term = c.start(t, s.qfiles, picked)
	runSnippet(term, "")
	term.send("q")
	term.exit(0)

	snipFromShell(t, s)
}

// snipFromShell picks a snippet with qfiles snip and, inside tmux, with qsn. Each runs in the folder of the caller.
func snipFromShell(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	for _, dir := range []string{".qatlas", "bin", "here"} {
		if err := os.MkdirAll(filepath.Join(c.home, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(c.home, ".qatlas", "snippets.yaml"),
		"version: 1\nsnippets:\n  - name: where\n    command: echo ran in ${PWD##*/}; exit 7\n", 0o600)
	for _, name := range []string{"qfiles", "qsn"} {
		if err := os.Symlink(s.qfiles, filepath.Join(c.home, "bin", name)); err != nil {
			t.Fatal(err)
		}
	}

	term := c.start(t, "/bin/sh", "-c", `cd "$HOME/here" && exec "$HOME/bin/qfiles" snip whe`)
	term.waitFor("enter choose")
	term.send("\r")
	term.waitFor("use line")
	term.send("\r")
	term.waitFor("ran in here")
	term.exit(7)

	// Without tmux this fails instead of leaving a part out: the runners install it.
	socket := filepath.Join(c.home, "tmux")
	tmux := func(args ...string) string {
		t.Helper()
		out, err := c.run(t, "", "tmux", append([]string{"-S", socket, "-f", "/dev/null"}, args...)...)
		if err != nil {
			t.Fatalf("tmux %q: %v\n%s", args, err, out)
		}
		return out
	}
	tmux("new-session", "-d", "-x", "100", "-y", "30",
		`cd "$HOME/here" && "$HOME/bin/qsn" whe; echo "ended with $?."; exec sleep 600`)
	t.Cleanup(func() { _, _ = c.run(t, "", "tmux", "-S", socket, "kill-server") })
	shows := func(text string) {
		t.Helper()
		var screen string
		testwait.Until(t, stepTimeout, text+" in tmux", func() bool {
			screen = tmux("capture-pane", "-p")
			return strings.Contains(screen, text)
		})
	}
	shows("enter choose")
	tmux("send-keys", "Enter")
	shows("use line")
	tmux("send-keys", "Enter")
	shows("ran in here")
	shows("ended with 7.")
}

// keepSnippet gives c a collection with one snippet, which counts the entries it gets.
func keepSnippet(t *testing.T, c *client) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(c.home, ".qatlas"), 0o700); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(c.home, ".qatlas", "snippets.yaml"),
		"version: 1\nsnippets:\n  - name: tally\n    command: n=$#; echo $(hostname) counts $n; echo {}\n", 0o600)
}

// runSnippet selects both files of the shown folder and runs the snippet on them, on host where that has a name.
func runSnippet(term *terminal, host string) {
	term.waitFor("two.txt")
	term.send(" \x1b[B ")
	term.send("&")
	term.waitFor("tally")
	term.send("\r")
	term.waitFor(host + " counts 2")
	term.waitFor("Ended with code 0.")
}

// sectionShellHosts opens a shell on every host in the shown folder, over the connection of the tab, and runs a command
// on an entry there.
func sectionShellHosts(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			c := newClient(t, s.hosts)
			work := "/home/" + userPassword + "/it's a shell"
			h.run(t, "mkdir", "-p", work+"/inner")
			t.Cleanup(func() { h.run(t, "rm", "-r", work) })
			term := c.start(t, s.qfiles, h.name+":"+work)
			term.waitFor("inner")
			term.send("$")
			term.waitFor(userPassword + "@" + h.name)
			term.send("echo shell on $(hostname) in ${PWD#\"$HOME\"}.; mkdir made-there; exit\r")
			term.waitFor("shell on " + h.name + " in /it's a shell.")
			term.waitFor("made-there/")
			term.send("!")
			term.waitFor("Run a command")
			term.send("echo $(hostname) has {}\r")
			term.waitFor(h.name + " has " + work + "/")
			term.waitFor("Ended with code 0.")
			term.send("q")
			term.exit(0)

			h.run(t, "mkdir", work+"/picked")
			h.run(t, "touch", work+"/picked/one.txt", work+"/picked/two.txt")
			keepSnippet(t, c)
			term = c.start(t, s.qfiles, h.name+":"+work+"/picked")
			runSnippet(term, h.name)
			term.send("q")
			term.exit(0)
		})
	}
}
