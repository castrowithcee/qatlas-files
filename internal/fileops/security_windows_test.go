package fileops

import (
	"os/exec"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// TestSecurityChangeOnWindows runs every change on real entries. Whatever it leaves behind, the folder gets back the
// rights that let it go.
func TestSecurityChangeOnWindows(t *testing.T) {
	dir := t.TempDir()
	t.Cleanup(func() {
		if out, err := exec.Command("icacls", dir, "/reset", "/T", "/C", "/Q").CombinedOutput(); err != nil {
			t.Logf("icacls: %v\n%s", err, out)
		}
	})
	checkSecured(newSecured(t, local.New(), fsys.ParsePath(dir)))
}
