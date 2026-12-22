package store

import (
	"os"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/snippets"
)

// SnippetsName is the file of the stored commands.
const SnippetsName = "snippets.yaml"

// Snippets returns the collection of stored commands, which every tool of the series that offers snippets shares. It
// reads and creates nothing. A collection that is damaged or newer than this qfiles knows fails on Load with the reason
// and is never written.
func Snippets() (*snippets.File, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	return snippets.New(snippetsIn(dir))
}

// Snippets returns the collection for the folder of s, which is that of Snippets for the folder of qfiles.
func (s *Store) Snippets() (*snippets.File, error) { return snippets.New(snippetsIn(s.dir)) }

// SnippetDraft returns a private collection of its own for what a form saves before it goes into the shared one, and
// drop, which removes it.
func (s *Store) SnippetDraft() (draft *snippets.File, drop func(), err error) {
	dir, err := os.MkdirTemp(s.Local(), "snippet-*")
	if err != nil {
		return nil, nil, err
	}
	drop = func() { _ = os.RemoveAll(dir) }
	draft, err = snippets.New(filepath.Join(dir, SnippetsName))
	if err != nil {
		drop()
	}
	return draft, drop, err
}

// Forget empties a draft, so that the form can save into it once more.
func (s *Store) Forget(draft *snippets.File) error { return os.Remove(draft.Path()) }

// snippetsIn is the place of the collection for the folder dir: beside the usual folder, ~/.qatlas, and inside one that
// DirEnv or a test chose, so that neither ever touches the real collection.
func snippetsIn(dir string) string {
	if home, err := os.UserHomeDir(); err == nil && os.Getenv(DirEnv) == "" && dir == filepath.Join(home, ".qatlas", "files") {
		dir = filepath.Dir(dir)
	}
	return filepath.Join(dir, SnippetsName)
}

// StoredSnippets returns the version of the format of the collection for the folder dir, as Stored does.
func StoredSnippets(dir string) (int, bool) {
	data, err := os.ReadFile(snippetsIn(dir))
	if err != nil {
		return 0, false
	}
	return versionOf(data)
}
