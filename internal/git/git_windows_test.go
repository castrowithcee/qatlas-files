package git_test

import (
	"errors"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
)

// windowsRepo is a repository with one commit, and home the folder it lies in, both as qfiles writes paths.
func windowsRepo(t *testing.T) (native, root, home string) {
	t.Helper()
	native = anyRepo(t)
	write(t, native, map[string]string{"clean": "1\n", "changed ü.txt": "1\n", "gone/file": "1\n", "it's $x [a].txt": "1\n", "sub/deep/file": "1\n", ".gitignore": "*.log\n"})
	run(t, native, "add", ".")
	run(t, native, "commit", "-qm", "first")
	root = fsys.ParsePath(native)
	return native, root, root[:strings.LastIndexByte(root, '/')]
}

// TestStatusOnWindows asks the git of this device, with nothing of Unix in the PATH.
func TestStatusOnWindows(t *testing.T) {
	native, root, _ := windowsRepo(t)
	onlyGit(t)
	write(t, native, map[string]string{"changed ü.txt": "22\n", "it's $x [a].txt": "22\n", "sub/deep/file": "22\n", "new ä & b.txt": "1\n", "a.log": "1\n"})
	if err := os.Remove(filepath.Join(native, "gone", "file")); err != nil {
		t.Fatal(err)
	}
	s := read(t, root, root)
	if s.Branch != "main" || s.Detached {
		t.Errorf("got the branch %q", s.Branch)
	}
	check(t, s, map[string]git.State{"clean": git.Clean, "changed ü.txt": git.Changed, "it's $x [a].txt": git.Changed, "gone": git.Changed,
		"sub": git.Changed, "new ä & b.txt": git.New, "a.log": git.Ignored})
	check(t, read(t, root, root+"/sub"), map[string]git.State{"deep": git.Changed, "changed ü.txt": git.Clean})
	if head, err := git.Head(t.Context(), local.New(), root); err != nil || head != "main" {
		t.Errorf("the branch is %q, %v", head, err)
	}

	if err := git.Stage(t.Context(), local.New(), root, look(t, root).Changes); err != nil {
		t.Fatal(err)
	}
	if _, err := git.Commit(t.Context(), local.New(), root, "zweiter ü\n", false, io.Discard); err != nil {
		t.Fatal(err)
	}
	if last, err := git.LastCommit(t.Context(), local.New(), root); err != nil || last.Message != "zweiter ü" {
		t.Errorf("the last commit is %+v, %v", last, err)
	}
	if w := look(t, root); len(w.Changes) != 0 {
		t.Errorf("left are %+v", w.Changes)
	}
}

// onlyGit leaves only the folder with git in the PATH, as the installer of Git for Windows does.
func onlyGit(t *testing.T) {
	t.Helper()
	at := filepath.Join(os.Getenv("ProgramFiles"), "Git", "cmd")
	if _, err := os.Stat(filepath.Join(at, "git.exe")); err != nil {
		t.Skip("Git for Windows is somewhere else")
	}
	t.Setenv("PATH", at)
}

func TestLooksRunNothingOnWindows(t *testing.T) {
	native, root, home := windowsRepo(t)
	proof := home + "/proof"
	for _, hook := range []string{"post-index-change", "fsmonitor-watchman"} {
		write(t, native, map[string]string{".git/hooks/" + hook: "#!/bin/sh\necho ran >>'" + fsys.Native("", proof) + "'\n"})
	}
	run(t, native, "config", "core.fsmonitor", ".git/hooks/fsmonitor-watchman")
	write(t, native, map[string]string{"clean": "2\n"})
	check(t, read(t, root, root), map[string]git.State{"clean": git.Changed})
	if _, err := os.Stat(fsys.Native("", proof)); err == nil {
		t.Error("the repository ran something")
	}
}

func TestNoGitOnWindows(t *testing.T) {
	_, root, _ := windowsRepo(t)
	t.Setenv("PATH", t.TempDir())
	if _, err := git.Read(t.Context(), local.New(), root, root); !errors.Is(err, git.ErrMissing) {
		t.Errorf("got %v", err)
	}
}

func TestRefusalOnWindows(t *testing.T) {
	_, _, home := windowsRepo(t)
	var refused *git.Error
	if _, err := git.Read(t.Context(), local.New(), home, home); !errors.As(err, &refused) || strings.Contains(refused.Text, "dev/null") {
		t.Errorf("a folder without a repository gives %v", err)
	}
}

func TestMergeMessageOnWindows(t *testing.T) {
	native, root, _ := windowsRepo(t)
	run(t, native, "checkout", "-qb", "other")
	commit(t, native, "theirs", "1\n")
	run(t, native, "checkout", "-q", "main")
	commit(t, native, "mine", "1\n")
	run(t, native, "merge", "-q", "--no-commit", "other")
	if got, err := git.MergeMessage(t.Context(), local.New(), root); err != nil || !strings.HasPrefix(got, "Merge branch 'other'") {
		t.Errorf("got %q, %v", got, err)
	}
	// Of a second working tree git names the file with its drive.
	run(t, native, "commit", "-qm", "merged")
	run(t, native, "worktree", "add", "-q", "-b", "second", "../second", "HEAD~1")
	run(t, native, "checkout", "-q", "main")
	commit(t, native, "more", "1\n")
	second := filepath.Join(filepath.Dir(native), "second")
	run(t, second, "merge", "-q", "--no-commit", "--no-ff", "main")
	if got, err := git.MergeMessage(t.Context(), local.New(), fsys.ParsePath(second)); err != nil || !strings.HasPrefix(got, "Merge branch 'main'") {
		t.Errorf("in the second working tree: got %q, %v", got, err)
	}
}

func TestCloneOnWindows(t *testing.T) {
	native, _, home := windowsRepo(t)
	at := fsys.Native("", home)
	run(t, at, "clone", "-q", "--bare", native, "tool")
	run(t, filepath.Join(at, "tool"), "update-server-info")
	server := passwordServer(t, at)
	run(t, at, "config", "--global", "url."+filepath.ToSlash(at)+"/.insteadOf", "https://example.com/")
	onlyGit(t)
	files := local.New()
	wrong := strings.Repeat("no", 6)
	with := func(password string) string {
		return (&url.URL{Scheme: "https", User: url.UserPassword("me", password), Host: server, Path: "/tool"}).String()
	}
	for name, from := range map[string]string{"plain ü": "https://example.com/tool", "with password": with("p%40ss w")} {
		if err := git.Clone(t.Context(), files, git.CloneSpec{From: source(t, from), Dir: home + "/new folder", Name: name}); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		holds(t, filepath.Join(at, "new folder", name), ".git", ".gitignore", "changed ü.txt", "clean", "gone", "it's $x [a].txt", "sub")
	}
	for name, from := range map[string]string{"a": "https://example.com/nothing", "b": with(wrong)} {
		err := git.Clone(t.Context(), files, git.CloneSpec{From: source(t, from), Dir: home + "/none", Name: name})
		var refused *git.Error
		if !errors.As(err, &refused) || strings.Contains(err.Error(), wrong) || errors.Is(err, git.ErrLogin) != (name == "b") {
			t.Errorf("%s: got %v", from, err)
		}
	}
	if _, err := os.Stat(filepath.Join(at, "none")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a failed clone leaves its folder, %v", err)
	}
}

func TestOriginsOnWindows(t *testing.T) {
	native, _, home := windowsRepo(t)
	at := filepath.Dir(native)
	for dir, url := range map[string]string{"all/one": "https://example.com/one", "all/group/two": "git@example.com:two.git", "else where": "ssh://git@example.com/three", "unasked": "https://example.com/four"} {
		run(t, at, "init", "-q", filepath.Join(at, dir))
		run(t, filepath.Join(at, dir), "remote", "add", "origin", url)
	}
	onlyGit(t)
	got, err := git.Origins(t.Context(), local.New(), home+"/all", []string{home + "/else where", home + "/gone"})
	if want := []string{"example.com/one", "example.com/three", "example.com/two"}; err != nil || !slices.Equal(slices.Sorted(maps.Keys(got)), want) {
		t.Errorf("got %v, %v", got, err)
	}
}
