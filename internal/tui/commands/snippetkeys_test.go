package commands_test

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

const keyed = `version: 1
snippets:
  - name: Count Lines
    command: wc -l {}
    keys: {qfiles: "1", other: x}
  - name: Second
    command: echo second
    keys: {qfiles: "1"}
  - name: Held
    command: echo held
    keys: {qfiles: r}
  - name: Reserved
    command: echo reserved
    keys: {qfiles: k}
  - name: Forbidden
    command: echo forbidden
    keys: {qfiles: f1}
  - name: Nonsense
    command: echo nonsense
    keys: {qfiles: abc}
  - name: As save
    command: echo save
    keys: {qfiles: ctrl+s}
  - name: As rename
    command: echo rename
    keys: {qfiles: F2}
  - name: As delete
    command: echo delete
    keys: {qfiles: delete}
  - name: Logs only
    command: gzip {}
    files: "*.log"
    keys: {qfiles: "2"}
`

func startKeys(t *testing.T, text string) (*screenWith, func() []string) {
	t.Helper()
	s, ran := snippetScreen(t, text)
	return s, func() []string { return ran.Args }
}

func TestSnippetKeys(t *testing.T) {
	s, args := startKeys(t, keyed)
	s.Has("Snippet keys", "Second: The key 1 belongs to the snippet Count Lines.", "Held: The key r belongs to the action",
		"Reserved:", "Forbidden:", "Nonsense:", "As save: The key ctrl+s", "As rename: The key F2 belongs to the action rename.",
		"As delete: The key delete belongs to the action delete.")
	s.Press("esc")
	s.Press("k")
	s.Press("/")
	s.Type("count")
	s.Has("1", "Count Lines", "Runs this snippet")
	s.Press("esc", "esc")
	s.Press("&")
	s.Has("key 1")
	s.Lacks("key k", "key r", "key F2", "key ctrl+s", "key delete")
	s.Press("esc")

	s.Press("2")
	s.Has("The snippet Logs only does not fit the selected entries.")
	if args() != nil {
		t.Errorf("ran %q", args())
	}
	s.Press("1")
	if want := []string{"sh", "-c", `wc -l "$@"`, "sh", "/srv/-rf"}; !slices.Equal(args(), want) {
		t.Errorf("ran %q, want %q", args(), want)
	}
}

func TestSnippetKeyReadsAnew(t *testing.T) {
	s, args := startKeys(t, "version: 1\nsnippets:\n  - name: Gone\n    command: echo gone\n    keys: {qfiles: \"1\"}\n")
	must(t, os.WriteFile(s.file, []byte("version: 1\nsnippets: []\n"), 0o600))
	s.Press("1")
	s.Has("The snippet Gone no longer has this key.")
	if args() != nil {
		t.Errorf("ran %q", args())
	}
}

func TestSnippetKeyInAnArchive(t *testing.T) {
	f := host(t)
	var packed bytes.Buffer
	z := zip.NewWriter(&packed)
	_, err := z.Create("readme")
	must(t, err)
	must(t, z.Close())
	must(t, f.Create(t.Context(), "/srv/x.zip", 0o644, &packed))
	var ran [][]string
	f.Command = func(_ context.Context, c fsys.Command) (int, error) {
		if slices.Contains(c.Args, "echo here") { // the folder runs commands of its own
			ran = append(ran, c.Args)
		}
		return 0, nil
	}
	s, _ := startKeeping(t, archive.New(f), "/srv/x.zip/", nil, false, func(keep *store.Store) {
		file, err := keep.Snippets()
		must(t, err)
		must(t, os.WriteFile(file.Path(), []byte("version: 1\nsnippets:\n  - name: Here\n    command: echo here\n    keys: {qfiles: \"1\"}\n"), 0o600))
	})
	s.Has("archive, read-only", "readme")
	s.Press("1")
	s.Has("This does not work in an archive")
	if ran != nil {
		t.Errorf("ran %q", ran)
	}
	// The same key acts outside the archive.
	s.Press("u", "1")
	if len(ran) != 1 {
		t.Errorf("outside the archive ran %q", ran)
	}
}

func TestSnippetKeysInABrokenCollection(t *testing.T) {
	s, _ := startKeys(t, "version: [\n")
	s.Has("-rf")
}

func TestSnippetKeyInTheForm(t *testing.T) {
	s, args := startKeys(t, `version: 1
snippets:
  - name: Old
    command: echo old
    keys: {qfiles: "1", other: x}
  - name: Taken
    command: echo taken
    keys: {qfiles: "2"}
`)
	save := func(name, key string) {
		s.Press("!")
		s.Type("echo new")
		s.Press("ctrl+s")
		s.Type(name)
		for range 6 {
			s.Press("tab")
		}
		s.Type(key)
		s.Press("ctrl+s")
	}
	save("Old", "2")
	s.Has("Not saved", "The key 2 belongs to the snippet Taken.")
	s.Press("esc")
	s.Has("The key that uses the snippet", "2_")
	if got := stored(t, s); got[0].Command != "echo old" {
		t.Errorf("stored %+v", got)
	}
	s.Press("esc")

	// Its own key is no collision, and the key of another tool stays.
	save("Old", "1")
	s.Press("y")
	s.Has("Saved the snippet Old.")
	want := snippets.Snippet{Name: "Old", Command: "echo new", Keys: map[string]string{"qfiles": "1", "other": "x"}}
	if got := stored(t, s)[0]; got.Command != want.Command || got.Keys["qfiles"] != "1" || got.Keys["other"] != "x" || len(got.Tags) != 0 {
		t.Errorf("stored %+v, want %+v", got, want)
	}

	// A new key acts at once.
	save("Fresh", "3")
	s.Press("3")
	if len(args()) < 3 || args()[2] != "echo new" {
		t.Errorf("ran %q", args())
	}
}
