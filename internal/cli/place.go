package cli

import (
	"cmp"
	"fmt"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// parsePlace reads the argument of qfiles. A local path becomes absolute and an empty argument is the current
// folder.
func parsePlace(arg string) (host, path string, err error) {
	l, err := fsys.ParseLocation(cmp.Or(arg, "."))
	if err != nil {
		return "", "", err
	}
	if l.Local() {
		l.Path, err = filepath.Abs(l.Path)
	}
	return l.Host, l.Path, err
}

// needsTerminal also answers a mistyped command, which reads as a path.
func needsTerminal(arg string) error {
	failure, err := cli.NewFailure(output.CodeUsage, fmt.Sprintf("%q is no command, and a place opens only in a terminal", arg),
		"Start qfiles in a terminal, or see qfiles --help for the commands.", true)
	if err != nil {
		return err
	}
	return failure
}
