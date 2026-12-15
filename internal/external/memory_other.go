//go:build !linux

package external

// memoryDirs is empty, since the system mounts no file system in memory by itself.
func memoryDirs() []string { return nil }
