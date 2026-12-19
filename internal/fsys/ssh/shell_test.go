//go:build unix

package ssh

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestShellInEveryShell gives the line for the host to every shell of this device.
func TestShellInEveryShell(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "it's a \\x `folder` $HOME")
	fake := filepath.Join(root, "login-shell")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fake, []byte("#!/bin/sh\npwd; echo \"$@\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	line, err := shellCommand(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, shell := range []string{"sh", "bash", "dash", "zsh", "fish", "ksh", "tcsh", "csh"} {
		path, err := exec.LookPath(shell)
		if err != nil {
			continue
		}
		cmd := exec.Command(path, "-c", line)
		cmd.Env = append(os.Environ(), "SHELL="+fake)
		if out, err := cmd.Output(); err != nil || string(out) != dir+"\n-l\n" {
			t.Errorf("%s: %q, %v", shell, out, err)
		}
	}
	for _, wrong := range []string{"", "relative", "/a\x00b"} {
		if _, err := shellCommand(wrong); err == nil {
			t.Errorf("%q is accepted", wrong)
		}
	}
}
