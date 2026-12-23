package hostinstall

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// binFolder has qfiles and two other programs, with one more beside the folder.
func binFolder(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bin/qfiles", "bin/qother", "bin/other-tool", "qother"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return bin
}

// leadsTo checks that name is a link to want, or where want is empty still the file with content.
func leadsTo(t *testing.T, name, want, content string) {
	t.Helper()
	if want == "" {
		if got, err := os.ReadFile(name); err != nil || string(got) != content {
			t.Errorf("the file is %q, %v", got, err)
		}
	} else if got, err := os.Readlink(name); err != nil || got != want {
		t.Errorf("%s leads to %q, %v", name, got, err)
	}
}

func TestLinkShortNames(t *testing.T) {
	testwait.NotOnWindows(t, "the short names are hard links there, see TestHardName")
	for _, c := range []struct {
		name string
		// was is what has the name qsn before: a link to this, or a file with this content.
		link, file string
		taken      bool
		// want is where qsn leads afterwards, or empty where the file stays.
		want string
	}{
		{name: "missing", want: "qfiles"},
		{name: "own link", link: "qfiles", want: "qfiles"},
		{name: "leads nowhere", link: "gone", want: "qfiles"},
		{name: "another tool of the series", link: "qother", want: "qother"},
		{name: "a file", file: "mine", taken: true},
		{name: "a link to another program", link: "other-tool", taken: true, want: "other-tool"},
		{name: "a link to a series name elsewhere", link: "../qother", taken: true, want: "../qother"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := binFolder(t)
			qsn := filepath.Join(bin, "qsn")
			var err error
			if c.link != "" {
				err = os.Symlink(c.link, qsn)
			} else if c.file != "" {
				err = os.WriteFile(qsn, []byte(c.file), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			if c.taken {
				want = []string{qsn}
			}
			if got := LinkShortNames(t.Context(), local.New(), filepath.Join(bin, "qfiles")); !slices.Equal(got, want) {
				t.Errorf("taken %q, want %q", got, want)
			}
			leadsTo(t, qsn, c.want, c.file)
			if got, err := os.Readlink(filepath.Join(bin, "qsnip")); err != nil || got != "qfiles" {
				t.Errorf("qsnip leads to %q, %v", got, err)
			}
			if left, _ := filepath.Glob(filepath.Join(bin, ".*")); len(left) != 0 {
				t.Errorf("left %q", left)
			}
		})
	}
}

func TestLinkShortNamesWithoutTheRightToWrite(t *testing.T) {
	testwait.NotOnWindows(t, "the short names are hard links there, see TestHardName")
	if os.Geteuid() == 0 {
		t.Skip("root writes everywhere")
	}
	dir := t.TempDir()
	program := filepath.Join(dir, "qfiles")
	if err := os.WriteFile(program, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("gone", filepath.Join(dir, "qsn")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if got := LinkShortNames(t.Context(), local.New(), program); got != nil {
		t.Errorf("taken %q", got)
	}
	if got, err := os.Readlink(filepath.Join(dir, "qsn")); err != nil || got != "gone" {
		t.Errorf("qsn leads to %q, %v", got, err)
	}
}
