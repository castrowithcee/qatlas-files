package cli

import (
	_ "embed"
	"io"

	"github.com/spf13/cobra"
)

// LastFolderEnv names the file the function of shell-init passes for the folder to go to.
const LastFolderEnv = "QFILES_CD_FILE"

//go:embed shellinit/init.sh
var initPOSIX string

//go:embed shellinit/init.fish
var initFish string

//go:embed shellinit/init.ps1
var initPowerShell string

// newShellInitCommand prints the function that lets the calling shell follow qfiles.
func newShellInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "shell-init bash|zsh|fish|powershell",
		Short: "Print a shell function that goes to the last folder when qfiles ends",
		Long: "Prints a function named qfiles for your shell. It starts qfiles and then changes to the local folder that was\n" +
			"open last. See qfiles help shell for how to set it up.",
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(c *cobra.Command, args []string) error {
			text := initPOSIX
			switch args[0] {
			case "fish":
				text = initFish
			case "powershell":
				text = initPowerShell
			}
			_, err := io.WriteString(c.OutOrStdout(), text)
			return err
		},
	}
}
