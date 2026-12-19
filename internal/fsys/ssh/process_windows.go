package ssh

import (
	"syscall"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// notYet is why this system has no remote hosts.
var notYet = fsys.ErrNotOnWindows

// No ssh starts here, so these two only have to exist.
func ownSession() *syscall.SysProcAttr { return nil }
func signalGroup(int, syscall.Signal)  {}
