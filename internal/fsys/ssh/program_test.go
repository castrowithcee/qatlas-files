package ssh

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// TestProgramInEveryShell starts a program with every shell of this device as the login shell.
func TestProgramInEveryShell(t *testing.T) {
	testwait.NotOnWindows(t, "the line is for the shells of other hosts")
	home := t.TempDir()
	program := filepath.Join(home, "it's a \\x $HOME")
	if err := os.WriteFile(program, []byte("#!/bin/sh\necho \"started in $(pwd -P) with $#\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	line, err := programCommand(program)
	if err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatal(err)
	}
	for _, shell := range []string{"sh", "bash", "dash", "zsh", "fish", "ksh", "tcsh", "csh"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, "-c", line)
		cmd.Env = append(os.Environ(), "SHELL="+path, "HOME="+home)
		if out, err := cmd.Output(); err != nil || string(out) != "started in "+real+" with 0\n" {
			t.Errorf("%s: %q, %v", shell, out, err)
		}
	}
	for _, wrong := range []string{"", "relative", "/a\x00b"} {
		if _, err := programCommand(wrong); err == nil {
			t.Errorf("%q is accepted", wrong)
		}
	}
}
