package formats

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/history"
	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// TestEveryFormatHasItsRow fails for a new format and for a new version of a format until Known says from which release
// it can be read.
func TestEveryFormatHasItsRow(t *testing.T) {
	for format, version := range current() {
		if !slices.ContainsFunc(Known, func(r Row) bool { return r.Format == format && r.Version == version }) {
			t.Errorf("%s has version %d and no row in Known: say from which release it is readable", format, version)
		}
	}
	for _, r := range Known {
		if _, ok := current()[r.Format]; !ok {
			t.Errorf("Known has a row for %s, which qfiles does not write", r.Format)
		}
	}
}

var releaseName = regexp.MustCompile(`^v\d+\.\d+\.\d+(-rc\.\d+)?$`)

func TestKnownIsConsistent(t *testing.T) {
	last := map[string]Row{}
	for _, r := range Known {
		if !releaseName.MatchString(r.From) || release.Compare(r.From, "v0.1.0-rc.1") < 0 {
			t.Errorf("%s version %d: %q is no release of qfiles", r.Format, r.Version, r.From)
		}
		if r.Holds == "" || r.Older != Stays && r.Older != Lost {
			t.Errorf("%s version %d lacks what it holds or what an older release does", r.Format, r.Version)
		}
		if before, ok := last[r.Format]; ok && (r.Version <= before.Version || release.Compare(r.From, before.From) < 0) {
			t.Errorf("%s: version %d must come after version %d and not be readable earlier", r.Format, r.Version, before.Version)
		}
		last[r.Format] = r
	}
}

// formatHint finds what a package declares as its own format: a numbered constant or a folder of migrations.
var formatHint = regexp.MustCompile(`(?m)^\s*(const\s+)?(schema|format)\s*=\s*\d+`)

// TestNoUnlistedFormat looks for a stored format that Known and current do not know of yet.
func TestNoUnlistedFormat(t *testing.T) {
	declared := map[string]bool{"internal/vault/entry.go": true, "internal/recovery/recovery.go": true}
	migrations := map[string]bool{"internal/history/migrations": true}
	err := fs.WalkDir(os.DirFS("../.."), "internal", func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && d.Name() == "migrations" && !migrations[path]:
			t.Errorf("%s is a folder of migrations: its format needs a row in Known and a place in current()", path)
		case !d.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go"):
			data, err := os.ReadFile(filepath.Join("../..", path))
			switch hint := err == nil && formatHint.Match(data); {
			case hint && declared[path]:
				delete(declared, path)
			case hint:
				t.Errorf("%s declares a format version: give it a row in Known and a place in current()", path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path := range declared {
		t.Errorf("%s no longer declares a format version, or the search does not find it", path)
	}
}

var rows = []Row{
	{Format: "a", Version: 1, Holds: "a one", From: "v0.1.0", Older: Stays},
	{Format: "a", Version: 2, Holds: "a two", From: "v0.2.0", Older: Lost},
	{Format: "b", Version: 1, Holds: "b one", From: "v0.2.0-rc.1", Older: Stays},
}

func TestCheck(t *testing.T) {
	cases := []struct {
		name, target string
		have         map[string]int
		stays, lost  []string
	}{
		{"every version is readable", "v0.2.0", map[string]int{"a": 2, "b": 1}, nil, nil},
		{"data of a format the release does not know stays", "v0.1.0", map[string]int{"b": 1}, []string{"b one"}, nil},
		{"a release candidate before the release", "v0.2.0-rc.1", map[string]int{"a": 2, "b": 1}, nil, []string{"a two"}},
		{"data that is not there does not count", "v0.1.0", map[string]int{}, nil, nil},
		{"data of an old version needs only the first release that reads it", "v0.1.0", map[string]int{"a": 1}, nil, nil},
		{"data of a version a later release reads is lost to an earlier one", "v0.1.9", map[string]int{"a": 2}, nil, []string{"a two"}},
		{"data newer than every row needs the newest", "v0.1.9", map[string]int{"a": 9}, nil, []string{"a two"}},
		{"stays and lost together", "v0.1.0", map[string]int{"a": 2, "b": 1}, []string{"b one"}, []string{"a two"}},
		{"a release before every row", "v0.0.9", map[string]int{"a": 1}, []string{"a one"}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := check(rows, c.have, c.target)
			if !slices.Equal(holds(got.Stays), c.stays) || !slices.Equal(holds(got.Lost), c.lost) {
				t.Errorf("stays %v, lost %v, want %v and %v", holds(got.Stays), holds(got.Lost), c.stays, c.lost)
			}
		})
	}
}

func holds(findings []Finding) []string {
	var out []string
	for _, f := range findings {
		out = append(out, f.Holds)
	}
	return out
}

func writeFile(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestCheckReadsTheStoredState checks the data on the disk, not the formats of this qfiles: a release candidate that
// came before the pinned tabs, the accounts and the new history reads none of them.
func TestCheckReadsTheStoredState(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "config.yaml", "version: 2\n")
	writeFile(t, dir, "tabs.yaml", "version: 1\ntabs: []\n")
	writeFile(t, dir, "local/accounts.yaml", "# no version means 1\n")
	writeFile(t, dir, "snippets.yaml", "version: 1\n")
	h, err := history.Open(store.LocalDir(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Close(); err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"v0.1.0-rc.2": {"the pinned tabs", "the Git accounts", "the history of visited places", "the tokens of Git accounts in the vault", "the snippets"},
		"v0.1.0-rc.3": {"the snippets"},
		"v0.1.0-rc.4": nil,
		"v0.1.0":      nil,
	}
	for target, names := range want {
		got, err := Check(dir, target)
		if err != nil || len(got.Lost) != 0 || !sameNames(holds(got.Stays), names) {
			t.Errorf("%s: stays %v, lost %v, %v, want %v", target, holds(got.Stays), holds(got.Lost), err, names)
		}
	}
}

func sameNames(a, b []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}

func TestCheckOfNothingStored(t *testing.T) {
	for _, dir := range []string{t.TempDir(), filepath.Join(t.TempDir(), "missing")} {
		if got, err := Check(dir, "v0.1.0-rc.1"); err != nil || len(got.Stays)+len(got.Lost) != 0 {
			t.Errorf("%s: %+v, %v", dir, got, err)
		}
	}
}
