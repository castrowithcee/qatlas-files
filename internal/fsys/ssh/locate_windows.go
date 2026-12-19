package ssh

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

var (
	locating sync.Mutex
	// located are the programs whose version does.
	located = map[string]bool{}
)

// locate returns the path of program. The ssh of Windows goes before others in the PATH, because that of Git does not
// know the ssh-agent of Windows. Where it is too old, a newer one in the PATH does.
func locate(program string) (string, error) {
	var found []string
	if program == "ssh" {
		own := filepath.Join(os.Getenv("SystemRoot"), "System32", "OpenSSH", "ssh.exe")
		if _, err := os.Stat(own); err == nil {
			found = append(found, own)
		}
	}
	if path, err := exec.LookPath(program); err == nil {
		found = append(found, path)
	}
	if len(found) == 0 {
		return "", ErrNoProgram
	}
	locating.Lock()
	defer locating.Unlock()
	for _, path := range found {
		if !located[path] && recent(path) {
			located[path] = true
		}
		if located[path] {
			return path, nil
		}
	}
	return "", ErrOldProgram
}

// recent asks the ssh at path for its version.
func recent(path string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-V")
	cmd.SysProcAttr = ownSession()
	said, _ := cmd.CombinedOutput()
	return canAsk(string(said))
}
