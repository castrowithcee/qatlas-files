package command_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/command"
)

// script is what the call hands to PowerShell.
func script(t *testing.T, call []string) string {
	t.Helper()
	for _, e := range call {
		if s, ok := strings.CutPrefix(e, "QFILES_SCRIPT="); ok {
			return s
		}
	}
	t.Fatalf("no script in %q", call)
	return ""
}

func TestTypedForPowerShell(t *testing.T) {
	for line, want := range map[string]string{
		"Get-Item {}":                    "\nGet-Item @snippet_list\n",
		`docker ps --format '{{Names}}'`: "\n" + `docker ps --format '{{Names}}'` + "\n",
		"echo {{a}} grün":                "\necho {{a}} grün\n",
		`& \{}`:                          "\n& {}\n",
	} {
		call, err := command.Typed(true, line, []string{"/a SECRET", "/$(b)"})
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		if call[0] != "env" || !strings.HasPrefix(call[1], snippets.PowerShellEnv+"=") || call[3] != "powershell" || !slices.Contains(call, "-NoProfile") {
			t.Errorf("%s: got %q", line, call)
		}
		got := script(t, call)
		if !strings.Contains(got, want) || strings.Contains(strings.Join(call, " "), "SECRET") || strings.Contains(got, "\x00") {
			t.Errorf("%s: the script is %q", line, got)
		}
		if asks := strings.Contains(line, "Get-Item"); asks == (call[1] == snippets.PowerShellEnv+"=") {
			t.Errorf("%s: the entries are %q", line, call[1])
		}
	}
	many := slices.Repeat([]string{"/a/" + strings.Repeat("x", 200)}, 200)
	for line, want := range map[string]error{" ": command.ErrEmpty, `echo "{}"`: snippets.ErrQuoted, "echo \u2018{}\u2019": snippets.ErrQuoted, "echo {}": command.ErrTooMany, "echo": nil} {
		if _, err := command.Typed(true, line, many); !errors.Is(err, want) {
			t.Errorf("%s: got %v", line, err)
		}
	}
}

func TestPowerShellLine(t *testing.T) {
	call, err := command.PowerShellLine("Write-Output 'SECRET'")
	if err != nil {
		t.Fatal(err)
	}
	if call[0] != "env" || call[1] != "QFILES_LINE=Write-Output 'SECRET'" || slices.Contains(call, "-NonInteractive") ||
		!strings.Contains(script(t, call), "Write-Output 'SECRET'\n") || strings.Contains(strings.Join(call[3:], " "), "SECRET") {
		t.Errorf("got %q", call)
	}
	// The console the person goes on to use keeps its code page.
	if strings.Contains(script(t, call), "OutputEncoding") {
		t.Error("the line changes the encoding of the console")
	}
	if _, err := command.PowerShellLine(strings.Repeat("x", 40000)); !errors.Is(err, command.ErrTooMany) {
		t.Errorf("got %v", err)
	}
}
