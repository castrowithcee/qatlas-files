package testwait

import (
	"io/fs"
	"runtime"
	"testing"
)

// The reasons for NotOnWindows that many tests share.
const (
	NoCommands = "qfiles runs no programs on Windows yet"
	NoRights   = "permissions do not work this way on Windows"
)

// NotOnWindows skips a test of what qfiles does not do on Windows, or not in the same way.
func NotOnWindows(t testing.TB, why string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip(why)
	}
}

// OpenToOthers reports whether the permissions of info let others than the owner in. Windows has access lists for that,
// which do not show here.
func OpenToOthers(info fs.FileInfo) bool {
	return runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0
}
