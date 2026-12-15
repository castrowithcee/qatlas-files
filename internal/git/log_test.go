package git_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func log(t *testing.T, root, from string, skip, n int) []git.LogEntry {
	t.Helper()
	all, err := git.Log(t.Context(), local.New(), root, from, skip, n)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// joined makes a repository with a root commit, a rename and a merge, and a setting that would run a program for every
// commit of the history. That makes the file proof.
func joined(t *testing.T) (root, proof string) {
	t.Helper()
	root = repo(t)
	write(t, root, map[string]string{"old": "a text that is long enough\nto be found again\n", "gone": "1\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "first\n\nBecause.\n\nReally.")
	run(t, root, "checkout", "-qb", "topic")
	run(t, root, "mv", "old", "new ü")
	run(t, root, "rm", "-q", "gone")
	run(t, root, "commit", "-qm", "rename", "--author=Jörg J <j@example.com>", "--date=2020-01-02T03:04:05Z")
	run(t, root, "checkout", "-q", "main")
	write(t, root, map[string]string{"other": "1\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "main goes on")
	run(t, root, "merge", "-q", "--no-edit", "topic")
	proof = filepath.Join(filepath.Dir(root), "proof")
	write(t, root, map[string]string{".git/check": "#!/bin/sh\ntouch '" + proof + "'\n"})
	if err := os.Chmod(filepath.Join(root, ".git/check"), 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, root, "config", "log.showSignature", "true")
	run(t, root, "config", "gpg.program", filepath.Join(root, ".git/check"))
	return root, proof
}

func TestLog(t *testing.T) {
	root, proof := joined(t)
	all := log(t, root, "", 0, 10)
	if len(all) != 4 || !all[0].Merge || all[0].Subject != "Merge branch 'topic'" || !strings.Contains(all[0].Refs, "main") {
		t.Fatalf("got %+v", all)
	}
	first := all[3]
	if when := first.When; time.Since(when) > time.Hour || first.ID == "" {
		t.Errorf("the first one is %+v", first)
	}
	first.ID, first.When = "", time.Time{}
	if want := (git.LogEntry{Author: "Test", Subject: "first", Body: "Because.\n\nReally."}); first != want {
		t.Errorf("got %+v, want %+v", first, want)
	}
	rename := all[slices.IndexFunc(all, func(e git.LogEntry) bool { return e.Subject == "rename" })]
	if rename.Author != "Jörg J" || rename.Parent != all[3].ID || rename.When.UTC().Format(time.DateTime) != "2020-01-02 03:04:05" {
		t.Errorf("the rename is %+v", rename)
	}
	if rest := log(t, root, all[0].ID, 2, 1); len(rest) != 1 || rest[0].ID != all[2].ID {
		t.Errorf("a later part is %+v", rest)
	}
	if _, err := os.Stat(proof); err == nil {
		t.Error("the history ran a program of the repository")
	}
}

func TestTouched(t *testing.T) {
	root, _ := joined(t)
	all := log(t, root, "", 0, 10)
	for _, c := range []struct {
		subject, want string
	}{{"first", "A gone, A old"}, {"rename", "D gone, R new ü from old"}, {"Merge branch 'topic'", "D gone, R new ü from old"}} {
		entry := all[slices.IndexFunc(all, func(e git.LogEntry) bool { return e.Subject == c.subject })]
		touched, err := git.Touched(t.Context(), local.New(), root, entry.ID, entry.Parent)
		var got []string
		for _, f := range touched {
			text := string(rune(f.Index)) + " " + f.Path
			if f.From != "" {
				text += " from " + f.From
			}
			got = append(got, text)
		}
		if strings.Join(got, ", ") != c.want || err != nil {
			t.Errorf("%s touches %q, %v", c.subject, got, err)
		}
		for _, f := range touched {
			d, err := git.CompareCommit(t.Context(), local.New(), root, entry.ID, entry.Parent, f)
			if err != nil || (f.Index == git.Renamed) != (len(d.Hunks) == 0) {
				t.Errorf("%s, %s: got %+v, %v", c.subject, f.Path, d, err)
			}
		}
	}
}

// TestLongLog wants the first part of 100,000 commits within a second.
func TestLongLog(t *testing.T) {
	root := repo(t)
	var in strings.Builder
	for i := range 100_000 {
		fmt.Fprintf(&in, "commit refs/heads/main\ncommitter T <t@example.com> %d +0000\ndata 4\nwork\n", 1_500_000_000+i)
	}
	cmd := exec.Command("git", "-C", root, "fast-import", "--quiet")
	cmd.Stdin = strings.NewReader(in.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	before := time.Now()
	first := log(t, root, "", 0, 200)
	if took := time.Since(before); len(first) != 200 || took > testwait.Scaled(time.Second) {
		t.Errorf("%d commits in %v", len(first), took)
	}
	if last := log(t, root, first[0].ID, 99_900, 200); len(last) != 100 || last[99].Parent != "" {
		t.Errorf("the last part has %d commits", len(last))
	}
}
