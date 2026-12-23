package cli

import (
	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// snipTerminal is the confirmed line of a snippet at the terminal, in the present folder.
func snipTerminal(line string) (*local.Terminal, error) {
	call, err := command.PowerShellLine(line)
	if err != nil {
		return nil, err
	}
	return local.Call(call)
}
