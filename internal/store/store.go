// Package store knows where qfiles keeps its own files on this device.
package store

import (
	"os"
	"path/filepath"
)

// DirEnv names the variable that moves the folder.
const DirEnv = "QFILES_DIR"

// Dir is the folder of qfiles on this device. It may not exist yet.
func Dir() (string, error) {
	if dir := os.Getenv(DirEnv); dir != "" {
		return filepath.Abs(dir)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".qatlas", "files"), nil
}

// LocalDir is the part of dir that belongs to this device alone and is not meant to be synchronised.
func LocalDir(dir string) string { return filepath.Join(dir, "local") }
