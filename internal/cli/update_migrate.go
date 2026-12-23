package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"
	"github.com/castrowithcee/qatlas-kit/selfupdate"
	"github.com/castrowithcee/qatlas-kit/transition"

	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/transitions"
)

// newLinksCommand is the step after an installation. It stays apart from migrate, which writes into the home folder: an
// installation for every user may run as root with the home folder of the user.
func newLinksCommand() *cobra.Command {
	return &cobra.Command{
		Use:    release.LinksCommand,
		Short:  "Make the short names qsn and qsnip beside the program",
		Hidden: true,
		Long: "links is run by the installer. It makes the links qsn and qsnip beside the program where they are missing or\n" +
			"lead nowhere, on Windows also where they lead to an older program, and names those that something else has.\n" +
			"There it also removes the older programs that an update moved aside. A repeated run changes nothing more.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			cleanUp()
			reportShortNames(c)
			return nil
		},
	}
}

func reportShortNames(c *cobra.Command) {
	for _, name := range linkShortNames(c.Context()) {
		fmt.Fprintf(c.ErrOrStderr(), "%s stays as it is: something else has that name.\n", name)
	}
}

func newMigrateCommand(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:    migrateCommand + " [previous-version]",
		Short:  "Run the transitions of this release for state that an earlier one wrote",
		Hidden: true,
		Long: "migrate is run by the self-update in the newly installed program after the files are replaced; the update\n" +
			"passes the version that was installed before as the optional argument. It runs every transition the log in\n" +
			"the data directory does not name yet, in order, and reports each on standard error. If one fails, every\n" +
			"transition of the run is taken back and the command ends with exit code 79, so that the update puts the\n" +
			"previous program back. After the transitions it makes the links qsn and qsnip beside the program as\n" +
			"update links does. A repeated run changes nothing more.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, _ []string) error {
			err := transitions.Run(c.Context(), version, c.ErrOrStderr())
			if err == nil {
				reportShortNames(c)
				return output.Encode(c.OutOrStdout(), program.Format(),
					output.Object{Fields: []output.Field{{Name: "transitions", Value: len(transitions.Register)}}})
			}
			f := &cli.Failure{Code: output.CodeRuntime, Message: "update " + migrateCommand + ": " + err.Error(), Cause: err,
				NextStep: "Fix the cause named in the message, then run 'qfiles update " + migrateCommand + "' again."}
			// Taken back, or failed before the first step began: the host is as before, so the previous program returns.
			var run *transition.RunError
			if !errors.Is(err, transition.ErrBackupsKept) && (!errors.As(err, &run) || run.RolledBack) {
				return &cobracli.Exit{Code: selfupdate.ExitTransitionReverted, Err: f}
			}
			return f
		},
	}
}
