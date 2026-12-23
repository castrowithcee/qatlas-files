// Package cli defines the command surface of the qfiles binary. Commands stay thin adapters: they parse
// options, call a domain package and leave errors and exit codes to the kit. There are no file commands.
package cli

import (
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"

	"github.com/castrowithcee/qatlas-files/internal/helptopics"
)

// version is overridden at build time with
// -ldflags "-X github.com/castrowithcee/qatlas-files/internal/cli.version=<v>".
var version = "dev"

// Version is the release this program is, or "dev".
func Version() string { return version }

// Open opens the terminal interface at path on host; an empty host is this machine.
type Open func(host, path string) error

// Run executes the command line against the given streams and returns the process exit code. It never
// terminates the process, so callers and tests share the same path. open is nil without a terminal. It is a
// parameter because the command line and the terminal interface never import each other; so is pick, which is nil
// without a terminal as well.
func Run(args []string, stdout, stderr io.Writer, open Open, pick Pick) int {
	root := &cobra.Command{
		Use:   "qfiles [path | host:path]",
		Short: "Manage files on this machine and on remote hosts in the terminal",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if open == nil && len(args) == 0 {
				return c.Help()
			}
			host, path, err := parsePlace(strings.Join(args, ""))
			if err != nil {
				return cobracli.Syntax(err)
			}
			if open == nil {
				return needsTerminal(args[0])
			}
			cleanUp()
			return open(host, path)
		},
	}
	program, err := cobracli.New(root, cobracli.Options{Version: version, Topics: helptopics.All()})
	if err != nil {
		_, _ = io.WriteString(stderr, "qfiles: "+err.Error()+"\n")
		return 1
	}
	// The exit code of a snippet may be one the kit reserves for itself, so it does not travel as an error.
	code := 0
	root.AddCommand(newVersionCommand(program), newUpdateCommand(program), newManpageCommand(program), newShellInitCommand(),
		newSnipCommand(pick, &code))
	if failed := program.Execute(args, stdout, stderr); failed != 0 {
		return failed
	}
	return code
}
