package e2e

import "testing"

// rangeScript makes a repository with two branches that split after "base".
const rangeScript = `set -e
cd "$HOME" && git init -q pair && cd pair && git checkout -q -b main
git config user.name e2e && git config user.email e2e@example.com
echo 1 >shared.txt; git add . && git commit -q -m base
git checkout -q -b feature; echo "a new line" >added.txt; git add . && git commit -q -m "feature work"
git checkout -q main; echo 2 >shared.txt; git commit -q -am "main work"`

// compareBranches compares a branch with the one that is checked out, since their common base and then in full. sh
// runs a script where the project lies.
func compareBranches(t *testing.T, s *scenario, c *client, at string, sh func(string) (string, error)) {
	t.Helper()
	if out, err := sh(rangeScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term := c.start(t, s.qfiles, at)
	term.waitNext("git: main")
	term.send("G")
	term.waitNext("Everything is committed.")
	term.send("B")
	term.waitNext("feature work")
	term.send("feature\x12") // the order of the list depends on the time, so the filter finds the branch
	term.waitNext("since the common base")
	term.waitNext("added.txt")
	// The redraw writes only what changed, so each step waits for a name that is new on the screen.
	term.send(":")
	term.waitNext("ommand")
	term.send("merge base\r")
	term.waitNext("shared.txt")
	term.send("q")
	term.exit(0)
}
