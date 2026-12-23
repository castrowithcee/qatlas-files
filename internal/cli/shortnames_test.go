package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// shortNameProgram is a program at version running that was started under its short name qsn.
func shortNameProgram(t *testing.T, running string) (bin string) {
	t.Helper()
	testwait.NotOnWindows(t, "qfiles makes no short names there")
	bin, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "qfiles"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("qfiles", filepath.Join(bin, "qsn")); err != nil {
		t.Fatal(err)
	}
	oldHost, oldVersion := selfUpdateHost, version
	selfUpdateHost.executable = func() (string, error) { return filepath.Join(bin, "qsn"), nil }
	selfUpdateHost.keys = func() []ssh.PublicKey { return nil }
	version = running
	t.Cleanup(func() { selfUpdateHost, version = oldHost, oldVersion })
	t.Setenv(store.DirEnv, t.TempDir())
	return bin
}

func TestMigrateMakesTheShortNamesAndNamesTakenOnes(t *testing.T) {
	bin := shortNameProgram(t, "v0.2.0")
	if err := os.WriteFile(filepath.Join(bin, "qsnip"), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := run(t, "update", "migrate", "v0.1.0")
	if code != 0 || !strings.Contains(errOut, filepath.Join(bin, "qsnip")+" stays as it is") {
		t.Errorf("code %d, %q", code, errOut)
	}
	// Called through the link, the update replaces the program.
	updater, err := newUpdateClient()
	if err != nil || updater.Executable != filepath.Join(bin, "qfiles") {
		t.Errorf("the update replaces %q, %v", updater.Executable, err)
	}
}

func TestLinksWritesNothingElse(t *testing.T) {
	bin := shortNameProgram(t, "v0.2.0")
	data := filepath.Join(t.TempDir(), "data")
	t.Setenv(store.DirEnv, data)
	if code, out, errOut := run(t, "update", "links"); code != 0 || out+errOut != "" {
		t.Fatalf("code %d, %q, %q", code, out, errOut)
	}
	if got, err := os.Readlink(filepath.Join(bin, "qsnip")); err != nil || got != "qfiles" {
		t.Errorf("qsnip leads to %q, %v", got, err)
	}
	if _, err := os.Lstat(data); err == nil {
		t.Error("it wrote into the data folder")
	}
}

func TestABuildFromSourceMakesNoShortNames(t *testing.T) {
	bin := shortNameProgram(t, "dev")
	if code, _, errOut := run(t, "update", "migrate"); code != 0 {
		t.Fatalf("code %d, %q", code, errOut)
	}
	if _, err := os.Lstat(filepath.Join(bin, "qsnip")); err == nil {
		t.Error("qsnip was made")
	}
}
