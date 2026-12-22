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

// Typed turns a typed line into the call that runs it on the entries, which it never makes a part of the line. A host
// that runs Windows takes the line for PowerShell, any other for sh. The placeholders are those of the snippets of the
// kit, but a typed line asks for no values: {{name}} stays as it is, or a line such as docker's '{{Names}}' would be
// refused.
func Typed(windows bool, line string, entries []string) ([]string, error) {
	if strings.TrimSpace(line) == "" {
		return nil, ErrEmpty
	}
	// A NUL between two braces hides {{name}} from the kit and no typed line holds one.
	for strings.Contains(line, "{{") {
		line = strings.ReplaceAll(line, "{{", "{\x00{")
	}
	if !windows {
		script, _, err := snippets.Script(line, snippets.Values{})
		if err != nil {
			return nil, err
		}
		return Sh(strings.ReplaceAll(script, "\x00", ""), entries), nil
	}
	var native []string
	// Entries the line does not ask for could only stand in its way.
	if _, asks, _ := snippets.PlaceholdersFor(snippets.ShellPowerShell, line); asks {
		for _, e := range entries {
			native = append(native, fsys.Native("", e))
		}
	}
	// On a line of its own, so that an error of PowerShell shows nothing else.
	args, env, err := snippets.PowerShell("\n"+line, snippets.Values{List: native})
	if err != nil {
		return nil, err
	}
	return PowerShell(args, env)
}

// Sh is the call of a script for sh with its arguments, as snippets.Script makes them.
func Sh(script string, args []string) []string {
	return append([]string{"sh", "-c", script, "sh"}, args...)
}

// Run runs call, which this package made, in dir and returns its exit code. The output goes to out while the command
// runs. It ends with ctx.
func Run(ctx context.Context, files fsys.FS, dir string, call []string, out *Output) (int, error) {
	defer out.End()
	return files.Run(ctx, fsys.Command{Args: call, Dir: dir, Stdout: out, Stderr: out})
}
