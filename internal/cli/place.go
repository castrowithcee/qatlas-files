package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/output"
)

// parsePlace reads the argument of qfiles as scp does: a colon before the first slash ends the name of a host. A
// local path becomes absolute and an empty argument is the current folder.
func parsePlace(arg string) (host, path string, err error) {
	if name, rest, ok := splitHost(arg); ok {
		// ssh would read such a name as an option.
		if name == "" || strings.HasPrefix(name, "-") {
			return "", "", fmt.Errorf("%q names no host; write a local path with a colon as ./%s", arg, arg)
		}
		return name, rest, nil
	}
	path, err = filepath.Abs(arg)
	return "", path, err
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

func splitHost(arg string) (host, path string, ok bool) {
	// An IPv6 address holds colons itself and stands in brackets.
	if strings.HasPrefix(arg, "[") {
		if host, path, ok = strings.Cut(arg[1:], "]:"); ok && !strings.Contains(host, "/") {
			return host, path, true
		}
	}
	host, path, ok = strings.Cut(arg, ":")
	return host, path, ok && !strings.Contains(host, "/")
}
