package cli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"
)

// TestShortNamesInTheShells starts them by name. The arguments must arrive as typed: a script instead of a program
// would let cmd.exe read them a second time.
func TestShortNamesInTheShells(t *testing.T) {
	signer := releasetest.NewSigner(t)
	p := install(t, "v0.1.0", signer, signer)
	try := func(shell, name string, cmd *exec.Cmd) {
		if err := os.WriteFile(p.log, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		cmd.Dir = t.TempDir()
		code, said := p.end(cmd)
		log, err := os.ReadFile(p.log)
		if code != 2 || !strings.Contains(said, "qfiles snip needs a terminal") || err != nil || string(log) != "snip a&b ^c d\n" {
			t.Errorf("%s in %s: code %d, %q, arguments %q, %v", name, shell, code, said, log, err)
		}
	}
	for _, name := range []string{"qsn", "qsnip", "QSN", "qsn.exe"} {
		cmd := exec.Command("cmd.exe")
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: `cmd.exe /d /s /c "` + name + ` "a&b ^c" d"`}
		try("cmd", name, cmd)
	}
	for _, shell := range powerShells(t) {
		for _, name := range []string{"qsn", "qsnip"} {
			try(shell, name, exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", name+" 'a&b ^c' d; exit $LASTEXITCODE"))
		}
	}
}

// powerShells are Windows PowerShell and, where there is one, PowerShell 7, which is no part of Windows.
func powerShells(t *testing.T) []string {
	t.Helper()
	first, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Fatal(err)
	}
	if newer, err := exec.LookPath("pwsh.exe"); err == nil {
		return []string{first, newer}
	}
	return []string{first}
}

// TestStartRemovesOlderPrograms is the end of an update from the interface, which moves the running program aside.
func TestStartRemovesOlderPrograms(t *testing.T) {
	bin := shortNameProgram(t, "v0.2.0")
	at := func(name string) string { return filepath.Join(bin, name) }
	names := []string{"qfiles.exe.old", "qfiles.exe.old-qsn-1", "qfiles.exe.older", "qsn.exe.old"}
	for _, name := range names {
		if err := os.WriteFile(at(name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	if code := Run([]string{bin}, &out, &errOut, func(string, string) error { return nil }, nil); code != 0 {
		t.Fatalf("code %d, %q", code, errOut.String())
	}
	var left []string
	for _, name := range names {
		if _, err := os.Stat(at(name)); err == nil {
			left = append(left, name)
		}
	}
	if want := names[2:]; !slices.Equal(left, want) {
		t.Errorf("left %q, want %q", left, want)
	}
}
