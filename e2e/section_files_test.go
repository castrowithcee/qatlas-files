package e2e

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// sectionFiles proves that creating and renaming change the files of a device.
func sectionFiles(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	work := filepath.Join(c.home, "work")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	changeFiles(t, c, s, work, func(name string) bool { _, err := os.Lstat(filepath.Join(work, name)); return err == nil })
	if target, err := os.Readlink(filepath.Join(work, "link")); err != nil || filepath.ToSlash(target) != "outer/in ner" {
		t.Errorf("the link leads to %q, %v", target, err)
	}
	if runtime.GOOS == "windows" {
		term := c.start(t, s.qfiles, "/")
		term.waitFor("C:/") // the drives stand above everything
		term.send("q")
		term.exit(0)
	}
}

// changeFiles works in the empty folder at, which is a place as qfiles takes it. exists looks for a name below it
// without qfiles. Every step starts qfiles anew, because only its first screen holds each text in one piece.
func changeFiles(t *testing.T, c *client, s *scenario, at string, exists func(name string) bool) {
	t.Helper()
	for _, step := range []struct{ open, shows, keys, makes, takes string }{
		{"", "This folder is empty.", "Nouter/in ner\r", "outer/in ner", ""},
		{"/outer/in ner", "This folder is empty.", "n-größe.txt\r", "outer/in ner/-größe.txt", ""},
		{"/outer/in ner/-größe.txt", "> [ ]   -größe.txt", "rGröße\r", "outer/in ner/Größe.txt", "outer/in ner/-größe.txt"},
		// ctrl+u clears the target, which is the marked entry.
		{"", "outer/", "llink\t\x15outer/in ner\r", "link", ""},
	} {
		term := c.start(t, s.qfiles, at+step.open)
		term.waitFor(step.shows)
		term.send(step.keys)
		term.until(step.makes, func() bool { return exists(step.makes) })
		if step.takes != "" && exists(step.takes) {
			t.Errorf("%s is still there", step.takes)
		}
		term.send("q")
		term.exit(0)
	}
}
