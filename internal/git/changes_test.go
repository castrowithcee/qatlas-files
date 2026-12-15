package git_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
)

func look(t *testing.T, root string) git.Work {
	t.Helper()
	w, err := git.Look(t.Context(), local.New(), root)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func find(t *testing.T, root, name string) git.Change {
	t.Helper()
	w := look(t, root)
	i := slices.IndexFunc(w.Changes, func(c git.Change) bool { return c.Path == name })
	if i < 0 {
		t.Fatalf("%q is no change: %+v", name, w.Changes)
	}
	return w.Changes[i]
}

// odd are names git would quote or take for something else.
var odd = []string{"new one\n\"ü", "-dash", "*.go", ":(top)x", "a\\b", "sub dir/ü"}

// work fills a repository with every kind of change.
func work(t *testing.T) string {
	t.Helper()
	root := repo(t)
	write(t, root, map[string]string{"both": "1\n", "changed": "1\n", "gone": "1\n", "typed": "1\n", "x.go": "1\n",
		"moved": "a long enough text\nto be found again\n", "bin": "\x00\x01", "unstaged gone": "1\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	write(t, root, map[string]string{"both": "2\n", "bin": "\x00\x02"})
	run(t, root, "add", "both", "bin")
	run(t, root, "mv", "moved", "to")
	run(t, root, "rm", "-q", "gone")
	write(t, root, map[string]string{"both": "3\n", "changed": "2\n", "x.go": "2\n"})
	for _, name := range []string{"unstaged gone", "typed"} {
		if err := os.Remove(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("both", filepath.Join(root, "typed")); err != nil {
		t.Fatal(err)
	}
	for _, name := range odd {
		write(t, root, map[string]string{name: "1\n"})
	}
	return root
}

func TestLook(t *testing.T) {
	root := work(t)
	w := look(t, root)
	if w.Branch != "main" || w.Detached || w.Commit == "" || w.Upstream != "" || w.Merging {
		t.Errorf("got %+v", w)
	}
	want := []git.Change{{Path: "bin", Index: git.Modified}, {Path: "both", Index: git.Modified, Tree: git.Modified}, {Path: "changed", Tree: git.Modified},
		{Path: "gone", Index: git.Deleted}, {Path: "to", From: "moved", Index: git.Renamed}, {Path: "typed", Tree: git.Retyped},
		{Path: "unstaged gone", Tree: git.Deleted}, {Path: "x.go", Tree: git.Modified}}
	for _, name := range odd {
		want = append(want, git.Change{Path: name, Untracked: true})
	}
	slices.SortFunc(want, func(a, b git.Change) int { return strings.Compare(a.Path, b.Path) })
	if !slices.Equal(w.Changes, want) {
		t.Errorf("got  %+v\nwant %+v", w.Changes, want)
	}
}

func TestLookAtTheRemote(t *testing.T) {
	root := repo(t)
	if w := look(t, root); w.Commit != "" || w.Branch != "main" {
		t.Errorf("without a commit: %+v", w)
	}
	write(t, root, map[string]string{"a": "1"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, root, "commit", "-q", "--allow-empty", "-m", "second")
	far := filepath.Join(filepath.Dir(root), "far")
	run(t, filepath.Dir(root), "clone", "-q", "--bare", root, far)
	run(t, root, "remote", "add", "origin", far)
	run(t, root, "fetch", "-q")
	run(t, root, "branch", "-q", "--set-upstream-to", "origin/main")
	if last, err := git.LastCommit(t.Context(), local.New(), root); err != nil || last != (git.Last{Message: "second", Remote: true}) {
		t.Errorf("got %+v, %v", last, err)
	}
	run(t, root, "reset", "-q", "--hard", "HEAD~1")
	run(t, root, "commit", "-q", "--allow-empty", "-m", "mine\n\nwith a body")
	run(t, root, "commit", "-q", "--allow-empty", "-m", "more")
	if w := look(t, root); w.Upstream != "origin/main" || w.Ahead != 2 || w.Behind != 1 {
		t.Errorf("got %+v", w)
	}
	run(t, root, "reset", "-q", "--soft", "HEAD~1")
	if last, err := git.LastCommit(t.Context(), local.New(), root); err != nil || last != (git.Last{Message: "mine\n\nwith a body"}) {
		t.Errorf("got %+v, %v", last, err)
	}
}

// TestStagingAgreesWithGit stages and unstages each change alone in one repository and with git in a copy of it.
func TestStagingAgreesWithGit(t *testing.T) {
	root := work(t)
	twin := filepath.Join(filepath.Dir(root), "twin")
	index := func(dir string) string { return run(t, dir, "ls-files", "--stage", "-z") }
	same := func(about string) {
		t.Helper()
		if a, b := index(root), index(twin); a != b {
			t.Errorf("%s: the index is %q, with git %q", about, a, b)
		}
	}
	if err := os.CopyFS(twin, os.DirFS(root)); err != nil {
		t.Fatal(err)
	}
	// A link is not copied as one by every version.
	_ = os.Remove(filepath.Join(twin, "typed"))
	if err := os.Symlink("both", filepath.Join(twin, "typed")); err != nil {
		t.Fatal(err)
	}
	for _, c := range look(t, root).Changes {
		if !c.Open() {
			continue
		}
		if err := git.Stage(t.Context(), local.New(), root, []git.Change{c}); err != nil {
			t.Fatal(err)
		}
		run(t, twin, "--literal-pathspecs", "add", "-A", "--", c.Path)
		same("after staging " + c.Path)
	}
	if w := look(t, root); slices.ContainsFunc(w.Changes, git.Change.Open) {
		t.Errorf("something is left: %+v", w.Changes)
	}
	for _, c := range look(t, root).Changes {
		if err := git.Unstage(t.Context(), local.New(), root, []git.Change{c}); err != nil {
			t.Fatal(err)
		}
		paths := []string{c.Path}
		if c.From != "" {
			paths = append(paths, c.From)
		}
		run(t, twin, append([]string{"--literal-pathspecs", "reset", "-q", "--"}, paths...)...)
		same("after unstaging " + c.Path)
	}
	if w := look(t, root); slices.ContainsFunc(w.Changes, git.Change.Staged) {
		t.Errorf("something is staged: %+v", w.Changes)
	}
}

func TestStageManyPaths(t *testing.T) {
	root := repo(t)
	files := map[string]string{}
	for i := range 300 {
		files[strings.Repeat("n", 100)+"/"+strings.Repeat("x", i%10)+string(rune('a'+i%26))+strings.Repeat("y", i/26)] = "1"
	}
	write(t, root, files)
	changes := look(t, root).Changes
	if len(changes) < 200 {
		t.Fatalf("only %d changes", len(changes))
	}
	if err := git.Stage(t.Context(), local.New(), root, changes); err != nil {
		t.Fatal(err)
	}
	// There is no commit to take them back to yet.
	if err := git.Unstage(t.Context(), local.New(), root, changes); err != nil {
		t.Fatal(err)
	}
	if now := look(t, root).Changes; !slices.Equal(now, changes) {
		t.Errorf("%d changes are left", len(now))
	}
}

func TestCompare(t *testing.T) {
	root := work(t)
	diff := func(name string, staged bool) git.Diff {
		t.Helper()
		d, err := git.Compare(t.Context(), local.New(), root, find(t, root, name), staged)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return d
	}
	lines := func(d git.Diff) string {
		var out strings.Builder
		for _, h := range d.Hunks {
			for _, l := range h.Lines {
				out.WriteString(string(l.Sign) + l.Text + "|")
			}
		}
		return out.String()
	}
	for _, c := range []struct {
		name   string
		staged bool
		want   string
	}{{"both", true, "-1|+2|"}, {"both", false, "-2|+3|"}, {"gone", true, "-1|"}, {"unstaged gone", false, "-1|"}, {"changed", false, "-1|+2|"},
		{"*.go", false, "+1|"}, {"x.go", false, "-1|+2|"}, {"-dash", false, "+1|"}, {"new one\n\"ü", false, "+1|"}, {"to", true, ""}} {
		if got := lines(diff(c.name, c.staged)); got != c.want {
			t.Errorf("%q, staged %v: got %q", c.name, c.staged, got)
		}
	}
	if d := diff("bin", true); !d.Binary || len(d.Hunks) > 0 {
		t.Errorf("got %+v", d)
	}
	if d := diff("typed", false); d.OldMode != "100644" || d.NewMode != "120000" {
		t.Errorf("got %+v", d)
	}
	// Lines of a file that look like those of a diff.
	write(t, root, map[string]string{"changed": "@@ -1 +1 @@\n-- a\n++ b\n\ndiff --git a b"})
	d := diff("changed", false)
	if got := lines(d); got != "-1|+@@ -1 +1 @@|+-- a|+++ b|+|+diff --git a b|" || !d.Hunks[0].Lines[5].NoBreak {
		t.Errorf("got %q", got)
	}
}

func TestCompareCutsLongDiffs(t *testing.T) {
	root := repo(t)
	write(t, root, map[string]string{"long": strings.Repeat("a line of text\n", 500_000)})
	d, err := git.Compare(t.Context(), local.New(), root, find(t, root, "long"), false)
	if err != nil || !d.Cut || len(d.Hunks) != 1 || len(d.Hunks[0].Lines) < 1000 {
		t.Errorf("cut %v, %v", d.Cut, err)
	}
}

func TestConflict(t *testing.T) {
	root := messy(t)
	c := find(t, root, "both")
	if !c.Unmerged || c.CanDiscard() || !look(t, root).Merging {
		t.Errorf("got %+v", c)
	}
	d, err := git.Compare(t.Context(), local.New(), root, c, false)
	if err != nil || len(d.Hunks) != 1 {
		t.Errorf("got %+v, %v", d, err)
	}
	if err := git.Discard(t.Context(), local.New(), root, c, nil); !errors.Is(err, git.ErrKeeps) {
		t.Errorf("got %v", err)
	}
	if text, err := git.MergeMessage(t.Context(), local.New(), root); err != nil || text != "Merge branch 'other'" {
		t.Errorf("the message is %q, %v", text, err)
	}
	write(t, root, map[string]string{"both": "4"})
	if err := git.Stage(t.Context(), local.New(), root, []git.Change{c}); err != nil {
		t.Fatal(err)
	}
	var said bytes.Buffer
	if _, err := git.Commit(t.Context(), local.New(), root, "merged", false, &said); err != nil {
		t.Fatalf("%v: %s", err, said.String())
	}
	if parents := strings.Fields(run(t, root, "log", "-1", "--format=%P")); len(parents) != 2 {
		t.Errorf("the merge has the parents %q", parents)
	}
}

func TestSubmodule(t *testing.T) {
	root := repo(t)
	inner := filepath.Join(root, "inner")
	run(t, root, "init", "-q", inner)
	run(t, inner, "config", "user.name", "Test")
	run(t, inner, "config", "user.email", "test@example.com")
	run(t, inner, "commit", "-q", "--allow-empty", "-m", "one")
	if c := find(t, root, "inner/"); !c.Untracked {
		t.Errorf("got %+v", c)
	}
	if err := git.Stage(t.Context(), local.New(), root, []git.Change{find(t, root, "inner/")}); err != nil {
		t.Fatal(err)
	}
	run(t, root, "commit", "-qm", "first")
	run(t, inner, "commit", "-q", "--allow-empty", "-m", "two")
	c := find(t, root, "inner")
	if !c.Submodule || c.Tree != git.Modified || c.CanDiscard() {
		t.Errorf("got %+v", c)
	}
	d, err := git.Compare(t.Context(), local.New(), root, c, false)
	if err != nil || len(d.Hunks) != 1 || !strings.HasPrefix(d.Hunks[0].Lines[0].Text, "Subproject commit ") {
		t.Errorf("got %+v, %v", d, err)
	}
}

func TestDiscard(t *testing.T) {
	root := work(t)
	bin := t.TempDir()
	var trashed []string
	trash := func(_ context.Context, name string) error {
		trashed = append(trashed, filepath.Base(name))
		return os.Rename(name, filepath.Join(bin, filepath.Base(name)))
	}
	read := func(name string) string {
		text, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	for _, name := range []string{"both", "typed", "unstaged gone", "*.go"} {
		if err := git.Discard(t.Context(), local.New(), root, find(t, root, name), trash); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if !slices.Equal(trashed, []string{"both", "typed", "*.go"}) || read(filepath.Join(bin, "both")) != "3\n" {
		t.Errorf("the trash holds %q", trashed)
	}
	// What is staged stays, and only that file is put back.
	if read(filepath.Join(root, "both")) != "2\n" || read(filepath.Join(root, "unstaged gone")) != "1\n" || read(filepath.Join(root, "x.go")) != "2\n" {
		t.Error("the working tree is wrong")
	}
	if c := find(t, root, "both"); c.Index != git.Modified || c.Open() {
		t.Errorf("got %+v", c)
	}
	full := errors.New("full")
	if err := git.Discard(t.Context(), local.New(), root, find(t, root, "changed"), func(context.Context, string) error { return full }); !errors.Is(err, full) {
		t.Errorf("got %v", err)
	}
	if read(filepath.Join(root, "changed")) != "2\n" {
		t.Error("a change is gone that the trash did not take")
	}
}

// TestDiscardDeletesNothingInTheWay discards where git would make way for the file.
func TestDiscardDeletesNothingInTheWay(t *testing.T) {
	root := repo(t)
	write(t, root, map[string]string{"dir/file": "1", "file": "1"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	for _, name := range []string{"dir", "file"} {
		if err := os.RemoveAll(filepath.Join(root, name)); err != nil {
			t.Fatal(err)
		}
	}
	write(t, root, map[string]string{"dir": "mine", "file/mine": "mine"})
	for _, name := range []string{"dir/file", "file"} {
		if err := git.Discard(t.Context(), local.New(), root, find(t, root, name), nil); !errors.Is(err, git.ErrBlocked) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	for _, name := range []string{"dir", "file/mine"} {
		if text, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(text) != "mine" {
			t.Errorf("%s: %q, %v", name, text, err)
		}
	}
}

func hook(t *testing.T, root, name, script string) {
	t.Helper()
	write(t, root, map[string]string{".git/hooks/" + name: "#!/bin/sh\n" + script + "\n"})
	if err := os.Chmod(filepath.Join(root, ".git/hooks", name), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestCommit(t *testing.T) {
	root := repo(t)
	commit := func(message string, amend bool) (string, error) {
		var said bytes.Buffer
		_, err := git.Commit(t.Context(), local.New(), root, message, amend, &said)
		return said.String(), err
	}
	write(t, root, map[string]string{"a": "1"})
	hook(t, root, "post-index-change", "echo ran >>"+filepath.Dir(root)+"/proof")
	if err := git.Stage(t.Context(), local.New(), root, look(t, root).Changes); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "proof")); err == nil {
		t.Error("staging ran a hook")
	}
	hook(t, root, "pre-commit", "echo checked; git diff --cached --name-only -- '*'")
	said, err := commit("one\n\n# not a comment\nbody", false)
	if err != nil || !strings.Contains(said, "checked\na\n") {
		t.Errorf("got %q, %v", said, err)
	}
	if text := run(t, root, "log", "-1", "--format=%B"); text != "one\n\n# not a comment\nbody\n\n" {
		t.Errorf("the message is %q", text)
	}
	hook(t, root, "pre-commit", "echo 'no such luck'; exit 1")
	write(t, root, map[string]string{"a": "2"})
	run(t, root, "add", "a")
	if said, err := commit("two", false); err == nil || !strings.Contains(said, "no such luck") {
		t.Errorf("got %q, %v", said, err)
	}
	if !find(t, root, "a").Staged() {
		t.Error("the refused commit took the change")
	}
	hook(t, root, "pre-commit", "exit 0")
	if said, err := commit("better", true); err != nil {
		t.Errorf("got %q, %v", said, err)
	}
	if text := run(t, root, "log", "--format=%s"); text != "better\n" {
		t.Errorf("the commits are %q", text)
	}
	run(t, root, "config", "--unset", "user.email")
	run(t, root, "config", "user.useConfigOnly", "true")
	write(t, root, map[string]string{"a": "3"})
	run(t, root, "add", "a")
	if said, err := commit("three", false); err == nil || !strings.Contains(said, "user.email") {
		t.Errorf("without an identity: %q, %v", said, err)
	}
}
