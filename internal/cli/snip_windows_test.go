package cli

import (
	"os"
	"testing"
)

func TestSnipRunsTheLineInPowerShell(t *testing.T) {
	collection(t, "version: 1\n")
	t.Chdir(t.TempDir())
	for _, c := range []struct {
		line string
		code int
		out  string
	}{
		{"Set-Content -LiteralPath here -Value made; Get-Content here", 0, "made\r\n"},
		{"exit 7", 7, ""},
	} {
		code, out, errOut := snip(t, c.line, []string{"snip"}, nil)
		if code != c.code || out != "$ "+c.line+"\n"+c.out || errOut != "" {
			t.Errorf("%q: code %d, output %q %q", c.line, code, out, errOut)
		}
	}
	if _, err := os.Stat("here"); err != nil {
		t.Error("the line did not run in the current folder:", err)
	}
}
