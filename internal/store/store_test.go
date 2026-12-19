package store

import (
	"path/filepath"
	"testing"
)

func TestDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv(DirEnv, "")
	if dir, err := Dir(); err != nil || dir != filepath.Join(home, ".qatlas", "files") {
		t.Errorf("got %q, %v", dir, err)
	}
	t.Setenv(DirEnv, filepath.Join(home, "x", "..", "own"))
	if dir, err := Dir(); err != nil || dir != filepath.Join(home, "own") {
		t.Errorf("got %q, %v", dir, err)
	}
}
