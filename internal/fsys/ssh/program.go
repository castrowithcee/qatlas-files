package ssh

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Program returns the program at path on the host, which the login shell of the user starts in the home directory.
func (h *Host) Program(ctx context.Context, path string) (Terminal, error) {
	line, err := programCommand(path)
	if err != nil {
		return nil, err
	}
	return h.terminal(ctx, line)
}

// programCommand gives the program the environment of a login. A shell that may not take both options is left out.
func programCommand(path string) (string, error) {
	if !strings.HasPrefix(path, "/") || strings.ContainsRune(path, 0) {
		return "", fmt.Errorf("%w: program %q", fsys.ErrInvalid, path)
	}
	start := "exec " + quote(path)
	return shellLine("cd; case ${SHELL##*/} in sh | bash | dash | ash | ksh | zsh | fish) exec \"$SHELL\" -l -c " + quote(start) + " ;; esac; " + start), nil
}
