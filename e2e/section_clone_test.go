package e2e

import (
	"strings"
	"testing"
)

// originScript makes a repository that git reaches at https://example.com/tool, so that no test needs the internet.
const originScript = `set -e
export GIT_AUTHOR_NAME=e2e GIT_AUTHOR_EMAIL=e2e@example.com GIT_COMMITTER_NAME=e2e GIT_COMMITTER_EMAIL=e2e@example.com
cd "$HOME" && mkdir origin && git init -q origin/tool && cd origin/tool
echo 1 >cloned.txt && git add . && git commit -q -m first
git config --global url."$HOME/origin/".insteadOf https://example.com/`

// clone clones at the terminal into the folder of the settings, with a password in the URL, and proves that the
// project opens, is pinned on at and keeps no password. sh runs a script where the clone lies.
func clone(t *testing.T, s *scenario, c *client, at, host string, sh func(string) (string, error)) {
	t.Helper()
	if out, err := sh(originScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term := c.start(t, s.qfiles, at)
	term.waitFor("origin")
	term.send("C")
	term.waitFor("Clone a repository")
	term.send("\x1b[200~https://me:secretword@example.com/tool\x1b[201~")
	term.waitFor("https://example.com/tool")
	term.send("\r")
	term.waitFor("cloned.txt")
	term.waitFor("Done: clone tool")
	term.send("q")
	term.exit(0)
	if strings.Contains(term.term.Output(), "secretword") {
		t.Error("the screen showed the password")
	}
	out, err := sh(`cd "$HOME/repos" && ls -A && cat tool/cloned.txt && git -C tool status --porcelain && grep -r secretword . || true`)
	if err != nil || out != "tool\n1\n" {
		t.Errorf("the folder for clones holds %q, %v", out, err)
	}
	kept, err := c.run(t, "", "/bin/cat", c.home+"/.qatlas/files/projects.yaml")
	if err != nil || !strings.Contains(kept, host+"path: ~/repos/tool\n") {
		t.Errorf("projects.yaml holds %q, %v", kept, err)
	}
}

// sectionClone clones a repository on this device.
func sectionClone(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	clone(t, s, c, c.home, "  - ", func(script string) (string, error) { return c.run(t, "", "/bin/sh", "-c", script) })
}

// sectionCloneHosts clones a repository on every host with the git there.
func sectionCloneHosts(t *testing.T, s *scenario) {
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			sh := func(script string) (string, error) {
				return runCommand(t, nil, "", "docker", "exec", "--user", userPassword, "--env", "HOME=/home/"+userPassword, h.container, "sh", "-c", script)
			}
			t.Cleanup(func() {
				if _, err := sh(`cd "$HOME" && rm -rf origin repos .gitconfig`); err != nil {
					t.Error(err)
				}
			})
			clone(t, s, newClient(t, s.hosts), h.name+":", "  - host: "+h.name+"\n    ", sh)
		})
	}
}
