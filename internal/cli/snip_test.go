package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// snip runs qfiles with args against a collection in a folder of its own. The person confirms line, or leaves the
// list where it is empty; seen gets what the list was given.
func snip(t *testing.T, line string, args []string, seen func([]snippets.Snippet, error, string)) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut, nil, func(all []snippets.Snippet, loadErr error, filter string) (string, bool, error) {
		if seen != nil {
			seen(all, loadErr, filter)
		}
		return line, line != "", nil
	})
	return code, out.String(), errOut.String()
}

// collection puts content into the collection of a new folder and returns its file.
func collection(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv(store.DirEnv, dir)
	file := filepath.Join(dir, store.SnippetsName)
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestSnipListsEverySnippetWithoutPatternOrQuestion(t *testing.T) {
	const content = "version: 1\nsnippets:\n  - name: logs\n    command: tail {}\n    files: '*.log'\n    confirm: true\n"
	file := collection(t, content)
	var filter string
	var all []snippets.Snippet
	code, out, errOut := snip(t, "", []string{"snip", "lo", "gs"}, func(a []snippets.Snippet, err error, f string) {
		all, filter = a, f
		if err != nil {
			t.Error(err)
		}
	})
	if code != 0 || out != "" || errOut != "" {
		t.Errorf("leaving the list: code %d, output %q %q", code, out, errOut)
	}
	if filter != "lo gs" || len(all) != 1 || all[0].Files != "" || all[0].Confirm {
		t.Errorf("filter %q, snippets %+v", filter, all)
	}
	if after, err := os.ReadFile(file); err != nil || string(after) != content {
		t.Errorf("the collection changed: %q, %v", after, err)
	}
}

func TestSnipPassesWhyTheCollectionIsUnusable(t *testing.T) {
	collection(t, "version: 999\n")
	var loadErr error
	snip(t, "", []string{"snip"}, func(_ []snippets.Snippet, err error, _ string) { loadErr = err })
	if newer := (*snippets.NewerError)(nil); !errors.As(loadErr, &newer) {
		t.Errorf("got %v", loadErr)
	}
}

func TestSnipRunsTheLineHereAndEndsWithItsCode(t *testing.T) {
	testwait.NotOnWindows(t, testwait.NoCommands)
	collection(t, "version: 1\n")
	t.Chdir(t.TempDir())
	for _, c := range []struct {
		line string
		code int
		out  string
	}{
		{"echo made > here; cat here", 0, "made\n"},
		// Codes the kit keeps for itself pass through too.
		{"exit 2", 2, ""},
		{"exit 126", 126, ""},
		{"kill -INT $$", 130, ""},
	} {
		code, out, errOut := snip(t, c.line, []string{"snip"}, nil)
		if code != c.code || out != "$ "+c.line+"\n"+c.out || errOut != "" {
			t.Errorf("%q: code %d, output %q %q", c.line, code, out, errOut)
		}
	}
	if _, err := os.Stat("here"); err != nil {
		t.Error("the line did not run in the current folder:", err)
	}
}

func TestSnipNeedsATerminal(t *testing.T) {
	code, _, errOut := run(t, "snip")
	if code != 2 || !strings.Contains(errOut, "needs a terminal") || !strings.Contains(errOut, "Run it in a terminal") {
		t.Errorf("code %d, %q", code, errOut)
	}
}

func TestArgsOfTheShortNames(t *testing.T) {
	for program, want := range map[string][]string{
		"qfiles": {"a"}, "/usr/bin/qsn": {"snip", "a"}, "qsnip": {"snip", "a"}, "./qsnx": {"a"},
	} {
		if got := Args(program, []string{"a"}); !slices.Equal(got, want) {
			t.Errorf("%q: %q", program, got)
		}
	}
	collection(t, "version: 1\n")
	for _, program := range []string{"qfiles", "qsn", "qsnip"} {
		args := []string{"word"}
		if program == "qfiles" {
			args = []string{"snip", "word"}
		}
		filter := ""
		snip(t, "", Args(program, args), func(_ []snippets.Snippet, _ error, f string) { filter = f })
		if filter != "word" {
			t.Errorf("%s: filter %q", program, filter)
		}
	}
}
