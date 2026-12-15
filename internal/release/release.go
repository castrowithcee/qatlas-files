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
	// Program is the executable and the archive prefix.
	Program = "qfiles"
	// ManEntry is the main manpage inside the release archive.
	ManEntry = "share/man/man1/qfiles.1"
	// APIEnv replaces the release API in a test build only.
	APIEnv = "QFILES_RELEASE_API"
	// Repository is the public repository the releases come from.
	Repository = "castrowithcee/qatlas-files"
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

// ArchiveName names the archive of a version for this platform, or "" where no release is built.
func ArchiveName(version string) string {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" || runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return ""
	}
	return fmt.Sprintf("%s_%s_%s_%s.tar.gz", Program, version, runtime.GOOS, runtime.GOARCH)
}
