//go:build unix

package e2e

import "syscall"

// endings are the ways in which a program ends from outside.
var endings = map[string]syscall.Signal{"kill": syscall.SIGKILL, "hangup": syscall.SIGHUP, "term": syscall.SIGTERM}

func (p *terminal) signal(s syscall.Signal) error { return syscall.Kill(p.term.Pid(), s) }
