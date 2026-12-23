package git_test

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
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

// blamed makes a file that was renamed and changed, and has a line that is not committed.
func blamed(t *testing.T) string {
	t.Helper()
	root := repo(t)
	write(t, root, map[string]string{"old name.txt": "one\ntwo\nthree\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	run(t, root, "mv", "old name.txt", "new\tname.txt")
	write(t, root, map[string]string{"new\tname.txt": "one\nTWO\nthree\nfour\n"})
	run(t, root, "add", ".")
	run(t, root, "-c", "user.name=Es\x1b[31mc", "commit", "-qm", "second: rename and edit")
	write(t, root, map[string]string{"new\tname.txt": "one\nTWO\nthree\nfour\nfive"})
	return root
}

func blame(t *testing.T, root, rev, name string, lines int) git.Blamed {
	t.Helper()
	b, err := git.Blame(t.Context(), local.New(), root, rev, name, lines)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBlameNamesTheCommitOfEachLine(t *testing.T) {
	root := blamed(t)
	first, second := strings.TrimSpace(run(t, root, "rev-parse", "HEAD~1")), strings.TrimSpace(run(t, root, "rev-parse", "HEAD"))
	b := blame(t, root, "", "new\tname.txt", 99)
	var ids, texts []string
	for _, l := range b.Lines {
		ids = append(ids, l.Commit.ID)
		texts = append(texts, l.Text)
	}
	if got, want := strings.Join(texts, "|"), "one|TWO|three|four|five"; got != want {
		t.Errorf("lines: got %q, want %q", got, want)
	}
	want := []string{first, second, first, second, strings.Repeat("0", 40)}
	if strings.Join(ids, " ") != strings.Join(want, " ") {
		t.Errorf("commits: got %v, want %v", ids, want)
	}
}

func TestBlameKnowsWhereAFileCameFrom(t *testing.T) {
	root := blamed(t)
	first := strings.TrimSpace(run(t, root, "rev-parse", "HEAD~1"))
	b := blame(t, root, "", "new\tname.txt", 99)
	c := b.Lines[1].Commit
	if got := []string{c.Author, c.Summary, c.File, c.Previous, c.PreviousFile}; !slices.Equal(got, []string{"Es\x1b[31mc", "second: rename and edit", "new\tname.txt", first, "old name.txt"}) || c.When.IsZero() || b.Shallow {
		t.Errorf("the commit of a changed line: %+v", c)
	}
	if f := b.Lines[0].Commit; !f.Boundary || f.Previous != "" || f.File != "old name.txt" {
		t.Errorf("the first version: %+v", f)
	}
	if !b.Lines[4].Commit.Uncommitted() || b.Lines[1].Commit.Uncommitted() {
		t.Error("only the last line is not committed")
	}
	// A step back reads the file as it was before the commit, under its old name.
	before := blame(t, root, c.Previous, c.PreviousFile, 99)
	if len(before.Lines) != 3 || before.Lines[1].Text != "two" || before.Lines[1].Commit.ID != first {
		t.Errorf("before the commit: %+v", before.Lines)
	}
	if got := blame(t, root, "", "new\tname.txt", 2); len(got.Lines) != 2 {
		t.Errorf("the first two lines: %d", len(got.Lines))
	}
}

func TestBlameContentOfAnOlderVersion(t *testing.T) {
	root := blamed(t)
	first := strings.TrimSpace(run(t, root, "rev-parse", "HEAD~1"))
	data, cut, err := git.Content(t.Context(), local.New(), root, first, "old name.txt", 1<<20)
	if err != nil || cut || string(data) != "one\ntwo\nthree\n" {
		t.Errorf("got %q, %v, %v", data, cut, err)
	}
	data, cut, err = git.Content(t.Context(), local.New(), root, first, "old name.txt", 5)
	if err != nil || !cut || string(data) != "one\nt" {
		t.Errorf("a limit: got %q, %v, %v", data, cut, err)
	}
	if _, _, err := git.Content(t.Context(), local.New(), root, first, "new\tname.txt", 10); !errors.Is(err, git.ErrNotTracked) {
		t.Errorf("a file that did not exist: %v", err)
	}
}

func TestBlameStates(t *testing.T) {
	root := blamed(t)
	write(t, root, map[string]string{"untracked": "1\n", "empty": ""})
	if _, err := git.Blame(t.Context(), local.New(), root, "", "untracked", 1); !errors.Is(err, git.ErrNotTracked) {
		t.Errorf("an untracked file: %v", err)
	}
	for _, rev := range []string{"HEAD", "-x", "main", strings.Repeat("a", 40)} {
		if _, err := git.Blame(t.Context(), local.New(), root, rev, "new\tname.txt", 1); err == nil {
			t.Errorf("the name %q reached git", rev)
		}
	}
	var refused *git.Error
	if _, err := git.Blame(t.Context(), local.New(), filepath.Dir(root), "", "untracked", 1); !errors.As(err, &refused) {
		t.Errorf("outside of a repository: %v", err)
	}
	fresh := filepath.Join(filepath.Dir(root), "fresh")
	run(t, filepath.Dir(root), "init", "-q", "-b", "main", fresh)
	write(t, fresh, map[string]string{"a": "1\n"})
	run(t, fresh, "add", ".")
	if _, err := git.Blame(t.Context(), local.New(), fresh, "", "a", 1); !errors.Is(err, git.ErrNoCommits) {
		t.Errorf("without a commit: %v", err)
	}
	// A name that looks like an option reaches git only after "--".
	run(t, root, "add", "-A")
	run(t, root, "commit", "-qm", "more")
	write(t, root, map[string]string{"-n": "x\n", "a*": "y\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "odd names")
	for name, text := range map[string]string{"-n": "x", "a*": "y"} {
		if b := blame(t, root, "", name, 1); len(b.Lines) != 1 || b.Lines[0].Text != text {
			t.Errorf("%q: %+v", name, b.Lines)
		}
	}
}

func TestBlameInAShallowClone(t *testing.T) {
	root := blamed(t)
	run(t, root, "commit", "-qam", "third")
	copyOf := filepath.Join(filepath.Dir(root), "shallow")
	run(t, filepath.Dir(root), "clone", "-q", "--depth=1", "--no-local", "file://"+root, copyOf)
	b := blame(t, copyOf, "", "new\tname.txt", 9)
	if !b.Shallow || len(b.Lines) != 5 || b.Lines[0].Commit.Previous != "" || !b.Lines[0].Commit.Boundary {
		t.Errorf("got shallow %v and %+v", b.Shallow, b.Lines[0].Commit)
	}
}

func TestBlameKeepsRawBytes(t *testing.T) {
	root := repo(t)
	write(t, root, map[string]string{"raw": "a\r\n\xff\xfe\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "raw")
	b := blame(t, root, "", "raw", 9)
	if len(b.Lines) != 2 || b.Lines[0].Text != "a\r" || b.Lines[1].Text != "\xff\xfe" {
		t.Errorf("got %+v", b.Lines)
	}
}

// snapshot is every file below dir with its content, to see that nothing changes.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	all := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		all[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// trapped makes a repository whose configuration holds every way to run a program or to change what a blame shows. It
// returns the repository, the file that a program of the configuration would write, and the commit that changed line 2.
func trapped(t *testing.T) (root, proof, second string) {
	t.Helper()
	root = repo(t)
	outer := filepath.Dir(root)
	proof = filepath.Join(outer, "proof")
	script := filepath.Join(outer, "trap.sh")
	write(t, outer, map[string]string{"trap.sh": "#!/bin/sh\necho ran >> '" + proof + "'; cat\n", "map": "Mapped <mapped@example.com> <test@example.com>\n"})
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, root, map[string]string{"file.txt": "1\nthe quick brown fox\n", ".gitattributes": "* filter=evil diff=evil\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first")
	write(t, root, map[string]string{"file.txt": "1\nthe quick brown dog\n"})
	run(t, root, "commit", "-qam", "second")
	second = strings.TrimSpace(run(t, root, "rev-parse", "HEAD"))
	// A commit that claims to be signed, so that showing signatures would call the program.
	tree := strings.TrimSpace(run(t, root, "rev-parse", "HEAD^{tree}"))
	who := "Test <test@example.com> 1700000000 +0000"
	signed := "tree " + tree + "\nparent " + second + "\nauthor " + who + "\ncommitter " + who +
		"\ngpgsig -----BEGIN PGP SIGNATURE-----\n \n abc\n -----END PGP SIGNATURE-----\n\nsigned\n"
	run(t, root, "update-ref", "HEAD", hashCommit(t, root, signed))
	write(t, outer, map[string]string{"ignore": second + "\n"})
	for key, value := range map[string]string{"core.fsmonitor": script, "diff.external": script, "diff.evil.command": script, "diff.evil.textconv": script,
		"filter.evil.clean": script, "filter.evil.smudge": script, "filter.evil.process": script, "filter.evil.required": "true", "core.pager": script,
		"gpg.program": script, "log.showSignature": "true", "blame.ignoreRevsFile": filepath.Join(outer, "ignore"),
		"blame.markIgnoredLines": "true", "blame.markUnblamableLines": "true", "mailmap.file": filepath.Join(outer, "map"), "core.hooksPath": outer} {
		run(t, root, "config", key, value)
	}
	write(t, root, map[string]string{"file.txt": "1\nthe quick brown dog\nagain\n"})
	return root, proof, second
}

// TestBlameRunsNothingFromTheConfiguration looks at a file with every way the configuration could run a program or
// change what a blame shows, and sees that nothing ran and nothing changed.
func TestBlameRunsNothingFromTheConfiguration(t *testing.T) {
	root, proof, second := trapped(t)
	before := snapshot(t, filepath.Dir(root))
	b := blame(t, root, "", "file.txt", 9)
	if _, err := git.Log(t.Context(), local.New(), root, "", 0, 9); err != nil {
		t.Fatal(err)
	}
	if _, _, err := git.Content(t.Context(), local.New(), root, second, "file.txt", 99); err != nil {
		t.Fatal(err)
	}
	if said, err := os.ReadFile(proof); err == nil {
		t.Fatalf("the configuration ran something: %s", said)
	}
	after := snapshot(t, filepath.Dir(root))
	if !maps.Equal(before, after) {
		t.Errorf("files came, went or changed")
	}
	// The file of ignored revisions would give the line to the commit before, and the mailmap would rename the author.
	if c := b.Lines[1].Commit; c.ID != second || c.Author != "Test" {
		t.Errorf("a setting changed the blame: %+v", c)
	}
	// The traps work: without the precautions git springs them.
	unprotected := exec.Command("git", "blame", "--porcelain", "file.txt")
	unprotected.Dir = root
	_ = unprotected.Run() // the filter that is no filter server fails it, after it has run
	if _, err := os.Stat(proof); err != nil {
		t.Error("the traps prove nothing")
	}
}

func hashCommit(t *testing.T, root, text string) string {
	t.Helper()
	cmd := exec.Command("git", "hash-object", "-t", "commit", "-w", "--stdin")
	cmd.Dir, cmd.Stdin = root, strings.NewReader(text)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// slow is a host whose git never answers a blame until it is stopped.
type slow struct{ fsys.FS }

func (s slow) Run(ctx context.Context, c fsys.Command) (int, error) {
	for _, a := range c.Args {
		if a == "blame" {
			<-ctx.Done()
			return 0, ctx.Err()
		}
	}
	return s.FS.Run(ctx, c)
}

func TestBlameEndsWithItsContext(t *testing.T) {
	root := blamed(t)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, err := git.Blame(ctx, slow{local.New()}, root, "", "new\tname.txt", 5)
		done <- err
	}()
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v", err)
		}
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatal("the blame did not stop")
	}
}
