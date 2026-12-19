package e2e

import (
	"os"
	"os/exec"
	"testing"
)

// systemEnv is what programs need from the environment of this system. With MSYS the ln of Git for Windows makes links
// and no copies.
func systemEnv(home, bin string) []string {
	return []string{"USERPROFILE=" + home, "TEMP=" + home, "TMP=" + home, "PATH=" + bin + ";" + os.Getenv("PATH"),
		"SystemRoot=" + os.Getenv("SystemRoot"), "MSYS=winsymlinks:nativestrict"}
}

// shell is the one that comes with Git for Windows.
func shell(t testing.TB) string {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Fatal(err)
	}
	return sh
}
