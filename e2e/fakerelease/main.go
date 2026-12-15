// Command fakerelease is the release server of the scenario: it keeps a test signing key in a directory, prints its
// public key, and runs a command while a local fake release server serves signed releases.
//
//	fakerelease key <dir>
//	fakerelease serve <dir> <tag>=<program>... -- <command> [args...]
//
// serve takes the releases newest first, gives the command the server in QFILES_RELEASE_API and
// QFILES_INSTALL_BASE_URL, and ends with the exit code of the command.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/releasefake"
)

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "fakerelease:", err)
		code = 1
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	switch {
	case len(args) == 2 && args[0] == "key":
		signer, err := loadSigner(args[1])
		if err != nil {
			return 0, err
		}
		fmt.Print(string(ssh.MarshalAuthorizedKey(signer.PublicKey())))
		return 0, nil
	case len(args) >= 5 && args[0] == "serve":
		return serve(args[1:])
	}
	return 0, errors.New("usage: fakerelease key <dir> | serve <dir> <tag>=<program>... -- <command> [args...]")
}

func serve(args []string) (int, error) {
	sep := slices.Index(args, "--")
	if sep < 2 || sep == len(args)-1 {
		return 0, errors.New("serve needs a directory, at least one release, -- and a command")
	}
	signer, err := loadSigner(args[0])
	if err != nil {
		return 0, err
	}
	var releases []releasefake.Release
	for _, arg := range args[1:sep] {
		tag, path, _ := strings.Cut(arg, "=")
		program, err := os.ReadFile(path)
		if err != nil {
			return 0, err
		}
		releases = append(releases, releasefake.Release{Tag: tag, Program: program})
	}
	srv := releasefake.New(releasefake.Outside(), signer, releases...)
	cmd := exec.Command(args[sep+1], args[sep+2:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = append(os.Environ(), release.APIEnv+"="+srv.API(), "QFILES_INSTALL_BASE_URL="+srv.Downloads())
	err = cmd.Run()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return exit.ExitCode(), nil
	}
	return 0, err
}

// loadSigner reads the test key of dir, or makes it on the first call.
func loadSigner(dir string) (ssh.Signer, error) {
	path := filepath.Join(dir, "key")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		_, private, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		block, err := ssh.MarshalPrivateKey(private, "")
		if err != nil {
			return nil, err
		}
		raw = pem.EncodeToMemory(block)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, raw, 0o600); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	return ssh.ParsePrivateKey(raw)
}
