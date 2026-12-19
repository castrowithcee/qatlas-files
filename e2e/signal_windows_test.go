package e2e

import "syscall"

// endings are the ways in which a program ends from outside. Windows has only the one that asks nobody.
var endings = map[string]syscall.Signal{"kill": syscall.SIGKILL}

func (p *terminal) signal(syscall.Signal) error { return p.term.Kill() }
