package external

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// memoryDirs are the folders that lie in memory, the private one first.
func memoryDirs() []string {
	var out []string
	for _, dir := range []string{os.Getenv("XDG_RUNTIME_DIR"), "/dev/shm"} {
		var st unix.Statfs_t
		if filepath.IsAbs(dir) && unix.Statfs(dir, &st) == nil && (int64(st.Type) == unix.TMPFS_MAGIC || int64(st.Type) == unix.RAMFS_MAGIC) {
			out = append(out, dir)
		}
	}
	return out
}
