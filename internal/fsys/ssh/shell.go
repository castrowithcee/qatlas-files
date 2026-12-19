package ssh

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Shell returns the login shell of the user in dir on the host.
func (h *Host) Shell(ctx context.Context, dir string) (Terminal, error) {
	line, err := shellCommand(dir)
	if err != nil {
		return nil, err
	}
	return h.terminal(ctx, line)
}

// shellCommand is the line for the host, whatever shell the user has there.
func shellCommand(dir string) (string, error) {
	if !strings.HasPrefix(dir, "/") || strings.ContainsRune(dir, 0) {
		return "", fmt.Errorf("%w: directory %q", fsys.ErrInvalid, dir)
	}
	return `exec /bin/sh -c 'eval "$(printf %b "$1")"' sh '` + encode("cd "+quote(dir)+` && exec "${SHELL:-/bin/sh}" -l`) + "'", nil
}
