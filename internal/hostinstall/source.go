// Package hostinstall puts qfiles on another host, brings it up to date there and takes it away again.
//
// This device loads the release and verifies it. Only then does anything reach the host, which needs no internet and no
// program but a shell. Commands on the host run with the rights of the user, and files go through the file access.
package hostinstall

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-files/internal/release"
)

var (
	// ErrDevelopment means that this qfiles is no release, so that it knows none to hand on.
	ErrDevelopment = errors.New("a development build of qfiles has no release to install")
	// ErrNoRelease means that no stable release for the system of the host is published.
	ErrNoRelease = errors.New("no release is published for this system")
)

// beforeAll is a version older than every release. The kit compares a release with the running program, which does not
// matter for another host.
const beforeAll = "v0.0.0"

const webTime = 30 * time.Second

// Source is where releases come from. The zero value is that of a development build.
type Source struct {
	// Version is the release this qfiles is.
	Version string
	// API is the release API, and Keys may sign a release.
	API  string
	Keys []ssh.PublicKey
	// Web carries the requests; nil is the transport of Go.
	Web http.RoundTripper
}

// Ready is ErrDevelopment where there is nothing to hand on.
func (s Source) Ready() error {
	if s.Version == "" || s.Version == "dev" {
		return ErrDevelopment
	}
	return nil
}

func (s Source) client(system Platform) *selfupdate.Client {
	c := &selfupdate.Client{
		RepositoryAPI:  strings.TrimRight(s.API, "/"),
		CurrentVersion: beforeAll,
		MinimumVersion: release.MinimumVersion,
		ArchiveName:    func(version string) string { return release.ArchiveNameFor(version, system.OS, system.Arch) },
		UserAgent:      release.Program + "/" + s.Version,
		Namespace:      release.Namespace,
		SignatureAsset: release.SignatureAsset,
		TrustedKeys:    s.Keys,
		ProgramName:    release.Program,
		Companions:     []selfupdate.Companion{{Entry: release.ManEntry}},
		TransitionArgs: []string{"update", release.MigrateCommand},
	}
	if s.Web != nil {
		c.HTTPClient = &http.Client{Transport: s.Web, Timeout: webTime}
	}
	return c
}

// Latest is the newest stable release for a system.
func (s Source) Latest(ctx context.Context, system Platform) (string, error) {
	if err := s.Ready(); err != nil {
		return "", err
	}
	if !system.supported() {
		return "", &RefusedError{Kind: ErrSystem, What: system.String()}
	}
	found, err := s.client(system).Check(ctx)
	if err != nil {
		return "", fmt.Errorf("look for a release: %w", err)
	}
	if !found.UpdateAvailable {
		return "", ErrNoRelease
	}
	return found.Latest, nil
}

// payload is what a verified release puts on a host. Only load makes one.
type payload struct {
	version          string
	program, manpage []byte
}

// load downloads a release and verifies its signature and its checksum.
func (s Source) load(ctx context.Context, system Platform, version string, progress func(done, total int64)) (*payload, error) {
	if err := s.Ready(); err != nil {
		return nil, err
	}
	c := s.client(system)
	c.Progress = progress
	target, err := c.Target(ctx, version)
	if err != nil {
		return nil, fmt.Errorf("look for %s: %w", version, err)
	}
	prepared, err := c.Prepare(ctx, target)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", version, err)
	}
	return unpack(version, prepared.Archive())
}

// unpack reads a verified archive, in which the kit has found each of the entries once.
func unpack(version string, archive []byte) (*payload, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	p := &payload{version: version}
	into := map[string]*[]byte{"bin/" + release.Program: &p.program, release.ManEntry: &p.manpage}
	for entries := tar.NewReader(gz); ; {
		header, err := entries.Next()
		if errors.Is(err, io.EOF) {
			return p, nil
		}
		if err != nil {
			return nil, err
		}
		if to := into[strings.TrimPrefix(header.Name, "./")]; to != nil {
			if *to, err = io.ReadAll(entries); err != nil {
				return nil, err
			}
		}
	}
}

// Newer reports whether the stable release latest is newer than what is installed. A version that is no release, such as
// that of a development build, counts as older.
func Newer(installed, latest string) bool {
	have, candidate, ok := numbers(installed)
	if !ok {
		return true
	}
	want, _, _ := numbers(latest)
	for i := range have {
		if have[i] != want[i] {
			return have[i] < want[i]
		}
	}
	return candidate
}

// numbers reads a version such as v1.2.3-rc.1. candidate says that something follows the numbers.
func numbers(version string) (out [3]uint64, candidate, ok bool) {
	text, found := strings.CutPrefix(version, "v")
	text, _, _ = strings.Cut(text, "+")
	text, _, candidate = strings.Cut(text, "-")
	parts := strings.Split(text, ".")
	if !found || len(parts) != len(out) {
		return out, false, false
	}
	for i, part := range parts {
		n, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return out, false, false
		}
		out[i] = n
	}
	return out, candidate, true
}
