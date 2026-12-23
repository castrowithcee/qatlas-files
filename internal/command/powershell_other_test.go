//go:build !windows

package command_test

import (
	"os/exec"
	"testing"
)

// powerShells are those of this device by name. PowerShell 7 also runs here, which most devices do not have.
func powerShells(t *testing.T) map[string]string {
	t.Helper()
	at, err := exec.LookPath("pwsh")
	if err != nil {
		t.Skip("this device has no PowerShell")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("POWERSHELL_TELEMETRY_OPTOUT", "1")
	return map[string]string{"PowerShell 7": at}
}
