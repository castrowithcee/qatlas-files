package project_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
	"github.com/castrowithcee/qatlas-files/internal/tui/project"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

// blamed starts the blame of a file of the repository.
func blamed(t *testing.T, root, name string, width int) *tuitest.Screen {
	t.Helper()
	s := start(t, filepath.Join(root, name), width, 24, project.KindBlame)
	s.Has(name)
	return s
}

// id is the short ID of a commit.
func id(t *testing.T, root, rev string) string {
	t.Helper()
	return strings.TrimSpace(run(t, root, "rev-parse", "--short=8", rev))
}

func TestBlameShowsTheCommitOfEachLine(t *testing.T) {
	root := past(t)
	write(t, root, map[string]string{"main.go": strings.Replace(code, "41", "42", 1) + "// local\n"})
	s := blamed(t, root, "main.go", 120)
	s.Has("working tree", id(t, root, "HEAD"), id(t, root, "HEAD~1"), "Test", "2026-01-01", "2026-01-02", "const answer = 42", "Not committed", "// local")
	// A commit shows with its first line only.
	if n := strings.Count(s.Text(), id(t, root, "HEAD~1")); n != 2 {
		t.Errorf("the first commit shows %d times:\n%s", n, s.Text())
	}
}

func TestBlameOfTheMarkedFileAndOfTheViewer(t *testing.T) {
	root := past(t)
	s := start(t, root, 120, 24, folder.Kind)
	mark(t, s, "main.go")
	s.Command("blame")
	s.Has("main.go  working tree", id(t, root, "HEAD"))
	s = start(t, root, 120, 24, project.Kind)
	mark(t, s, "todo.txt")
	s.Command("blame")
	s.Has("Git does not have this file")
	s = start(t, filepath.Join(root, "main.go"), 120, 24, viewer.Kind)
	s.Command("blame")
	s.Has("main.go  working tree", id(t, root, "HEAD"))
	s = start(t, root, 120, 24, project.KindHistory)
	s.Command("blame")
	s.Has("Mark a file, or open one, to blame it.")
}

func TestBlameEnterShowsTheCommit(t *testing.T) {
	root := past(t)
	s := blamed(t, root, "main.go", 120)
	s.Press("down", "down", "down")
	s.Has(">bab5a4db")
	s.Press("enter")
	s.Has("raise the answer", "It was too low.", "main.go")
	s.Press("esc")
	s.Has(id(t, root, "HEAD"))
	// The first lines come from the first commit.
	s = blamed(t, root, "main.go", 120)
	s.Press("enter")
	s.Has("first")
	write(t, root, map[string]string{"main.go": code + "// local\n"})
	s = blamed(t, root, "main.go", 120)
	s.Press("end", "enter")
	s.Has("This line is not committed yet")
}

// renamed makes a file that changes its name with its second commit.
func renamed(t *testing.T) string {
	t.Helper()
	root := past(t)
	write(t, root, map[string]string{"deep/old.txt": "one\ntwo\nthree\n"})
	run(t, root, "add", "deep/old.txt")
	run(t, root, "commit", "-qm", "add old")
	run(t, root, "mv", "deep/old.txt", "deep/new.txt")
	write(t, root, map[string]string{"deep/new.txt": "one\nTWO\nthree\n"})
	run(t, root, "add", ".")
	run(t, root, "commit", "-qm", "rename and change")
	return root
}

func TestBlameStepsBackAndForward(t *testing.T) {
	root := renamed(t)
	first, second := id(t, root, "HEAD~1"), id(t, root, "HEAD")
	s := blamed(t, root, "deep/new.txt", 120)
	s.Has(first, second, "TWO")
	s.Press("b")
	s.Has("The marked line comes from the first version")
	// The second line was changed by the last commit, so the file as it was before has the old name and text.
	s.Press("down", "b")
	s.Has("deep/old.txt  at "+first, "two")
	s.Lacks("TWO", second)
	s.Press("b")
	s.Has("comes from the first version")
	s.Press("}")
	s.Has("deep/new.txt  working tree", "TWO")
	s.Press("}")
	s.Has("This is the newest version.")
	// esc returns to the newer version as well.
	s.Press("b", "esc")
	s.Has("deep/new.txt  working tree", "TWO")
	s.Press("b")
	s.Has("deep/old.txt  at " + first)
}

func TestBlameStepBackRefusals(t *testing.T) {
	root := past(t)
	write(t, root, map[string]string{"main.go": code + "// local\n"})
	s := blamed(t, root, "main.go", 120)
	s.Press("end", "b")
	s.Has("This line is not committed yet")
	s.Press("home", "b")
	s.Has("comes from the first version of the file")
	// A shallow clone has no commit before its first one, whatever the file looked like.
	clone := filepath.Join(filepath.Dir(root), "shallow")
	run(t, filepath.Dir(root), "clone", "-q", "--depth=1", "--no-local", "file://"+root, clone)
	s = blamed(t, clone, "main.go", 120)
	s.Has("This clone is shallow")
	s.Press("b")
	s.Has("This clone is shallow and has no commit before the marked one.")
}

func TestBlameSearch(t *testing.T) {
	root := past(t)
	s := blamed(t, root, "main.go", 120)
	s.Press("/")
	s.Type("ANSWER")
	s.Press("enter")
	has := func(text string) {
		t.Helper()
		for _, line := range strings.Split(s.Text(), "\n") {
			if strings.Contains(line, ">") && strings.Contains(line, text) {
				return
			}
		}
		t.Fatalf("the mark is not on %q:\n%s", text, s.Text())
	}
	has("// answer is known.")
	s.Press("]")
	has("const answer = 42")
	s.Press("]")
	has("println(answer)")
	s.Press("]")
	has("// answer is known.")
	s.Press("[")
	has("println(answer)")
	s.Press("esc")
	s.Press("]")
	s.Has("Search for a text first.")
	s.Press("/")
	s.Type("nothing like it")
	s.Press("enter")
	s.Has("No match for nothing like it.")
}

func TestBlameStatesWithoutLines(t *testing.T) {
	root := past(t)
	write(t, root, map[string]string{"empty": "", "blob.bin": "a\x00b"})
	run(t, root, "add", "empty", "blob.bin")
	run(t, root, "commit", "-qm", "odd files")
	outside := filepath.Join(filepath.Dir(root), "outside")
	write(t, filepath.Dir(root), map[string]string{"outside": "text\n"})
	for name, want := range map[string]string{"todo.txt": "Git does not have this file", "empty": "The file is empty", "blob.bin": "This is a binary file",
		"tool": "not a regular file", "gone": "It does not exist."} {
		s := start(t, filepath.Join(root, name), 120, 24, project.KindBlame)
		s.Has(want)
	}
	s := start(t, outside, 120, 24, project.KindBlame)
	s.Has("not in a Git repository")
	s = start(t, root, 120, 24, folder.Kind)
	mark(t, s, "tool")
	s.Command("blame")
	s.Has("not a regular file")
}

func TestBlameInARepositoryWithoutACommit(t *testing.T) {
	root := shop(t)
	s := start(t, filepath.Join(root, "tool", "x"), 120, 24, project.KindBlame)
	write(t, root, map[string]string{"tool/x": "1\n"})
	run(t, filepath.Join(root, "tool"), "add", "x")
	s = start(t, filepath.Join(root, "tool", "x"), 120, 24, project.KindBlame)
	s.Has("The repository has no commit yet.")
}

func TestBlameShowsForeignTextEscaped(t *testing.T) {
	root := shop(t)
	write(t, root, map[string]string{"odd.txt": "a\r\nb\xff\x1b[31m red\r\nc\ttab\n"})
	run(t, root, "add", "odd.txt")
	run(t, root, "-c", "user.name=Es\x1b[2Jc \u202e", "commit", "-qm", "odd\x1b[2J", "--", "odd.txt")
	s := blamed(t, root, "odd.txt", 120)
	if strings.Contains(s.View(), "\x1b") {
		t.Errorf("a control character reached the terminal:\n%q", s.View())
	}
	s.Has(`Es\x1b[2Jc`, `b\xff\x1b[31m red`, "1 a", "c   tab")
}

func TestBlameKeepsALongFileShort(t *testing.T) {
	root := shop(t)
	write(t, root, map[string]string{"long.txt": strings.Repeat("line\n", 20001)})
	run(t, root, "add", "long.txt")
	run(t, root, "commit", "-qm", "long", "--", "long.txt")
	s := blamed(t, root, "long.txt", 120)
	s.Has("Only the first 20000 lines are shown.")
	s.Press("end")
	s.Has("20000 line")
	s.Lacks("20001")
}

// slow is a host whose git never answers a blame until it is stopped.
type slow struct{ fsys.FS }

func (s slow) Run(ctx context.Context, c fsys.Command) (int, error) {
	if len(c.Args) > 0 && strings.Contains(strings.Join(c.Args, " "), " blame ") {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	return s.FS.Run(ctx, c)
}

func TestBlameStopsWithEsc(t *testing.T) {
	root := past(t)
	opts := optionsOn(t, filepath.Join(root, "main.go"), project.KindBlame, slow{local.New()})
	s := tuitest.NewAsync(t, tuitest.Plain, 120, 24, opts)
	s.WaitFor("Loading the commits")
	s.Has("const answer = 42", "esc stop")
	s.Press("esc")
	s.Has("Stopped before the commits were loaded.", "const answer = 42")
	s.Lacks("Loading the commits")
	// The next esc has nothing to stop, and the lines stay.
	s.Press("esc")
	s.Has("const answer = 42")
	s.Press("R")
	s.WaitFor("Loading the commits")
}

// gated is a host whose git answers for the content of an older version only while it is open.
type gated struct {
	fsys.FS
	open *atomic.Bool
}

func (g gated) Run(ctx context.Context, c fsys.Command) (int, error) {
	if !g.open.Load() && strings.Contains(strings.Join(c.Args, " "), " cat-file ") {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	return g.FS.Run(ctx, c)
}

func TestBlameOfAnOlderVersionGoesOnAfterAStop(t *testing.T) {
	root := renamed(t)
	var open atomic.Bool
	s := tuitest.NewAsync(t, tuitest.Plain, 120, 24, optionsOn(t, filepath.Join(root, "deep/new.txt"), project.KindBlame, gated{local.New(), &open}))
	s.WaitFor(id(t, root, "HEAD"))
	s.Press("down", "b")
	s.WaitFor("Reading the file")
	s.Press("esc", "esc")
	s.Has("working tree")
	open.Store(true)
	s.Press("b", "R")
	s.WaitFor("deep/old.txt  at " + id(t, root, "HEAD~1"))
	s.WaitFor(">" + id(t, root, "HEAD~1"))
	s.Press("enter")
	s.WaitFor("add old")
}

func TestGoldenBlame(t *testing.T) {
	root := renamed(t)
	write(t, root, map[string]string{"deep/new.txt": "one\nTWO\nthree\nfour\n"})
	for _, width := range []int{50, 70, 120} {
		s := blamed(t, root, "deep/new.txt", width)
		s.Golden(fmt.Sprintf("blame-%d-en", width))
		s.Press("down", "b")
		s.Command("language")
		s.Golden(fmt.Sprintf("blame-%d-de", width))
	}
}
