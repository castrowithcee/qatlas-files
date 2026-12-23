//go:build !windows

package cli

import "github.com/castrowithcee/qatlas-files/internal/fsys/local"

// snipTerminal is the confirmed line of a snippet at the terminal, in the present folder.
func snipTerminal(line string) (*local.Terminal, error) { return local.Line(line) }
