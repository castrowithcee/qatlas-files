//go:build unix

package ssh

import (
	"errors"
	"os/exec"
	"syscall"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// onlyOurs is for Windows. Here the mode of a file says it.
func onlyOurs(*testing.T, string) {}

// running reports whether a process is still there.
func running(pid int) bool { return !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }

// endAll ends a command of the counterpart with everything it started.
func endAll(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

// shellFiles are the files of this device as the shell of the counterpart sees them.
func shellFiles(dir string) (fsys.FS, string) { return local.New(), dir }
