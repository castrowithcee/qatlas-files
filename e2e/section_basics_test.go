package e2e

import (
	"runtime"
	"testing"
)

// sectionBasics proves that the built program runs at a terminal and opens its interface there.
func sectionBasics(t *testing.T, s *scenario) {
	if runtime.GOOS == "darwin" {
		t.Fatal("proof of a red macOS")
	}
	term := newClient(t, nil).start(t, s.qfiles, "version")
	term.waitFor("qfiles dev")
	term.exit(0)

	term = newClient(t, nil).start(t, s.qfiles, "web1:/srv/data")
	term.waitFor("web1")
	term.send("q")
	term.exit(0)
}
