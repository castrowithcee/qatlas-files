package ssh

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// Program returns the program at path on the host, which the login shell of the user starts in the home directory. It
// runs over the connection of the host.
func (h *Host) Program(ctx context.Context, path string) (*local.Terminal, error) {
	line, err := programCommand(path)
	if err != nil {
		return nil, err
	}
	if h.pool.ownLogins {
		return nil, fsys.NotOnWindows(fsys.OpRun, path)
	}
	args, err := h.session(ctx, []string{"-t"}, line)
	if err != nil {
		return nil, err
	}
	return local.NewTerminal(args, ""), nil
}

// programCommand gives the program the environment of a login. A shell that may not take both options is left out.
func programCommand(path string) (string, error) {
	if !strings.HasPrefix(path, "/") || strings.ContainsRune(path, 0) {
		return "", fmt.Errorf("%w: program %q", fsys.ErrInvalid, path)
	}
	start := "exec " + quote(path)
	return shellLine("cd; case ${SHELL##*/} in sh | bash | dash | ash | ksh | zsh | fish) exec \"$SHELL\" -l -c " + quote(start) + " ;; esac; " + start), nil
}
