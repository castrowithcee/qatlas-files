package folder_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// sum is the checksum of a file of host.
func sum(size int) string {
	sum := sha256.Sum256([]byte(strings.Repeat("x", size)))
	return hex.EncodeToString(sum[:])
}

func TestChecksums(t *testing.T) {
	web := host(t)
	s := start(t, hosts{"web1": web}, 80, 24, tui.Target{Host: "web1", Path: "/srv/data/app.conf"})
	copied := func(want string) {
		t.Helper()
		s.WaitFor("clipboard")
		if !strings.Contains(s.Raw, base64.StdEncoding.EncodeToString([]byte(want))) {
			t.Errorf("the clipboard got %q, want %q", s.Raw, want)
		}
	}
	s.Command("checksum")
	s.WaitFor(sum(1300)[:32])
	s.Has("app.conf", sum(1300)[32:], "Files: 1, on web1")
	s.WaitFor("Done: checksum of app.conf") // it comes before or after the dialog, so its age is not the same each time
	s.Wait(kit.ToastDuration)
	s.Golden("checksum-80-en")
	s.Press("y")
	copied(sum(1300))

	s.Press("space", "down", "space", "down", "down", "space", "home", "space")
	s.Command("checksum")
	s.WaitFor(sum(220)[:32])
	s.WaitFor("SHA-256")
	s.Wait(time.Second)
	s.Press("pgdown")
	s.Has("Only files have a checksum.")
	s.Press("y")
	copied(sum(1300) + "  app.conf\n" + sum(220) + "  backup.sh\n")
	s.Has("0 selected")

	s.Press("home")
	s.Command("checksum")
	s.Has("Only files have a checksum.")
}
