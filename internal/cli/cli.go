// Package cli defines the command surface of the qfiles binary. Commands stay thin adapters: they parse
// options, call a domain package and leave errors and exit codes to the kit. There are no file commands.
package cli

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"

	"github.com/castrowithcee/qatlas-files/internal/helptopics"
)

// version is overridden at build time with
// -ldflags "-X github.com/castrowithcee/qatlas-files/internal/cli.version=<v>".
var version = "dev"

// Run executes the command line against the given streams and returns the process exit code. It never
// terminates the process, so callers and tests share the same path.
func Run(args []string, stdout, stderr io.Writer) int {
	root := &cobra.Command{
		Use:   "qfiles",
		Short: "Manage files on this machine and on remote hosts in the terminal",
		RunE:  func(c *cobra.Command, _ []string) error { return c.Help() },
	}
	program, err := cobracli.New(root, cobracli.Options{Version: version, Topics: helptopics.All()})
	if err != nil {
		_, _ = io.WriteString(stderr, "qfiles: "+err.Error()+"\n")
		return 1
	}
	root.AddCommand(newVersionCommand(program), newUpdateCommand(program), newManpageCommand(program))
	return program.Execute(args, stdout, stderr)
}
