package release

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"
)

func newKey(t *testing.T) ssh.PublicKey {
	t.Helper()
	public, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ssh.NewPublicKey(public)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func TestTrustedKeysReadsAllowedSigners(t *testing.T) {
	TrustedKeys() // the compiled-in file is valid
	key := newKey(t)
	old := allowedSigners
	t.Cleanup(func() { allowedSigners = old })
	allowedSigners = "# comment\n\n" + Namespace + " " + string(ssh.MarshalAuthorizedKey(key))
	got := TrustedKeys()
	if len(got) != 1 || !bytes.Equal(got[0].Marshal(), key.Marshal()) {
		t.Fatalf("got %d keys, want the one listed", len(got))
	}
}

func TestAPIIgnoresEnvironmentInReleaseBuild(t *testing.T) {
	t.Setenv(APIEnv, "http://127.0.0.1:1/repos/a/b")
	if got := API(); got != DefaultAPI {
		t.Fatalf("release build took %q from the environment", got)
	}
	testKey = "x"
	t.Cleanup(func() { testKey = "" })
	if got := API(); !strings.HasPrefix(got, "http://127.0.0.1:1") {
		t.Fatalf("test build ignored the environment: %q", got)
	}
}

func TestArchiveNameFor(t *testing.T) {
	for _, c := range []struct{ goos, goarch, want string }{
		{"linux", "amd64", "qfiles_v1.2.3_linux_amd64.tar.gz"},
		{"darwin", "arm64", "qfiles_v1.2.3_darwin_arm64.tar.gz"},
		{"windows", "amd64", "qfiles_v1.2.3_windows_amd64.zip"},
		{"windows", "arm64", "qfiles_v1.2.3_windows_arm64.zip"},
		{"windows", "386", ""},
		{"freebsd", "amd64", ""},
	} {
		if got := ArchiveNameFor("v1.2.3", c.goos, c.goarch); got != c.want {
			t.Errorf("%s/%s: %q, want %q", c.goos, c.goarch, got, c.want)
		}
	}
}
