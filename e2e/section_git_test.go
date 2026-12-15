package e2e

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/projects"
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

// sectionGitHosts proves the same with the git of every host, over the connection of qfiles.
func sectionGitHosts(t *testing.T, s *scenario) {
	c := newClient(t, s.hosts)
	for _, e := range c.env {
		name, value, _ := strings.Cut(e, "=")
		t.Setenv(name, value)
	}
	pool, err := ssh.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	home := "/home/" + userPassword
	for _, h := range s.hosts.all {
		t.Run(h.name, func(t *testing.T) {
			h.run(t, "sh", "-c", "cd "+home+" && "+gitScript)
			f := sftp.New(pool.Host(h.name))
			defer f.Close()
			got, err := git.Read(t.Context(), f, home+"/ops", home+"/ops")
			if err != nil || got.Branch != "topic" {
				t.Fatalf("branch %q, %v", got.Branch, err)
			}
			said := h.run(t, "git", "-C", home+"/ops", "status", "--porcelain", "--ignored")
			for name, want := range map[string]struct {
				state git.State
				line  string
			}{"edited.txt": {git.Changed, " M edited.txt\n"}, "fresh.txt": {git.New, "?? fresh.txt\n"}, "code": {git.Ignored, "!! code/\n"}} {
				if state := got.State(name); state != want.state || !strings.Contains(said, want.line) {
					t.Errorf("%s has the state %d, git says %q", name, state, said)
				}
			}
			if state := got.State("kept.txt"); state != git.Clean {
				t.Errorf("kept.txt has the state %d", state)
			}
			repos, err := projects.Repos(t.Context(), f, home+"/ops")
			if want := []string{home + "/ops", home + "/ops/code"}; err != nil || !slices.Equal(repos, want) {
				t.Errorf("repositories %q, %v", repos, err)
			}
			mustRun(t, "", "docker", "exec", h.container, "cp", "-r", home+"/ops", home+"/foreign")
			var refused *git.Error
			if _, err := git.Read(t.Context(), f, home+"/foreign", home+"/foreign"); !errors.As(err, &refused) || !strings.Contains(refused.Text, "safe.directory") {
				t.Errorf("a repository of root gives %v", err)
			}

			term := c.start(t, s.qfiles, h.name+":ops")
			term.waitFor("git: topic")
			term.waitFor("ignored")
			term.send("q")
			term.exit(0)
		})
	}
}
