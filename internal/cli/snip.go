package cli

import (
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/output"
	"github.com/castrowithcee/qatlas-kit/snippets"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Pick lets the person choose one of the snippets in the terminal, starting with filter, and returns the line to run
// as they confirmed it; chosen is false where they left the list. loadErr is why the collection cannot be used.
type Pick func(all []snippets.Snippet, loadErr error, filter string) (line string, chosen bool, err error)

// Args are the arguments of the command line for the program called as program. Under the name qsn or qsnip it is
// qfiles snip.
func Args(program string, args []string) []string {
	name := filepath.Base(program)
	if ext := filepath.Ext(name); runtime.GOOS == "windows" && strings.EqualFold(ext, ".exe") {
		name = strings.ToLower(strings.TrimSuffix(name, ext))
	}
	if name != "qsn" && name != "qsnip" {
		return args
	}
	return append([]string{"snip"}, args...)
}

// newSnipCommand runs a stored command and leaves its exit code in code. pick is nil without a terminal.
func newSnipCommand(pick Pick, code *int) *cobra.Command {
	return &cobra.Command{
		Use:   "snip [words...]",
		Short: "Choose a snippet and run it here, also as qsn or qsnip",
		Args:  cobra.ArbitraryArgs,
		Long: "Lists your snippets under the input line, filtered by the words. The chosen command stands there to edit,\n" +
			"and a second Enter runs it in the current folder. qfiles snip ends with the exit code of the command, or with\n" +
			"0 where you leave the list. A program named qsn or qsnip does the same. See qfiles help snippets.",
		RunE: func(c *cobra.Command, args []string) error {
			if pick == nil {
				return snipNeedsTerminal()
			}
			all, err := loadSnippets()
			line, chosen, err := pick(all, err, strings.Join(args, " "))
			if err != nil || !chosen {
				return err
			}
			term, err := local.Line(line)
			if err != nil {
				return err
			}
			// Escaped as the list showed it: the text of a snippet must not steer the terminal.
			if _, err := fmt.Fprintln(c.OutOrStdout(), "$ "+kit.Escape(line)); err != nil {
				return err
			}
			term.SetStdin(c.InOrStdin())
			term.SetStdout(c.OutOrStdout())
			term.SetStderr(c.ErrOrStderr())
			*code, err = term.Code()
			return err
		},
	}
}

// loadSnippets reads the collection for a list without a selection of files: no pattern can filter, and nothing runs
// unseen, so no snippet asks a second time. What it returns is never written.
func loadSnippets() ([]snippets.Snippet, error) {
	file, err := store.Snippets()
	if err != nil {
		return nil, err
	}
	all, _, err := file.Load()
	all = slices.Clone(all)
	for i := range all {
		all[i].Files, all[i].Confirm = "", false
	}
	return all, err
}

func snipNeedsTerminal() error {
	failure, err := cli.NewFailure(output.CodeUsage, "qfiles snip needs a terminal",
		"Run it in a terminal, with input and output not redirected.", true)
	if err != nil {
		return err
	}
	return failure
}
