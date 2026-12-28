package e2e

import (
	"path/filepath"
	"testing"
)

// syncScript makes the repository ledger with a remote, to which someone has pushed a commit from another clone.
const syncScript = `set -e
export GIT_AUTHOR_NAME=e2e GIT_AUTHOR_EMAIL=e2e@example.com GIT_COMMITTER_NAME=e2e GIT_COMMITTER_EMAIL=e2e@example.com
cd "$HOME" && git init -q first && cd first && git checkout -q -b topic
echo 1 >book.txt && git add . && git commit -q -m first
cd .. && git clone -q --bare first far.git && git clone -q far.git ledger && git clone -q far.git other
cd other && echo 2 >theirs.txt && git add . && git commit -q -m "from elsewhere" && git push -q origin topic`

// apartScript lets both sides of the branch feature get a commit.
const apartScript = `set -e
export GIT_AUTHOR_NAME=e2e GIT_AUTHOR_EMAIL=e2e@example.com GIT_COMMITTER_NAME=e2e GIT_COMMITTER_EMAIL=e2e@example.com
cd "$HOME/other" && git fetch -q && git checkout -q -b feature origin/feature && git commit -q --allow-empty -m theirs && git push -q origin feature
cd "$HOME/ledger" && git commit -q --allow-empty -m mine`

// syncRepo pulls, makes a branch, pushes it and has a later push refused, all at the terminal. sh runs a script where the
// repository lies.
func syncRepo(t *testing.T, s *scenario, c *client, at string, sh func(string) (string, error)) {
	t.Helper()
	if out, err := sh(syncScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term := c.start(t, s.qfiles, at)
	term.waitFor("git: topic")
	term.send("G")
	term.waitFor("nothing to commit")
	term.send("p")
	term.waitToast("Done: pull topic")
	term.send("n")
	term.waitFor("Name of the new branch in ledger")
	term.send("feature\r")
	term.waitToast("Now on feature.")
	term.waitFor("no remote branch")
	term.send("P")
	term.waitToast("Done: push feature")
	if out, err := sh(apartScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term.send("P")
	term.answer("Git did not push in ledger.", "y")
	term.waitToast("Done: fetch in")
	term.send("h")
	term.waitFor("from elsewhere")
	term.send("/from elsewhere\r\r")
	term.waitFor("A theirs.txt")
	term.send("q")
	term.exit(0)
	out, err := sh(`cd "$HOME/ledger" && git log --format=%s && git rev-parse --abbrev-ref @{upstream} && git log -1 --format=%s origin/feature
git -C "$HOME/far.git" log -1 --format=%s feature`)
	if want := "mine\nfrom elsewhere\nfirst\norigin/feature\ntheirs\ntheirs\n"; err != nil || out != want {
		t.Errorf("git says %q, want %q, %v", out, want, err)
	}
}

// sectionSync exchanges commits with a remote on this device.
func sectionSync(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	syncRepo(t, s, c, filepath.Join(c.home, "ledger"), func(script string) (string, error) { return c.sh(t, script) })
}

// sectionSyncHosts does the same on every host with the git there.
func sectionSyncHosts(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			sh := func(script string) (string, error) {
				return runCommand(t, nil, "", "docker", "exec", "--user", userPassword, "--env", "HOME=/home/"+userPassword, h.container, "sh", "-c", script)
			}
			t.Cleanup(func() {
				if _, err := sh(`cd "$HOME" && rm -rf first far.git ledger other`); err != nil {
					t.Error(err)
				}
			})
			syncRepo(t, s, newClient(t, s.hosts), h.name+":ledger", sh)
		})
	}
}
