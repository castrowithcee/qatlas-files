//go:build !windows

package testwait

import (
	"os"
	"testing"
)

// Sparse lets the parts of f nobody writes take no room. Here they never do.
func Sparse(testing.TB, *os.File) {}
