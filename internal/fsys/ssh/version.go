package ssh

import (
	"cmp"
	"fmt"
	"strings"
)

// canAsk reports whether the ssh with this output of "ssh -V" asks through another program alone, which came with
// OpenSSH 8.4. Another ssh than that of OpenSSH gets the chance to show it.
func canAsk(version string) bool {
	name, _, _ := strings.Cut(strings.TrimPrefix(version, "OpenSSH_"), " ")
	var major, minor int
	if _, err := fmt.Sscanf(strings.TrimPrefix(name, "for_Windows_"), "%d.%d", &major, &minor); err != nil {
		return true
	}
	return cmp.Or(cmp.Compare(major, 8), cmp.Compare(minor, 4)) >= 0
}
