package tui

import "syscall"

// hangup is what Go makes of a closed window, a logout and a shutdown. Windows ends the process after a few seconds.
const hangup = syscall.SIGTERM
