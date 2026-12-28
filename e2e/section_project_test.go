package e2e

import "testing"

// projectScript makes a repository with two changes. Its hook refuses a commit until .git/allow is there.
const projectScript = `set -e
cd "$HOME" && git init -q ledger && cd ledger && git checkout -q -b topic
git config user.name e2e && git config user.email e2e@example.com
echo "price 41" >book.txt; echo 1 >other.txt
git add . && git commit -q -m first
echo "price 42" >book.txt; echo 2 >other.txt
printf '#!/bin/sh\ntest -e .git/allow || { echo "the hook ran"; exit 1; }\n' >.git/hooks/pre-commit; chmod +x .git/hooks/pre-commit`

// commitFile stages one of two changed files of a project at the terminal and commits it, first refused by a hook. sh
// runs a script where the project lies.
func commitFile(t *testing.T, s *scenario, c *client, at string, sh func(string) (string, error)) {
	t.Helper()
	if out, err := sh(projectScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term := c.start(t, s.qfiles, at)
	term.waitFor("git: topic")
	term.send("G")
	term.waitFor("no remote branch")
	term.send("\x1b[B\x1b[B") // past the headings to the first file
	term.waitFor("price 42")
	term.send("s")
	term.waitFor("staged: 1")
	term.send("K")
	term.waitFor("Commit in ledger on topic")
	term.send("raise the price" + keySave)
	term.waitFor("the hook ran")
	term.answer("Git did not commit in ledger.", "\x1b")
	// A key right behind escape would read as one with alt, so the screen has to come back first.
	term.waitNext("Commit in ledger on topic")
	if out, err := sh(`: >"$HOME/ledger/.git/allow"`); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term.send(keySave)
	term.waitToast("Committed")
	// The other file is marked now. Discarding it keeps its content in the trash.
	term.send("d")
	term.answer("Discard the changes", "y")
	term.waitFor("Everything is committed.")
	term.send("q")
	term.exit(0)
	out, err := sh(`cd "$HOME/ledger" && git log -1 --format=%s && git show --format= --name-only && git status --porcelain && cat other.txt
cat "$HOME/.local/share/Trash/files/other.txt" "$HOME/.Trash/other.txt" 2>/dev/null || true`)
	if want := "raise the price\nbook.txt\n1\n2\n"; err != nil || out != want {
		t.Errorf("git says %q, want %q, %v", out, want, err)
	}
}

// sectionProject commits a part of the changes of a project on this device and compares two branches of another.
func sectionProject(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	sh := func(script string) (string, error) { return c.run(t, "", "/bin/sh", "-c", script) }
	commitFile(t, s, c, c.home+"/ledger", sh)
	compareBranches(t, s, c, c.home+"/pair", sh)
	blameFile(t, s, c, c.home+"/annals", sh)
}

// sectionProjectHosts does the same on every host with the git there.
func sectionProjectHosts(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			sh := func(script string) (string, error) {
				return runCommand(t, nil, "", "docker", "exec", "--user", userPassword, "--env", "HOME=/home/"+userPassword, h.container, "sh", "-c", script)
			}
			t.Cleanup(func() {
				if _, err := sh(`cd "$HOME" && rm -rf ledger pair .local/share/Trash`); err != nil {
					t.Error(err)
				}
			})
			c := newClient(t, s.hosts)
			commitFile(t, s, c, h.name+":ledger", sh)
			compareBranches(t, s, c, h.name+":pair", sh)
			blameFile(t, s, c, h.name+":annals", sh)
		})
	}
}
