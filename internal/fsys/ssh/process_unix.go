//go:build unix

package ssh

import "syscall"

// notYet is why this system has no remote hosts, nil where it has.
var notYet error

// ownSession keeps a program away from the terminal of qfiles.
func ownSession() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }

// signalGroup reaches a program from ownSession with everything it started.
func signalGroup(pid int, s syscall.Signal) { _ = syscall.Kill(-pid, s) }
