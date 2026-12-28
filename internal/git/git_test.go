package git_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// repo makes an empty repository with a home and a configuration of its own.
func repo(t *testing.T) string {
	t.Helper()
	testwait.NotOnWindows(t, testwait.NoCommands)
	return anyRepo(t)
}

// anyRepo is repo on every system. The tests of this package that take its path as one of qfiles run only on Unix.
func anyRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := filepath.Join(dir, "repo")
	run(t, dir, "init", "-q", "-b", "main", root)
	run(t, root, "config", "user.name", "Test")
	run(t, root, "config", "user.email", "test@example.com")
	return root
}

func run(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return string(out)
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func read(t *testing.T, root, dir string) git.Status {
	t.Helper()
	s, err := git.Read(t.Context(), local.New(), root, dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func check(t *testing.T, s git.Status, want map[string]git.State) {
	t.Helper()
	for name, state := range want {
		if got := s.State(name); got != state {
			t.Errorf("%q has the state %d, want %d", name, got, state)
		}
	}
}

// messy fills a repository with an entry in every state.
func messy(t *testing.T) string {
	t.Helper()
	root := repo(t)
	write(t, root, map[string]string{"clean": "1", "changed": "1", "gone/file": "1", "gone/stays": "1", "both": "1", "sub/deep/file": "1",
		"sub/clean": "1", "moved": "a long enough text to be found again", ".gitignore": "*.log\nout/\nnested/\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, root, "checkout", "-qb", "other")
	write(t, root, map[string]string{"both": "2"})
	run(t, root, "commit", "-qam", "theirs")
	run(t, root, "checkout", "-q", "main")
	write(t, root, map[string]string{"both": "3"})
	run(t, root, "commit", "-qam", "ours")
	if err := exec.Command("git", "-C", root, "merge", "-q", "other").Run(); err == nil {
		t.Fatal("the merge has no conflict")
	}
	write(t, root, map[string]string{"changed": "2", "sub/deep/file": "2", "staged": "1", "new one\n\"ü": "1", "new/a/b": "1", "a.log": "1",
		"out/x": "1", "sub/a.log": "1"})
	run(t, root, "add", "staged")
	run(t, root, "mv", "moved", "sub/moved")
	if err := os.Remove(filepath.Join(root, "gone/file")); err != nil {
		t.Fatal(err)
	}
	run(t, root, "init", "-q", "nested")
	return root
}

func TestStates(t *testing.T) {
	root := messy(t)
	s := read(t, root, root)
	if s.Branch != "main" || s.Detached {
		t.Errorf("got the branch %q", s.Branch)
	}
	check(t, s, map[string]git.State{"clean": git.Clean, "changed": git.Changed, "gone": git.Changed, "both": git.Conflict, "sub": git.Changed,
		"staged": git.New, "new one\n\"ü": git.New, "new": git.New, "a.log": git.Ignored, "out": git.Ignored, "nested": git.Ignored, "nothing": git.Clean})
	check(t, read(t, root, filepath.Join(root, "sub")), map[string]git.State{"deep": git.Changed, "clean": git.Clean, "moved": git.New,
		"a.log": git.Ignored, "changed": git.Clean})
	check(t, read(t, root, filepath.Join(root, "new", "a")), map[string]git.State{"b": git.New})
	check(t, read(t, root, filepath.Join(root, "out")), map[string]git.State{"x": git.Ignored})
}

// TestAgreesWithGitStatus compares the names of the top folder with what git status says to a person.
func TestAgreesWithGitStatus(t *testing.T) {
	root := messy(t)
	s := read(t, root, root)
	want := map[string]git.State{}
	for _, record := range strings.Split(run(t, root, "status", "--porcelain=v1", "-z", "--no-renames", "--ignored"), "\x00") {
		if len(record) < 4 {
			continue
		}
		state := git.Changed
		switch code := record[:2]; {
		case code == "UU":
			state = git.Conflict
		case code == "??" || code[0] == 'A':
			state = git.New
		case code == "!!":
			state = git.Ignored
		}
		name, rest, _ := strings.Cut(record[3:], "/")
		if state != git.Ignored || rest == "" {
			want[name] = max(want[name], state)
		}
	}
	if len(want) < 10 {
		t.Fatalf("git status names only %v", want)
	}
	check(t, s, want)
}

func TestBranches(t *testing.T) {
	root := repo(t)
	head := func() string {
		t.Helper()
		name, err := git.Head(t.Context(), local.New(), root)
		if err != nil {
			t.Fatal(err)
		}
		return name
	}
	if s := read(t, root, root); s.Branch != "main" || head() != "main" {
		t.Errorf("without a commit the branch is %q and %q", s.Branch, head())
	}
	write(t, root, map[string]string{"a": "1"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, root, "checkout", "-q", "--detach")
	commit := strings.TrimSpace(run(t, root, "rev-parse", "HEAD"))
	if s := read(t, root, root); !s.Detached || s.Branch != commit[:8] || head() != commit[:8] {
		t.Errorf("got %+v and %q", s, head())
	}
}

// TestRunsNothingFromTheRepository sets up everything that could start a program while someone only looks.
func TestRunsNothingFromTheRepository(t *testing.T) {
	root := repo(t)
	proof := filepath.Join(filepath.Dir(root), "proof")
	trap := "echo ran >> '" + proof + "'; cat"
	script := "#!/bin/sh\n" + trap + "\n"
	write(t, root, map[string]string{"file.txt": "1", ".gitattributes": "* filter=evil diff=evil\nother filter=e.v:il\n", "other": "1"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	for _, hook := range []string{"post-index-change", "fsmonitor-watchman", "pre-commit", "post-checkout"} {
		write(t, root, map[string]string{".git/hooks/" + hook: script})
		if err := os.Chmod(filepath.Join(root, ".git/hooks", hook), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for key, value := range map[string]string{"core.fsmonitor": ".git/hooks/fsmonitor-watchman", "diff.external": trap, "diff.evil.command": trap,
		"diff.evil.textconv": trap, "filter.evil.clean": trap, "filter.evil.smudge": trap, "filter.evil.required": "true",
		"filter.e.v:il.process": trap, "filter.e.v:il.clean": trap, "core.pager": trap, "status.submoduleSummary": "true"} {
		run(t, root, "config", key, value)
	}
	// Another size makes no one read the content, so the size stays.
	write(t, root, map[string]string{"file.txt": "2", "other": "2"})
	s := read(t, root, root)
	check(t, s, map[string]git.State{"file.txt": git.Changed, "other": git.Changed})
	write(t, root, map[string]string{"new": "2"})
	for _, c := range look(t, root).Changes {
		for _, staged := range []bool{false, true} {
			if _, err := git.Compare(t.Context(), local.New(), root, c, staged); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := git.LastCommit(t.Context(), local.New(), root); err != nil {
		t.Fatal(err)
	}
	if said, err := os.ReadFile(proof); err == nil {
		t.Fatalf("the repository ran something: %s", said)
	}
	// The traps work: without the precautions git status springs them.
	run(t, root, "status")
	if _, err := os.Stat(proof); err != nil {
		t.Error("the traps prove nothing")
	}
}

func TestFilterThatCannotBeSwitchedOff(t *testing.T) {
	root := repo(t)
	write(t, root, map[string]string{"file": "1"})
	f, err := os.OpenFile(filepath.Join(root, ".git/config"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprint(f, "[filter \"a=b\"]\n\tclean = false\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	var refused *git.Error
	if _, err := git.Read(t.Context(), local.New(), root, root); !errors.As(err, &refused) {
		t.Errorf("got %v", err)
	}
}

func TestNotARepository(t *testing.T) {
	root := repo(t)
	outside := filepath.Join(filepath.Dir(root), "outside")
	write(t, outside, map[string]string{"a": "1"})
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{filepath.Join(root, "link"), filepath.Join(root, ".git")} {
		if _, err := git.Read(t.Context(), local.New(), root, dir); !errors.Is(err, git.ErrOutside) {
			t.Errorf("%s: got %v", dir, err)
		}
	}
	write(t, root, map[string]string{".git/HEAD": "nonsense"})
	var refused *git.Error
	if _, err := git.Read(t.Context(), local.New(), root, root); !errors.As(err, &refused) || refused.Text == "" {
		t.Errorf("a broken repository gives %v", err)
	}
}

func TestHostWithoutGit(t *testing.T) {
	root := repo(t)
	bin := t.TempDir()
	env, err := exec.LookPath("env")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(env, filepath.Join(bin, "env")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	if _, err := git.Read(t.Context(), local.New(), root, root); !errors.Is(err, git.ErrMissing) {
		t.Errorf("got %v", err)
	}
	f := memfs.New()
	if _, err := git.Read(t.Context(), f, memfs.HomeDir, memfs.HomeDir); !errors.Is(err, git.ErrMissing) {
		t.Errorf("a host without programs gives %v", err)
	}
	f.Lacks = map[fsys.Capability]bool{fsys.CanRun: true}
	if _, err := git.Read(t.Context(), f, memfs.HomeDir, memfs.HomeDir); err == nil || errors.Is(err, git.ErrMissing) {
		t.Errorf("a way without commands gives %v", err)
	}
}

// TestWritesNothing looks at a repository whose index is out of date, which git status would otherwise refresh.
func TestWritesNothing(t *testing.T) {
	root := messy(t)
	index := filepath.Join(root, ".git/index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	read(t, root, root)
	if after, err := os.ReadFile(index); err != nil || !slices.Equal(before, after) {
		t.Errorf("the index changed, %v", err)
	}
}

// TestFetchesNothing looks at a partial clone that lacks an object. A fetch would run the ssh command it names.
func TestFetchesNothing(t *testing.T) {
	root := repo(t)
	proof := filepath.Join(filepath.Dir(root), "proof")
	write(t, root, map[string]string{"file": "1"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	tree := strings.TrimSpace(run(t, root, "rev-parse", "HEAD^{tree}"))
	if err := os.Remove(filepath.Join(root, ".git/objects", tree[:2], tree[2:])); err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{"core.repositoryformatversion": "1", "extensions.partialClone": "origin",
		"remote.origin.url": "ssh://host.invalid/x", "remote.origin.promisor": "true", "core.sshCommand": "echo ran >> '" + proof + "'; false"} {
		run(t, root, "config", key, value)
	}
	_, _ = git.Read(t.Context(), local.New(), root, root)
	if _, err := os.Stat(proof); err == nil {
		t.Error("looking at the repository ran its ssh command")
	}
}
