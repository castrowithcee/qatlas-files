package git_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// shared makes a repository whose branch main follows the one of a bare repository beside it, and a second clone in which
// someone else works.
func shared(t *testing.T) (root, other string) {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	root = repo(t)
	home := filepath.Dir(root)
	run(t, home, "config", "--global", "user.name", "Test")
	run(t, home, "config", "--global", "user.email", "test@example.com")
	commit(t, root, "file", "1\n")
	run(t, home, "clone", "-q", "--bare", root, "far")
	run(t, root, "remote", "add", "origin", filepath.Join(home, "far"))
	run(t, root, "fetch", "-q")
	run(t, root, "branch", "-q", "--set-upstream-to=origin/main")
	run(t, home, "clone", "-q", "far", "other")
	return root, filepath.Join(home, "other")
}

func commit(t *testing.T, root, name, text string) {
	t.Helper()
	write(t, root, map[string]string{name: text})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", name+" "+strings.TrimSpace(text))
}

// push commits in other and pushes that.
func push(t *testing.T, other, name, text string) {
	t.Helper()
	commit(t, other, name, text)
	run(t, other, "push", "-q")
}

func subject(t *testing.T, root, at string) string {
	t.Helper()
	return strings.TrimSpace(run(t, root, "log", "-1", "--format=%s", at))
}

type heard struct{ lines []string }

func (h *heard) report() git.Report {
	return git.Report{Say: func(line string) { h.lines = append(h.lines, line) }}
}

func TestFetchAndPull(t *testing.T) {
	root, other := shared(t)
	push(t, other, "file", "2\n")
	var h heard
	if err := git.Fetch(t.Context(), local.New(), root, h.report()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(h.lines, "\n"), "origin/main") || subject(t, root, "main") != "file 1" || subject(t, root, "origin/main") != "file 2" {
		t.Errorf("git said %q", h.lines)
	}
	if err := git.Pull(t.Context(), local.New(), root, "main", git.Report{}); err != nil || subject(t, root, "main") != "file 2" {
		t.Errorf("main has %q, %v", subject(t, root, "main"), err)
	}
	if err := git.Pull(t.Context(), local.New(), root, "topic", git.Report{}); !errors.Is(err, git.ErrMoved) {
		t.Errorf("a branch that is not checked out gives %v", err)
	}
	run(t, root, "checkout", "-qb", "alone")
	if err := git.Pull(t.Context(), local.New(), root, "alone", git.Report{}); !errors.Is(err, git.ErrNoUpstream) {
		t.Errorf("a branch that follows none gives %v", err)
	}
	if err := git.Fetch(t.Context(), local.New(), repo(t), git.Report{}); !errors.Is(err, git.ErrNoRemote) {
		t.Errorf("no remote gives %v", err)
	}
}

// TestPullOfTwoSides joins nothing without a setting, and as the setting says with one.
func TestPullOfTwoSides(t *testing.T) {
	root, other := shared(t)
	push(t, other, "theirs", "1\n")
	commit(t, root, "mine", "1\n")
	before := run(t, root, "rev-parse", "HEAD")
	err := git.Pull(t.Context(), local.New(), root, "main", git.Report{})
	if after := run(t, root, "rev-parse", "HEAD"); !errors.Is(err, git.ErrDiverged) || after != before || run(t, root, "status", "--porcelain") != "" {
		t.Errorf("without a setting: %v", err)
	}
	far := filepath.Join(filepath.Dir(root), "far")
	if err := os.Rename(far, far+"2"); err != nil {
		t.Fatal(err)
	}
	if err := git.Pull(t.Context(), local.New(), root, "main", git.Report{}); err == nil || errors.Is(err, git.ErrDiverged) {
		t.Errorf("a remote that is gone gives %v", err)
	}
	if err := os.Rename(far+"2", far); err != nil {
		t.Fatal(err)
	}
	run(t, root, "config", "branch.main.rebase", "interactive")
	if err := git.Pull(t.Context(), local.New(), root, "main", git.Report{}); err != nil {
		t.Fatal(err)
	}
	if got := run(t, root, "log", "--format=%s"); got != "mine 1\ntheirs 1\nfile 1\n" {
		t.Errorf("rebased: %q", got)
	}
	run(t, root, "config", "--unset", "branch.main.rebase")
	run(t, root, "config", "pull.rebase", "false")
	push(t, other, "theirs", "2\n")
	if err := git.Pull(t.Context(), local.New(), root, "main", git.Report{}); err != nil || !strings.HasPrefix(subject(t, root, "HEAD"), "Merge branch") {
		t.Errorf("merged: %q, %v", subject(t, root, "HEAD"), err)
	}
}

// TestPullNamesTheFiles keeps a change the remote has another one for.
func TestPullNamesTheFiles(t *testing.T) {
	root, other := shared(t)
	push(t, other, "file", "2\n")
	write(t, root, map[string]string{"file": "mine\n"})
	for _, rebase := range []string{"", "false", "true"} {
		if rebase != "" {
			run(t, root, "config", "pull.rebase", rebase)
		}
		err := git.Pull(t.Context(), local.New(), root, "main", git.Report{})
		if err == nil || !strings.Contains(err.Error(), "\n\tfile") {
			t.Errorf("pull.rebase %q: got %v", rebase, err)
		}
		if text, err := os.ReadFile(filepath.Join(root, "file")); err != nil || string(text) != "mine\n" {
			t.Errorf("the file holds %q, %v", text, err)
		}
	}
}

func TestPush(t *testing.T) {
	root, other := shared(t)
	commit(t, root, "file", "2\n")
	if err := git.Push(t.Context(), local.New(), root, "main", git.Report{}); err != nil || subject(t, root, "origin/main") != "file 2" {
		t.Fatalf("the remote has %q, %v", subject(t, root, "origin/main"), err)
	}
	// Someone else was faster, and the configuration would push by force.
	run(t, other, "pull", "-q")
	push(t, other, "file", "3\n")
	commit(t, root, "file", "4\n")
	run(t, root, "config", "remote.origin.push", "+refs/heads/*:refs/heads/*")
	if err := git.Push(t.Context(), local.New(), root, "main", git.Report{}); !errors.Is(err, git.ErrRejected) || subject(t, other, "origin/main") != "file 3" {
		t.Errorf("got %v", err)
	}
	run(t, root, "config", "remote.origin.mirror", "true")
	if err := git.Push(t.Context(), local.New(), root, "main", git.Report{}); err == nil {
		t.Error("a mirror was pushed")
	}
	if got := strings.TrimSpace(run(t, filepath.Join(filepath.Dir(root), "far"), "log", "-1", "--format=%s", "main")); got != "file 3" {
		t.Errorf("the remote has %q", got)
	}
}

func TestPushOfANewBranch(t *testing.T) {
	root, _ := shared(t)
	if err := git.NewBranch(t.Context(), local.New(), root, "topic/one"); err != nil {
		t.Fatal(err)
	}
	if err := git.Push(t.Context(), local.New(), root, "topic/one", git.Report{}); err != nil {
		t.Fatal(err)
	}
	if got := run(t, root, "rev-parse", "--abbrev-ref", "@{upstream}"); got != "origin/topic/one\n" {
		t.Errorf("the branch follows %q", got)
	}
	run(t, root, "checkout", "-qb", "two", "origin/main")
	if err := git.Push(t.Context(), local.New(), root, "two", git.Report{}); !errors.Is(err, git.ErrOtherName) {
		t.Errorf("a branch that follows main gives %v", err)
	}
	run(t, root, "remote", "add", "fork", filepath.Join(filepath.Dir(root), "other"))
	run(t, root, "config", "remote.pushDefault", "fork")
	if err := git.Push(t.Context(), local.New(), root, "two", git.Report{}); err != nil {
		t.Error(err)
	}
	if got := run(t, filepath.Join(filepath.Dir(root), "other"), "branch", "--list", "two"); got != "  two\n" {
		t.Errorf("the fork has %q", got)
	}
	run(t, root, "config", "--unset", "remote.pushDefault")
	run(t, root, "remote", "rename", "origin", "up")
	run(t, root, "checkout", "-q", "--no-track", "-b", "three")
	if err := git.Push(t.Context(), local.New(), root, "three", git.Report{}); !errors.Is(err, git.ErrWhichRemote) {
		t.Errorf("two remotes give %v", err)
	}
}

// TestHooksOfAPush lets a hook refuse a push, as in a shell.
func TestHooksOfAPush(t *testing.T) {
	root, _ := shared(t)
	commit(t, root, "file", "2\n")
	write(t, root, map[string]string{".git/hooks/pre-push": "#!/bin/sh\necho 'not today'\nexit 1\n"})
	if err := os.Chmod(filepath.Join(root, ".git/hooks/pre-push"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := git.Push(t.Context(), local.New(), root, "main", git.Report{})
	if err == nil || !strings.Contains(err.Error(), "not today") || errors.Is(err, git.ErrRejected) {
		t.Errorf("got %v", err)
	}
}

// TestNothingAsks wants a password nobody gave. Neither git nor a program for passwords may wait for one.
func TestNothingAsks(t *testing.T) {
	root, _ := shared(t)
	home := filepath.Dir(root)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	proof := filepath.Join(home, "asked")
	write(t, home, map[string]string{"bin/ask": "#!/bin/sh\n: >'" + proof + "'\nexec sleep 60\n"})
	ask := filepath.Join(home, "bin/ask")
	if err := os.Chmod(ask, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_ASKPASS", ask)
	t.Setenv("SSH_ASKPASS", ask)
	run(t, root, "config", "core.askPass", ask)
	ctx, stop := context.WithTimeout(t.Context(), testwait.Scaled(20*time.Second))
	defer stop()
	run(t, root, "remote", "set-url", "origin", server.URL+"/tool")
	for name, do := range map[string]func() error{
		"fetch": func() error { return git.Fetch(ctx, local.New(), root, git.Report{}) },
		"pull":  func() error { return git.Pull(ctx, local.New(), root, "main", git.Report{}) },
		"push":  func() error { return git.Push(ctx, local.New(), root, "main", git.Report{}) },
	} {
		var refused *git.Error
		if err := do(); !errors.As(err, &refused) || refused.Kind != nil {
			t.Errorf("%s gives %v", name, err)
		}
	}
	// An ssh that could ask would do so with the terminal or with the program for passwords.
	fakeSSH(t, home, `(exec </dev/tty) 2>/dev/null && exec sleep 60; test -z "$SSH_ASKPASS" || exec "$SSH_ASKPASS"; echo "Permission denied" >&2; exit 255`)
	run(t, root, "remote", "set-url", "origin", "git@example.com:tool")
	if err := git.Fetch(ctx, local.New(), root, git.Report{}); err == nil || !strings.Contains(err.Error(), "Permission denied") {
		t.Errorf("ssh gives %v", err)
	}
	if _, err := os.Stat(proof); err == nil {
		t.Error("a program asked for a password")
	}
}

// TestFetchStops stops a fetch whose remote never answers.
func TestFetchStops(t *testing.T) {
	root, _ := shared(t)
	home := filepath.Dir(root)
	started := filepath.Join(home, "started")
	fakeSSH(t, home, ": >'"+started+"'; exec sleep 60")
	run(t, root, "remote", "set-url", "origin", "git@example.com:tool")
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() { ended <- git.Fetch(ctx, local.New(), root, git.Report{}) }()
	testwait.Until(t, 10*time.Second, "the start of ssh", func() bool { _, err := os.Stat(started); return err == nil })
	stop()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

// branched is shared with another branch topic/one on the remote.
func branched(t *testing.T) string {
	t.Helper()
	root, other := shared(t)
	run(t, other, "checkout", "-qb", "topic/one")
	commit(t, other, "file", "2\n")
	run(t, other, "push", "-q", "--set-upstream", "origin", "topic/one")
	run(t, root, "fetch", "-q")
	run(t, root, "remote", "set-head", "origin", "main")
	return root
}

func branches(t *testing.T, root string) map[string]git.Branch {
	t.Helper()
	list, err := git.Branches(t.Context(), local.New(), root)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]git.Branch{}
	for _, b := range list {
		out[b.Name] = b
	}
	return out
}

func TestBranchesOfBothSides(t *testing.T) {
	got := branches(t, branched(t))
	if b := got["main"]; len(got) != 3 || !b.Current || b.Remote || b.Upstream != "origin/main" || b.Subject != "file 1" || time.Since(b.When) > time.Hour {
		t.Errorf("got %+v", got)
	}
	if far := got["origin/topic/one"]; !far.Remote || far.Local != "topic/one" {
		t.Errorf("got %+v", far)
	}
}

func TestSwitch(t *testing.T) {
	root := branched(t)
	far := branches(t, root)["origin/topic/one"]
	write(t, root, map[string]string{"file": "mine\n"})
	if err := git.Switch(t.Context(), local.New(), root, far); err == nil || !strings.Contains(err.Error(), "\n\tfile\n") {
		t.Errorf("a switch over a change gives %v", err)
	}
	run(t, root, "checkout", "-q", "file")
	if err := git.Switch(t.Context(), local.New(), root, far); err != nil {
		t.Fatal(err)
	}
	if b := branches(t, root)["topic/one"]; !b.Current || b.Upstream != "origin/topic/one" {
		t.Errorf("got %+v", b)
	}
	// A file of the same name is no reason to restore that.
	write(t, root, map[string]string{"main": "1\n"})
	if err := git.Switch(t.Context(), local.New(), root, git.Branch{Name: "main"}); err != nil || !branches(t, root)["main"].Current {
		t.Errorf("back on main: %v", err)
	}
}

func TestNoBranchIsAnOption(t *testing.T) {
	root := branched(t)
	write(t, root, map[string]string{"file": "mine\n"})
	for _, name := range []string{"main", "-f", "two words"} {
		if git.NewBranch(t.Context(), local.New(), root, name) == nil {
			t.Errorf("%q became a branch", name)
		}
	}
	if git.Switch(t.Context(), local.New(), root, git.Branch{Name: "-f"}) == nil {
		t.Error("an option passed for a branch")
	}
	if text, err := os.ReadFile(filepath.Join(root, "file")); err != nil || string(text) != "mine\n" {
		t.Errorf("the file holds %q, %v", text, err)
	}
}
