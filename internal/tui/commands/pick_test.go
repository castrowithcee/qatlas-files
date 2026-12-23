package commands

import (
	"io"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"
)

// The keys and texts of the picker without the interface fit together, the words filter, leaving returns nothing, and
// only the snippets of the shell are listed.
func TestPick(t *testing.T) {
	all := []snippets.Snippet{{Name: "alpha", Command: "echo a"}, {Name: "beta", Command: "echo b"},
		{Name: "beta ps", Command: "Get-Date", Shell: snippets.ShellPowerShell}}
	for _, c := range []struct {
		shell, input, line string
		chosen             bool
	}{
		{snippets.ShellSh, "\r\r", "echo b", true},
		{snippets.ShellPowerShell, "\r\r", "Get-Date", true},
		{snippets.ShellSh, "\x03", "", false},
	} {
		line, chosen, err := pick(strings.NewReader(c.input), io.Discard, []string{"TERM=xterm"}, all, nil, "bet", c.shell)
		if err != nil || line != c.line || chosen != c.chosen {
			t.Errorf("%q: %q %v %v", c.input, line, chosen, err)
		}
	}
}
