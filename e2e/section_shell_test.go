package e2e

import (
	"os"
	"path/filepath"
	"testing"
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
}
