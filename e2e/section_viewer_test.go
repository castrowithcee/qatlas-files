package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// behindPreview pushes a mark past the preview beside the folder, so that only the viewer shows it.
var behindPreview = strings.Repeat(" ", 45)

// sectionViewer proves that the viewer follows a log, opens a file of any size and keeps the content of files away
// from the terminal.
func sectionViewer(t *testing.T, s *scenario) {
	c := newClient(t, nil)
	followLog(t, c, s, filepath.Join(c.home, "log"), func(script string) {
		t.Helper()
		if _, err := c.sh(t, "cd \"$1\" && "+script, c.home); err != nil {
			t.Fatal(err)
		}
	})

	huge := filepath.Join(c.home, "huge")
	writeFile(t, huge, "", 0o600)
	f, err := os.OpenFile(huge, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	testwait.Sparse(t, f)
	const size = 5 << 30
	if _, err = f.WriteAt([]byte("THE LAST"), size-8); err == nil {
		err = f.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	term := c.start(t, s.qfiles, huge)
	term.waitFor("5.0 GiB")
	term.send("\r") // the editor hands it over
	term.waitFor("000000a0")
	term.send("\x1b[F")
	term.waitFor("THE LAST")
	term.send("q")
	term.exit(0)

	const title = "\x1b]0;owned\a"
	evil := filepath.Join(c.home, "evil")
	writeFile(t, evil, strings.Repeat("\n", 8)+title+behindPreview+"OPENED\n", 0o600)
	term = c.start(t, s.qfiles, evil)
	term.waitFor(`\x1b]0;owned\a`)
	term.send("W")
	term.waitFor("OPENED")
	term.send("e")
	term.waitFor(atStart)
	term.send("\x03")
	term.exit(0)
	if strings.Contains(string(term.term.Output()), title) {
		t.Error("the content of a file has changed the title of the terminal")
	}
}

// followLog follows the log at, a place as qfiles takes it, while it grows and while it is turned over. sh runs a
// script in the folder of the log, which does not exist yet.
func followLog(t *testing.T, c *client, s *scenario, at string, sh func(script string)) {
	t.Helper()
	sh("printf '\\n\\n\\n\\n\\n\\n\\n\\n%s\\n' '" + behindPreview + "OPENED' >log")
	term := c.start(t, s.qfiles, at)
	term.waitFor("> [ ]   log")
	term.send("W")
	term.waitFor("OPENED")
	term.send("L")
	term.waitFor("following")
	sh("echo GROWN >>log")
	term.waitFor("GROWN")
	sh("mv log log.1 && sleep 2 && echo ROTATED >log")
	term.waitFor("ROTATED")
	term.send("q")
	term.exit(0)
}
