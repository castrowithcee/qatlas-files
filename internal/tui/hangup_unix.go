//go:build unix

package tui

import "syscall"

// hangup says that the terminal is gone. Unlike SIGTERM nothing else takes it, so without a handler the process would
// end at once.
const hangup = syscall.SIGHUP
