// Package release holds the identity qfiles trusts for its releases: the signature namespace, the public keys that
// may sign a release and the names of the release files. Verification itself lives in qatlas-kit.
package release

import (
	_ "embed"
	"fmt"
	"os"
	"runtime"
	"strings"

	"golang.org/x/crypto/ssh"
)

const (
	// Namespace is the SSHSIG namespace every release signature is made for.
	Namespace = "qfiles-release"
	// SignatureAsset is the name of the release file that holds the signature over checksums.txt.
	SignatureAsset = "checksums.txt.sig"
	// Program is the executable, on Windows with .exe behind it, and the archive prefix.
	Program = "qfiles"
	// ManEntry is the main manpage inside the release archive. The one for Windows has none.
	ManEntry = "share/man/man1/qfiles.1"
	// APIEnv replaces the release API in a test build only.
	APIEnv = "QFILES_RELEASE_API"
	// Repository is the public repository the releases come from.
	Repository = "castrowithcee/qatlas-files"
	// MinimumVersion is below every release. The kit takes only a stable version here, and v0.1.0 would shut out its own
	// release candidates.
	MinimumVersion = "v0.0.0"
	// MigrateCommand is the second word of "update migrate <previous version>", with which every update starts the
	// transitions of the new program. Every older installation calls it, so it never changes.
	MigrateCommand = "migrate"
	// LinksCommand is the second word of "update links", the step after an installation in release.json.
	LinksCommand = "links"
	// DefaultAPI is the GitHub API base of Repository.
	DefaultAPI = "https://api.github.com/repos/" + Repository
)

//go:embed allowed-signers
var allowedSigners string

// testKey is set only with -ldflags -X, to build a program for the scenario that trusts a test key and may take its
// release API from the environment. A release build leaves it empty.
var testKey string

// TrustedKeys returns the compiled-in public keys that may sign a release.
func TrustedKeys() []ssh.PublicKey {
	var keys []ssh.PublicKey
	for _, line := range strings.Split(allowedSigners+"\n"+testKey, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, Namespace+" "))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
		if err != nil {
			panic("release: invalid compiled-in public key: " + err.Error())
		}
		keys = append(keys, key)
	}
	return keys
}

// API returns the release API base. Only a test build takes it from the environment, so that no production
// program can be pointed at another server.
func API() string {
	if v := os.Getenv(APIEnv); v != "" && testKey != "" {
		return v
	}
	return DefaultAPI
}

// Supported reports whether there are releases for a system, in the words of Go.
func Supported(goos, goarch string) bool {
	return (goos == "linux" || goos == "darwin" || goos == "windows") && (goarch == "amd64" || goarch == "arm64")
}

// ArchiveName names the archive of a version for this platform, or "" where no release is built.
func ArchiveName(version string) string {
	return ArchiveNameFor(version, runtime.GOOS, runtime.GOARCH)
}

// ArchiveNameFor is ArchiveName for another platform.
func ArchiveNameFor(version, goos, goarch string) string {
	if !Supported(goos, goarch) {
		return ""
	}
	ending := ".tar.gz"
	if goos == "windows" {
		ending = ".zip"
	}
	return fmt.Sprintf("%s_%s_%s_%s%s", Program, version, goos, goarch, ending)
}

// Candidate reports whether version, such as v1.2.3-rc.1, is a release candidate.
func Candidate(version string) bool { return strings.Contains(version, "-") }
