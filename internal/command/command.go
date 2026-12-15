// Package command runs a command line on a host for the entries someone selected.
package command

import (
	"context"
	"errors"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Placeholder stands in a command line for the selected entries.
const Placeholder = "{}"

var (
	// ErrEmpty means that the line holds no command.
	ErrEmpty = errors.New("no command")
	// ErrQuoted means that the placeholder stands in quotes, where the shell would not keep the entries apart.
	ErrQuoted = errors.New("{} stands in quotes")
)

// Script turns a typed line into a script for sh, which takes the entries as its arguments. So no entry ever becomes
// a part of the script, whatever its name holds. A backslash before the placeholder keeps it as it is.
func Script(line string) (string, error) {
	if strings.TrimSpace(line) == "" {
		return "", ErrEmpty
	}
	var out strings.Builder
	var quote byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\\' && quote != '\'' && i+1 < len(line):
			out.WriteByte(c)
			i++
			out.WriteByte(line[i])
			continue
		case quote == 0 && (c == '\'' || c == '"' || c == '`'):
			quote = c
		case c == quote:
			quote = 0
		case strings.HasPrefix(line[i:], Placeholder):
			if quote != 0 {
				return "", ErrQuoted
			}
			out.WriteString(`"$@"`)
			i += len(Placeholder) - 1
			continue
		}
		out.WriteByte(c)
	}
	return out.String(), nil
}

// Run runs script, which Script made, in dir with the absolute paths and returns its exit code. The output goes to out
// while the command runs. It ends with ctx.
func Run(ctx context.Context, files fsys.FS, dir, script string, paths []string, out *Output) (int, error) {
	defer out.end()
	return files.Run(ctx, fsys.Command{Args: append([]string{"sh", "-c", script, "sh"}, paths...), Dir: dir, Stdout: out, Stderr: out})
}
