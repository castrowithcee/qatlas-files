package e2e

import (
	"strings"
	"testing"
)

// blameScript makes a repository whose file was renamed and changed by its second commit, and has a line that is not
// committed.
const blameScript = `set -e
cd "$HOME" && git init -q annals && cd annals && git checkout -q -b main
git config user.name e2e && git config user.email e2e@example.com
printf 'one\ntwo\nthree\n' >old.txt; git add . && git commit -q -m first
git mv old.txt entries.txt && printf 'one\nTWO\nthree\n' >entries.txt && git add . && git commit -q -m "rename and change"
printf 'one\nTWO\nthree\nlocal\n' >entries.txt`

// blameFile shows the commit of each line of a file at the terminal, steps back to the file under its old name, and
// opens the commit of a line. sh runs a script where the project lies.
func blameFile(t *testing.T, s *scenario, c *client, at string, sh func(string) (string, error)) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := sh(`rm -rf "$HOME/annals"`); err != nil {
			t.Error(err)
		}
	})
	if out, err := sh(blameScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// The commits of a script may share a second, so nothing depends on their order.
	first, err := sh(`git -C "$HOME/annals" rev-parse --short=8 HEAD~1`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := sh(`git -C "$HOME/annals" rev-parse --short=8 HEAD`)
	if err != nil {
		t.Fatal(err)
	}
	first, second = strings.TrimSpace(first), strings.TrimSpace(second)
	term := c.start(t, s.qfiles, at+"/entries.txt")
	term.waitFor("local")
	term.send(":")
	term.waitNext("ommand")
	term.send("blame\r")
	term.waitFor("Not committed")
	term.waitFor(first)
	term.waitFor(second)
	// The second line comes from the commit that renamed the file, so the step back leads to the old name.
	term.send("\x1b[B")
	term.send("b")
	term.waitFor("old.txt")
	term.waitNext("two")
	term.send("}")
	term.waitNext("TWO")
	term.send("\r")
	term.waitFor("rename and change")
	term.send("q")
	term.exit(0)
}
