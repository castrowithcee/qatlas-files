//go:build unix

package e2e

import "testing"

// systemEnv is what programs need from the environment of this system.
func systemEnv(_, bin string) []string {
	return []string{"PATH=" + bin + ":/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin"}
}

func shell(testing.TB) string { return "/bin/sh" }
