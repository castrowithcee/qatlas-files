package e2e

import (
	"path/filepath"
	"testing"
)

// gitScript makes a repository with an entry in each state, and an ignored one inside it.
const gitScript = `set -e
export GIT_CONFIG_NOSYSTEM=1 GIT_AUTHOR_NAME=e2e GIT_AUTHOR_EMAIL=e2e@example.com GIT_COMMITTER_NAME=e2e GIT_COMMITTER_EMAIL=e2e@example.com
git init -q ops && cd ops && git checkout -q -b topic
printf 'code/\n' >.gitignore; echo 1 >edited.txt; echo 1 >kept.txt
git add . && git commit -q -m first
echo 2 >edited.txt; echo 1 >fresh.txt
git init -q code`

// sectionGit proves that the list shows what git says and that a pinned project is kept.
func sectionGit(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	if out, err := c.run(t, "", "/bin/sh", "-c", "cd '"+c.home+"' && "+gitScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term := c.start(t, s.qfiles, filepath.Join(c.home, "ops"))
	// The signs come into the rows one by one, so the words for the marked entry prove the state.
	for _, text := range []string{"git: topic", "ignored", "ops looks like a project"} {
		term.waitFor(text)
	}
	term.send("P")
	term.waitFor("Pin project")
	term.waitFor("Repository")
	term.waitFor("code")
	term.send("\r")
	term.waitFor("Pinned: ops")
	term.send("q")
	term.exit(0)
	out, err := c.run(t, "", "/bin/cat", filepath.Join(c.home, ".qatlas/files/projects.yaml"))
	if want := "version: 1\nprojects:\n  - path: ~/ops\n"; err != nil || out != want {
		t.Errorf("projects.yaml holds %q, want %q, %v", out, want, err)
	}
}
