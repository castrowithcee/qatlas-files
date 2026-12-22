// Package command runs a command line on a host for the entries someone selected.
package command

import (
	"context"
	"errors"
	"strings"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// ErrEmpty means that the line holds no command.
var ErrEmpty = errors.New("no command")

// Script turns a typed line into a script for sh, which takes the entries as its arguments, so no entry ever becomes a
// part of the script. The placeholders are those of the snippets of the kit, but a typed line asks for no values:
// {{name}} stays as it is, or a line such as docker's '{{Names}}' would be refused.
func Script(line string) (string, error) {
	if strings.TrimSpace(line) == "" {
		return "", ErrEmpty
	}
	// A NUL between two braces hides {{name}} from the kit and no typed line holds one.
	for strings.Contains(line, "{{") {
		line = strings.ReplaceAll(line, "{{", "{\x00{")
	}
	script, _, err := snippets.Script(line, snippets.Values{})
	return strings.ReplaceAll(script, "\x00", ""), err
}

// Run runs script, which Script or a snippet made, in dir with args, such as the absolute paths of the entries, and
// returns its exit code. The output goes to out while the command runs. It ends with ctx.
func Run(ctx context.Context, files fsys.FS, dir, script string, args []string, out *Output) (int, error) {
	defer out.End()
	return files.Run(ctx, fsys.Command{Args: append([]string{"sh", "-c", script, "sh"}, args...), Dir: dir, Stdout: out, Stderr: out})
}
