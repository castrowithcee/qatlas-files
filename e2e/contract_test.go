package e2e

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/fsystest"
)

// runner runs a command past everything under test and fails the test where that fails.
type runner func(t *testing.T, args ...string) string

// checkContract keeps the contract of the file access with f in folders run makes below home and on the small disk.
func checkContract(t *testing.T, f fsys.FS, home string, root bool, run runner) {
	t.Helper()
	n := 0
	fsystest.Run(t, func(t *testing.T) fsystest.Target {
		n++
		dir := fmt.Sprintf("%s/contract-%d", home, n)
		full := strings.HasSuffix(t.Name(), "/full_disk")
		if full {
			dir = smallDisk + "/contract"
		}
		run(t, "mkdir", "-m", "0700", dir)
		t.Cleanup(func() { run(t, "chmod", "-R", "u+rwx", dir); run(t, "rm", "-r", dir) })
		target := fsystest.Target{FS: f, Dir: dir, Root: root,
			Link: func(from, to string) error { run(t, "ln", from, to); return nil },
			Inode: func(path string) (uint64, error) {
				return strconv.ParseUint(strings.TrimSpace(run(t, "stat", "-c", "%i", path)), 10, 64)
			},
			Fill: func(dir string, n int) error {
				run(t, "sh", "-c", `cd "$1" && seq "$2" | xargs touch`, "sh", dir, strconv.Itoa(n))
				return nil
			}}
		if full {
			target.SetFree = func(n int64) {
				run(t, "sh", "-c", `cd "$1" && rm -f filler && free=$(df -B1 --output=avail . | tail -n 1) && head -c $((free - $2)) /dev/zero >filler`,
					"sh", smallDisk, strconv.FormatInt(n, 10))
			}
		}
		return target
	})
	run(t, "rm", "-f", smallDisk+"/filler")
}
