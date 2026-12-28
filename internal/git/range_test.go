package git_test

import (
	"errors"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
)

// diverged makes main and topic that split after "first", and orphan that shares nothing with them.
func diverged(t *testing.T) string {
	t.Helper()
	root := repo(t)
	write(t, root, map[string]string{"old": "a text that is long enough\nto be found again\n", "same": "1\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, root, "checkout", "-qb", "topic")
	run(t, root, "mv", "old", "new")
	write(t, root, map[string]string{"blob": "a\x00b"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "topic work")
	run(t, root, "checkout", "-q", "main")
	write(t, root, map[string]string{"main only": "2\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "main work")
	run(t, root, "update-ref", "refs/heads/-odd", "refs/heads/topic")
	run(t, root, "checkout", "-q", "--orphan", "orphan")
	run(t, root, "commit", "-qm", "alone", "--allow-empty")
	run(t, root, "checkout", "-q", "main")
	return root
}

func resolve(t *testing.T, root, name string) string {
	t.Helper()
	id, err := git.Resolve(t.Context(), local.New(), root, name)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func touched(t *testing.T, root, id, parent string) string {
	t.Helper()
	all, err := git.Touched(t.Context(), local.New(), root, id, parent)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range all {
		text := string(rune(c.Index)) + " " + c.Path
		if c.From != "" {
			text += " from " + c.From
		}
		got = append(got, text)
	}
	return strings.Join(got, ", ")
}

func TestTwoCommitsBothWays(t *testing.T) {
	root := diverged(t)
	main, topic := resolve(t, root, git.Branch{Name: "main"}.Ref()), resolve(t, root, git.Branch{Name: "topic"}.Ref())
	if got, want := touched(t, root, topic, main), "A blob, D main only, R new from old"; got != want {
		t.Errorf("main to topic: got %q, want %q", got, want)
	}
	if got, want := touched(t, root, main, topic), "D blob, A main only, R old from new"; got != want {
		t.Errorf("topic to main: got %q, want %q", got, want)
	}
	lines, err := git.CountLines(t.Context(), local.New(), root, topic, main)
	if want := map[string]git.Lines{"main only": {Removed: 1}, "new": {}}; err != nil || !maps.Equal(lines, want) {
		t.Errorf("lines: got %v, %v, want %v", lines, err, want)
	}
	all, _ := git.Touched(t.Context(), local.New(), root, topic, main)
	for _, c := range all {
		d, err := git.CompareCommit(t.Context(), local.New(), root, topic, main, c)
		if err != nil || (c.Path == "blob") != d.Binary {
			t.Errorf("%s: got %+v, %v", c.Path, d, err)
		}
	}
}

func TestMergeBase(t *testing.T) {
	root := diverged(t)
	main, topic := resolve(t, root, "main"), resolve(t, root, "topic")
	first := resolve(t, root, "main~1")
	base, err := git.MergeBase(t.Context(), local.New(), root, main, topic)
	if base != first || err != nil {
		t.Errorf("got %q, %v, want %q", base, err, first)
	}
	if got, want := touched(t, root, topic, base), "A blob, R new from old"; got != want {
		t.Errorf("since the base: got %q, want %q", got, want)
	}
	if _, err := git.MergeBase(t.Context(), local.New(), root, main, resolve(t, root, "orphan")); !errors.Is(err, git.ErrNoBase) {
		t.Errorf("without a common ancestor: %v", err)
	}
}

func TestShallowClone(t *testing.T) {
	root := diverged(t)
	run(t, root, "checkout", "-q", "topic")
	write(t, root, map[string]string{"more": "3\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "more")
	copyOf := filepath.Join(filepath.Dir(root), "shallow")
	run(t, filepath.Dir(root), "clone", "-q", "--depth=1", "--no-local", "--branch", "topic", "file://"+root, copyOf)
	run(t, copyOf, "fetch", "-q", "--depth=1", "origin", "main")
	main, topic := resolve(t, copyOf, "FETCH_HEAD"), resolve(t, copyOf, "HEAD")
	if _, err := git.MergeBase(t.Context(), local.New(), copyOf, main, topic); !errors.Is(err, git.ErrShallow) {
		t.Errorf("got %v", err)
	}
}

func TestResolveNames(t *testing.T) {
	root := diverged(t)
	odd := resolve(t, root, git.Branch{Name: "-odd"}.Ref())
	if odd != resolve(t, root, "topic") {
		t.Error("the branch with a dash did not resolve")
	}
	for _, name := range []string{"-odd", "--output=x", "refs/heads/gone", "no such name"} {
		if _, err := git.Resolve(t.Context(), local.New(), root, name); err == nil {
			t.Errorf("%q resolved", name)
		}
	}
	if _, err := git.Resolve(t.Context(), local.New(), root, git.Branch{Name: "origin/gone", Remote: true}.Ref()); err == nil {
		t.Error("a deleted branch resolved")
	}
}
