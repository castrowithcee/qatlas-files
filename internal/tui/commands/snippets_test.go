package commands_test

import (
	"context"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// snippetScreen is a screen over a memory host with entries, whose collection holds text; an empty text is none at all.
func snippetScreen(t *testing.T, text string) (s *screenWith, ran *fsys.Command) {
	t.Helper()
	f := host(t)
	for _, name := range []string{"/srv/a.log", "/srv/b.log"} {
		must(t, f.Create(t.Context(), name, 0o644, strings.NewReader("")))
	}
	ran = &fsys.Command{}
	f.Command = func(_ context.Context, c fsys.Command) (int, error) {
		if len(c.Args) < 4 {
			return 1, nil
		}
		*ran = c
		_, err := io.WriteString(c.Stdout, "done\n")
		return 0, err
	}
	s = &screenWith{}
	s.Screen, s.keep = startKeeping(t, f, "/srv", nil, false, func(keep *store.Store) {
		file, err := keep.Snippets()
		must(t, err)
		s.file = file.Path()
		if text != "" {
			must(t, os.WriteFile(s.file, []byte(text), 0o600))
		}
	})
	return s, ran
}

func stored(t *testing.T, s *screenWith) []snippets.Snippet {
	t.Helper()
	file, err := s.keep.Snippets()
	must(t, err)
	all, _, err := file.Load()
	must(t, err)
	return all
}

const collection = `version: 1
snippets:
  - name: Count Lines
    command: wc -l {}
    tags: [text]
  - name: Logs only
    command: gzip {}
    files: "*.log"
  - name: Greet
    command: echo {{who}} {}
    confirm: true
  - name: Windows
    command: dir
    shell: powershell
`

func TestSnippetsListAndPattern(t *testing.T) {
	s, ran := snippetScreen(t, collection)
	s.Press("&")
	s.Has("Count Lines", "wc -l {}", "text", "Greet")
	s.Lacks("Logs only", "Windows")
	s.Type("count")
	s.Lacks("Greet")
	s.Press("enter")
	s.Has("$ wc -l", "done", "Ended with code 0.", "Count Lines")
	if want := []string{"sh", "-c", `wc -l "$@"`, "sh", "/srv/-rf"}; !slices.Equal(ran.Args, want) || ran.Dir != "/srv" {
		t.Errorf("ran %q in %s", ran.Args, ran.Dir)
	}
}

func TestSnippetWithPatternNeedsEveryEntry(t *testing.T) {
	for name, keys := range map[string]struct {
		keys  []string
		shown bool
	}{
		"all match":   {[]string{"down", "space", "down", "space"}, true},
		"one differs": {[]string{"space", "down", "space"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := snippetScreen(t, collection)
			// The entries are -rf, a b.txt, a.log and b.log.
			if keys.shown {
				s.Press("down")
			}
			s.Press(keys.keys...)
			s.Press("&")
			if keys.shown {
				s.Has("Logs only")
			} else {
				s.Lacks("Logs only")
			}
		})
	}
}

func TestSnippetAsksAndConfirms(t *testing.T) {
	s, ran := snippetScreen(t, collection)
	s.Press("&")
	s.Type("greet")
	s.Press("enter")
	s.Has("Value for who")
	s.Type("you; rm -rf /")
	s.Press("enter")
	s.Has("Use Greet?", "'you; rm -rf /'", "'/srv/-rf'")
	if ran.Args != nil {
		t.Fatalf("ran %q before the answer", ran.Args)
	}
	s.Press("n")
	s.Has("Snippets", "greet", "echo {{who}} {}")
	s.Press("enter")
	s.Type("x")
	s.Press("enter", "y")
	s.Has("done")
	if got := ran.Args; len(got) != 6 || !strings.Contains(strings.Join(got, "|"), "|x") || strings.Contains(got[2], "/srv") {
		t.Errorf("ran %q", got)
	}
	again := slices.Clone(ran.Args)
	ran.Args = nil
	s.Press("ctrl+r")
	if !slices.Equal(ran.Args, again) {
		t.Errorf("once more ran %q", ran.Args)
	}
}

func TestSnippetsInTheCommandSearch(t *testing.T) {
	s, ran := snippetScreen(t, collection+"  - name: Help\n    command: ls\n")
	s.Press(":")
	s.Type("count lines")
	s.Has("count lines", "Snippet Count Lines: wc -l {}")
	s.Press("enter")
	s.Has("done")
	if len(ran.Args) != 5 {
		t.Errorf("ran %q", ran.Args)
	}
	s.Press("t")
	s.Command("greet")
	s.Has("Value for who")
	s.Press("esc")
	s.Has("Count Lines")
	s.Press("esc")
	s.Press(":")
	s.Type("help (2)")
	s.Has("Snippet Help: ls")
	s.Press("esc", ":")
	s.Type("logs only")
	s.Lacks("Snippet Logs only")
}

func TestSnippetsSaveAndReplace(t *testing.T) {
	s, _ := snippetScreen(t, "version: 1\nsnippets:\n  - name: keep\n    command: ls\n    keys: {other: x}\n    note: mine\n")
	s.Press("!")
	s.Type("du -sh {}")
	s.Press("ctrl+s")
	s.Has("Name and command are required", "du -sh {}")
	s.Type("size")
	s.Press("ctrl+s")
	s.Has("Saved the snippet size.")
	if all := stored(t, s); len(all) != 2 || all[1].Name != "size" || all[1].Command != "du -sh {}" {
		t.Fatalf("stored %+v", all)
	}
	s.Press("!")
	s.Type("du {}")
	s.Press("ctrl+s")
	s.Type("keep")
	s.Press("ctrl+s")
	s.Has("A snippet named keep exists.")
	s.Press("esc")
	s.Has("Name and command are required", "du {}", "keep")
	if stored(t, s)[0].Command != "ls" {
		t.Fatal("replaced after a no")
	}
	s.Press("ctrl+s", "y")
	s.Has("Saved the snippet keep.")
	all := stored(t, s)
	if len(all) != 2 || all[0].Command != "du {}" || all[0].Keys["other"] != "x" {
		t.Fatalf("stored %+v", all)
	}
	data, err := os.ReadFile(s.file)
	must(t, err)
	if !strings.Contains(string(data), "note: mine") {
		t.Errorf("lost an unknown key:\n%s", data)
	}
	if left, _ := os.ReadDir(s.keep.Local()); slices.ContainsFunc(left, func(e os.DirEntry) bool { return strings.HasPrefix(e.Name(), "snippet-") }) {
		t.Errorf("a draft is left: %v", left)
	}
}

func TestSnippetsMissingBrokenAndNewer(t *testing.T) {
	s, _ := snippetScreen(t, "")
	s.Press("&")
	s.Has("No snippets yet. Press ctrl+s")
	for name, text := range map[string]string{"broken": "snippets: [", "newer": "version: 99\nsnippets: []\n"} {
		t.Run(name, func(t *testing.T) {
			s, _ := snippetScreen(t, text)
			s.Press("&")
			s.Has("The snippets")
			s.Press("esc", "!")
			s.Type("ls")
			s.Press("ctrl+s")
			s.Type("new")
			s.Press("ctrl+s")
			s.Has("The snippet was not saved")
			s.Press("esc", ":")
			s.Type("run command")
			s.Has("run command")
			data, err := os.ReadFile(s.file)
			must(t, err)
			if string(data) != text {
				t.Errorf("wrote %q", data)
			}
		})
	}
}

func TestGoldenSnippets(t *testing.T) {
	s, _ := snippetScreen(t, collection)
	s.Press("&")
	s.Golden("snippets-80-en")
	s.Press("esc", "!")
	s.Type("du -sh {}")
	s.Golden("ask-save-80-en")
	s.Press("ctrl+s")
	s.Golden("snippets-save-80-en")
	s.Press("esc")
	s.Command("language")
	s.Press("&")
	s.Golden("snippets-80-de")
}
