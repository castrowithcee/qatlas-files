package e2e

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/vault"
)

// originScript makes repositories that git reaches at https://example.com/tool and at git@example.com:listed, so that no test needs the internet.
const originScript = `set -e
export GIT_AUTHOR_NAME=e2e GIT_AUTHOR_EMAIL=e2e@example.com GIT_COMMITTER_NAME=e2e GIT_COMMITTER_EMAIL=e2e@example.com
cd "$HOME" && mkdir origin && git init -q origin/tool && cd origin/tool
echo 1 >cloned.txt && git add . && git commit -q -m first
git config --global url."$HOME/origin/".insteadOf https://example.com/
cp -R "$HOME/origin/tool" "$HOME/origin/listed"
git config --global --add url."$HOME/origin/".insteadOf git@example.com:`

// clone clones at the terminal into the folder of the settings, with a password in the URL, and proves that the
// project opens, is pinned on at and keeps no password. sh runs a script where the clone lies.
func clone(t *testing.T, s *scenario, c *client, at, host string, sh func(string) (string, error)) {
	t.Helper()
	if out, err := sh(originScript); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	term := c.start(t, s.qfiles, at)
	term.waitFor("origin")
	term.send("@")
	term.waitFor("Clone a repository")
	term.send("\x1b[200~https://me:secretword@example.com/tool\x1b[201~")
	term.waitFor("https://example.com/tool")
	term.send("\r")
	term.waitFor("cloned.txt")
	term.waitToast("Done: clone tool")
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

// gitHost plays the Gitea of a person with two repositories, the first of which clone has cloned. It wants token.
func gitHost(t *testing.T, token string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Header.Get("Authorization") != "token "+token:
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/api/v1/user":
			fmt.Fprint(w, `{"id":7,"login":"me"}`)
		case r.URL.Path == "/api/v1/repos/search" && r.URL.Query().Get("uid") == "7":
			fmt.Fprint(w, `{"ok":true,"data":[{"full_name":"me/tool","private":true,"updated_at":"2026-01-01T12:00:00Z","ssh_url":"git@example.com:tool","clone_url":"https://example.com/tool"},
				{"full_name":"me/listed","updated_at":"2026-01-02T12:00:00Z","ssh_url":"git@example.com:listed","clone_url":"https://example.com/listed"}]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	return server.URL
}

// cloneListed clones a repository from the list of an account after clone, and proves that the token of the account is
// nowhere the clone lies.
func cloneListed(t *testing.T, s *scenario, c *client, at string, sh func(string) (string, error)) {
	t.Helper()
	token := rand.Text()
	files, err := store.Open(filepath.Join(c.home, ".qatlas", "files"))
	if err != nil {
		t.Fatal(err)
	}
	v, err := vault.New(vault.Options{Dir: filepath.Join(files.Local(), "vault"), Idle: func() time.Duration { return 0 }, WorkFactor: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.Create([]byte(vaultPassphrase)); err != nil {
		t.Fatal(err)
	}
	_, err = accounts.New(v, files.Accounts, nil).Add(store.Account{Service: string(accounts.Gitea), Address: gitHost(t, token), Name: "mine"}, []byte(token))
	v.Lock()
	if err != nil {
		t.Fatal(err)
	}
	term := c.start(t, s.qfiles, at)
	term.waitFor("origin")
	term.send("@")
	term.waitFor("Open the vault")
	term.send("\r")
	term.answerSecret("Passphrase", vaultPassphrase)
	term.waitFor("me/listed")
	term.waitFor("cloned, private")
	term.send("listed\r")
	term.waitFor("git@example.com:listed")
	term.send(keySave)
	term.waitToast("Done: clone listed")
	term.waitFor("cloned.txt")
	term.send("q")
	term.exit(0)
	if strings.Contains(term.term.Output(), token) {
		t.Error("the screen showed the token")
	}
	out, err := sh(`cat "$HOME/repos/listed/cloned.txt" && git -C "$HOME/repos/listed" config remote.origin.url && grep -r ` + token + ` "$HOME/repos" "$HOME/origin" "$HOME/.gitconfig" || true`)
	if err != nil || out != "1\ngit@example.com:listed\n" {
		t.Errorf("the clone holds %q, %v", out, err)
	}
}

// sectionClone clones a repository on this device.
func sectionClone(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	sh := func(script string) (string, error) { return c.run(t, "", "/bin/sh", "-c", script) }
	clone(t, s, c, c.home, "  - ", sh)
	cloneListed(t, s, c, c.home, sh)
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
			c := newClient(t, s.hosts)
			clone(t, s, c, h.name+":", "  - host: "+h.name+"\n    ", sh)
			cloneListed(t, s, c, h.name+":", sh)
		})
	}
}
