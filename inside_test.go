package main

import (
	"slices"
	"strings"
	"testing"
)

// TestNoCommandsInAnArchive presses the keys of every area that change something or run a command.
func TestNoCommandsInAnArchive(t *testing.T) {
	i := slices.IndexFunc(folderScreens(), func(s screen) bool { return s.id == "folder/inside" })
	inside := folderScreens()[i]
	for _, key := range []string{"$", "!", "G", "S", "E", "f7", "j"} {
		st, _ := startVisited(t, inside.world, append(slices.Clone(inside.keys), key)...)
		if !strings.Contains(st.text(), "This does not work in an archive") {
			t.Errorf("%q gives no reason:\n%s", key, st.text())
		}
	}
	// What lies in no archive still opens with other programs.
	st, _ := startVisited(t, inside.world, "u", "j")
	if strings.Contains(st.text(), "This does not work in an archive") {
		t.Errorf("an archive does not open with another program:\n%s", st.text())
	}
}
