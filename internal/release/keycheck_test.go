package release

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// keygen makes a throwaway key and returns its private file and its public line.
func keygen(t *testing.T, args ...string) (private, public string) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "key")
	if out, err := exec.Command("ssh-keygen", append([]string{"-q", "-t", "ed25519", "-C", "test", "-f", file}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v\n%s", err, out)
	}
	key, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	line, err := os.ReadFile(file + ".pub")
	if err != nil {
		t.Fatal(err)
	}
	return string(key), Namespace + " " + string(line)
}

// TestKeyCheckBeforeTheTag proves what the release workflow asks before it sets a tag.
func TestKeyCheckBeforeTheTag(t *testing.T) {
	testwait.NotOnWindows(t, "the release workflow runs on Linux")
	key, trusted := keygen(t, "-N", "")
	successor, second := keygen(t, "-N", "")
	foreign, _ := keygen(t, "-N", "")
	locked, lockedLine := keygen(t, "-N", "passphrase")
	for _, c := range []struct{ name, secret, signers, reason string }{
		{"trusted", key, "# comment\n" + trusted, ""},
		{"trusted second", successor, trusted + second, ""},
		{"secret without its last line break", strings.TrimSpace(key), trusted, ""},
		{"missing", "", trusted, "no-secret"},
		{"foreign", foreign, trusted + second, "foreign"},
		{"no key", "nonsense", trusted, "unreadable"},
		{"locked by a passphrase", locked, lockedLine, "unreadable"},
		{"no signer named", key, "# qfiles-release ssh-ed25519 <key>\n", "no-signer"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tmp := t.TempDir()
			cmd := exec.Command("../../scripts/release-key-check")
			cmd.Env = append(os.Environ(), "RELEASE_SIGNING_KEY="+c.secret, "TMPDIR="+tmp)
			cmd.Stdin = strings.NewReader(c.signers)
			out, err := cmd.CombinedOutput()
			want := ""
			if c.reason != "" {
				want = "reason=" + c.reason + "\n"
			}
			if string(out) != want || (err != nil) != (c.reason != "") {
				t.Errorf("got %q, %v, want %q", out, err, want)
			}
			if left, err := os.ReadDir(tmp); err != nil || len(left) > 0 {
				t.Errorf("the check leaves %v, %v", left, err)
			}
		})
	}
}
