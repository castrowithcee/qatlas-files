package git_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// remote is a repository with one commit that git reaches at https://example.com/tool. It returns the folder it lies in.
func remote(t *testing.T) string {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	root := repo(t)
	write(t, root, map[string]string{"file": "1", "sub/file": "2"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, filepath.Dir(root), "clone", "-q", "--bare", root, "tool")
	run(t, root, "config", "--global", "url."+filepath.Dir(root)+"/.insteadOf", "https://example.com/")
	return filepath.Dir(root)
}

func source(t *testing.T, typed string) git.Source {
	t.Helper()
	s, err := git.ParseSource(typed)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// empty fails unless dir holds nothing but names.
func holds(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if !slices.Equal(got, names) {
		t.Errorf("%s holds %q, want %q", dir, got, names)
	}
}

func TestClone(t *testing.T) {
	home := remote(t)
	dir := filepath.Join(home, "a", "b")
	var lines []string
	last := 0
	err := git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, "https://example.com/tool"), Dir: dir, Name: "my tool",
		Progress: func(line string, percent int) { lines, last = append(lines, line), percent }})
	if err != nil {
		t.Fatal(err)
	}
	holds(t, dir, "my tool")
	holds(t, filepath.Join(dir, "my tool"), ".git", "file", "sub")
	if out := run(t, filepath.Join(dir, "my tool"), "remote", "get-url", "origin"); !strings.HasSuffix(out, "/tool\n") {
		t.Errorf("the remote is %q", out)
	}
	if out := run(t, filepath.Join(dir, "my tool"), "status", "--porcelain"); out != "" {
		t.Errorf("the clone has changes: %s", out)
	}
	t.Logf("%q, %d", lines, last)
}

func TestCloneReplacesNothing(t *testing.T) {
	home := remote(t)
	write(t, home, map[string]string{"all/full/mine": "1", "all/file": "1"})
	if err := os.Mkdir(filepath.Join(home, "all", "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("nowhere", filepath.Join(home, "all", "link")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"full", "file", "empty", "link"} {
		err := git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, "https://example.com/tool"), Dir: filepath.Join(home, "all"), Name: name})
		if !errors.Is(err, fsys.ErrExist) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	holds(t, filepath.Join(home, "all"), "empty", "file", "full", "link")
	holds(t, filepath.Join(home, "all", "full"), "mine")
	holds(t, filepath.Join(home, "all", "empty"))
}

func TestCloneThatFailsLeavesNothing(t *testing.T) {
	home := remote(t)
	spec := git.CloneSpec{From: source(t, "https://example.com/nothing"), Dir: filepath.Join(home, "a", "b"), Name: "nothing"}
	var refused *git.Error
	if err := git.Clone(t.Context(), local.New(), spec); !errors.As(err, &refused) || refused.Text == "" || strings.Contains(refused.Text, ".qfiles") {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "a")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the new folder stays, %v", err)
	}
}

func TestCloneWithoutRights(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root may write everywhere")
	}
	home := remote(t)
	locked := filepath.Join(home, "locked")
	if err := os.Mkdir(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{locked, filepath.Join(locked, "below")} {
		err := git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, "https://example.com/tool"), Dir: dir, Name: "tool"})
		if !errors.Is(err, fsys.ErrPermission) {
			t.Errorf("%s: got %v", dir, err)
		}
	}
	holds(t, locked)
}

// fakeSSH puts a program named ssh in the path that runs script.
func fakeSSH(t *testing.T, home, script string) {
	t.Helper()
	write(t, home, map[string]string{"bin/ssh": "#!/bin/sh\n" + script + "\n"})
	if err := os.Chmod(filepath.Join(home, "bin/ssh"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(home, "bin")+":"+os.Getenv("PATH"))
}

func TestCloneOverSSH(t *testing.T) {
	home := remote(t)
	fakeSSH(t, home, `for last; do :; done; exec sh -c "$last"`)
	for name, typed := range map[string]string{"short": "git@example.com:" + home + "/tool", "long": "ssh://git@example.com" + home + "/tool"} {
		if err := git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, typed), Dir: filepath.Join(home, "all"), Name: name}); err != nil {
			t.Errorf("%s: %v", typed, err)
		}
	}
	holds(t, filepath.Join(home, "all"), "long", "short")
}

func TestCloneWithoutALoginOverSSH(t *testing.T) {
	home := remote(t)
	for said, login := range map[string]bool{"git@example.com: Permission denied (publickey).": true, "Host key verification failed.": true, "ssh: Could not resolve hostname": false} {
		fakeSSH(t, home, "echo '"+said+"' >&2; exit 255")
		err := git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, "git@example.com:tool"), Dir: home, Name: "new"})
		if err == nil || !strings.Contains(err.Error(), said) || errors.Is(err, git.ErrLogin) != login {
			t.Errorf("%s: got %v", said, err)
		}
	}
}

// TestCloneStops stops a clone whose remote never answers.
func TestCloneStops(t *testing.T) {
	home := remote(t)
	started := filepath.Join(home, "started")
	fakeSSH(t, home, ": >'"+started+"'; exec sleep 60")
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	ended := make(chan error, 1)
	go func() {
		ended <- git.Clone(ctx, local.New(), git.CloneSpec{From: source(t, "git@example.com:tool"), Dir: filepath.Join(home, "all"), Name: "tool"})
	}()
	testwait.Until(t, 10*time.Second, "the start of ssh", func() bool { _, err := os.Stat(started); return err == nil })
	stop()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "all")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("something stays, %v", err)
	}
}

// passwordServer hands out the files in home to who logs in as me with the password p%40ss w, and returns its address.
func passwordServer(t *testing.T, home string) string {
	t.Helper()
	files := http.FileServer(http.Dir(home))
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, _ := r.BasicAuth(); user != "me" || pass != "p%40ss w" {
			w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		files.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	run(t, home, "config", "--global", "http.sslVerify", "false")
	return strings.TrimPrefix(server.URL, "https://")
}

// TestCloneForgetsThePassword clones from a server that wants a password, and looks for it everywhere afterwards.
func TestCloneForgetsThePassword(t *testing.T) {
	home := remote(t)
	run(t, filepath.Join(home, "tool"), "update-server-info")
	at := passwordServer(t, home)
	kept := filepath.Join(home, "kept")
	run(t, home, "config", "--global", "credential.helper", "store --file="+kept)
	clone := func(login, name string) error {
		return git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, fmt.Sprintf("https://%s@%s/tool", login, at)), Dir: home, Name: name})
	}
	if err := clone("me:p%2540ss%20w", "good"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"good/.git/config", "good/.git/logs/HEAD"} {
		text, err := os.ReadFile(filepath.Join(home, name))
		if err != nil || strings.Contains(string(text), "me:") || strings.Contains(string(text), "p%") {
			t.Errorf("%s holds %s, %v", name, text, err)
		}
	}
	if text, err := os.ReadFile(kept); err == nil {
		t.Errorf("the helper of the user kept %s", text)
	}
	if err := clone("me:wrongpassword", "bad"); !errors.Is(err, git.ErrLogin) || strings.Contains(err.Error(), "wrongpassword") {
		t.Errorf("got %v", err)
	}
	if err := clone("me", "bad"); !errors.Is(err, git.ErrLogin) {
		t.Error("a name alone is enough")
	}
}

// TestCloneRunsNoTransportProgram proves that a rewritten URL cannot bring back a form that runs a program.
func TestCloneRunsNoTransportProgram(t *testing.T) {
	home := remote(t)
	proof := filepath.Join(home, "proof")
	run(t, home, "config", "--global", "url.ext::touch "+proof+" .insteadOf", "https://evil.example/")
	run(t, home, "config", "--global", "protocol.ext.allow", "always")
	err := git.Clone(t.Context(), local.New(), git.CloneSpec{From: source(t, "https://evil.example/x"), Dir: home, Name: "x"})
	if _, there := os.Stat(proof); err == nil || there == nil {
		t.Errorf("got %v, the program ran: %v", err, there == nil)
	}
}
