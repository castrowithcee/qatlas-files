package cli

import (
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
)

// newManpageCommand writes the manpages into --dir, or the main page to standard output without it.
func newManpageCommand(program *cobracli.Program) *cobra.Command {
	var dir string
	cmd := &cobra.Command{
		Use:   "manpage",
		Short: "Write the manpages into a directory, or the main page to standard output",
		RunE: func(c *cobra.Command, _ []string) error {
			out := dir
			if out == "" {
				tmp, err := os.MkdirTemp("", "qfiles-man-")
				if err != nil {
					return err
				}
				defer func() { _ = os.RemoveAll(tmp) }()
				out = tmp
			}
			err := program.Manpage(out, `\fBqfiles help\fP prints the same topics, some in a short form; this page has the complete text.`,
				manpageTree)
			if err != nil || dir != "" {
				return err
			}
			page, err := os.ReadFile(filepath.Join(out, "qfiles.1"))
			if err != nil {
				return err
			}
			_, err = c.OutOrStdout().Write(page)
			return err
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", "directory the manpages are written to")
	return cmd
}
