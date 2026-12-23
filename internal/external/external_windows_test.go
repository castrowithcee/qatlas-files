package external

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-kit/exteditor"
)

func unset(string) string { return "" }

// Nothing here starts a program.
func TestNotepadIsTheDefault(t *testing.T) {
	e, err := Resolve("", unset)
	must(t, err)
	if !filepath.IsAbs(e.Path) || !strings.EqualFold(filepath.Base(e.Path), "notepad.exe") || InTerminal(e) {
		t.Errorf("got %+v, in the terminal %t", e, InTerminal(e))
	}
}

func TestResolve(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my programs")
	must(t, os.Mkdir(dir, 0o700))
	for _, name := range []string{"tool.exe", "script.cmd", "other.bat"} {
		must(t, os.WriteFile(filepath.Join(dir, name), nil, 0o600))
	}
	t.Setenv("PATH", dir)
	tool := filepath.Join(dir, "tool.exe")
	for _, command := range []string{"tool -a  b", `"` + tool + `" -a b`} {
		if e, err := Resolve(command, unset); err != nil || !strings.EqualFold(e.Path, tool) || strings.Join(e.Args, "|") != "-a|b" {
			t.Errorf("%s: got %+v, %v", command, e, err)
		}
	}
	for _, command := range []string{"script", "script.cmd", "other", `"` + filepath.Join(dir, "other.bat") + `"`} {
		if _, err := Resolve(command, unset); !errors.Is(err, ErrScript) {
			t.Errorf("%s: got %v", command, err)
		}
	}
	if _, err := Resolve("no-such-program", unset); !errors.Is(err, exteditor.ErrNoEditor) {
		t.Errorf("got %v", err)
	}
}

// The launcher of the test stands in for the system, so that nothing opens even where the refusal fails.
func TestOpenRefusesWhatWouldRun(t *testing.T) {
	var launched []string
	c := &Copies{Launch: func(path string) error { launched = append(launched, filepath.Base(path)); return nil }}
	defer c.Close()
	r, err := c.Room(false)
	must(t, err)
	for _, name := range []string{"a.exe", "a.BAT", "a.cmd", "a.ps1", "a.vbs", "a.js", "a.lnk", "a.msi", "a.reg", "a.hta", "a.scr", "a.com", "a & b.exe. "} {
		if err := r.Open(filepath.Join(r.Dir, name)); !errors.Is(err, ErrRuns) {
			t.Errorf("%q: got %v", name, err)
		}
	}
	for _, name := range []string{"a.txt", "a.png", "a b & 100% [1] ü.md", "README"} {
		if err := r.Open(filepath.Join(r.Dir, name)); err != nil {
			t.Errorf("%q: got %v", name, err)
		}
	}
	if len(launched) != 4 {
		t.Errorf("launched %q", launched)
	}
}

func TestCopyLetsOnlyTheUserIn(t *testing.T) {
	c := &Copies{}
	defer c.Close()
	r, _ := room(t, c)
	sd, err := windows.GetNamedSecurityInfo(r.Dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	must(t, err)
	if got := sd.String(); !strings.HasPrefix(got, "D:P") || strings.Count(got, "(") != 2 {
		t.Errorf("the access list is %s", got)
	}
	// A name with a colon would be a stream of another file.
	if _, err := r.Put("/srv/a:b", nil); err == nil {
		t.Error("a:b is taken")
	}
}

func TestCopyThatAProgramHolds(t *testing.T) {
	c := &Copies{}
	r, file := room(t, c)
	held, err := os.Open(file)
	must(t, err)
	if err := r.Close(); err == nil {
		t.Error("it says nothing of what stays")
	}
	must(t, held.Close())
	c.Close()
	if _, err := os.Stat(r.Dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("%s is still there: %v", r.Dir, err)
	}
}
