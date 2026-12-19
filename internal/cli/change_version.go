package cli

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"

	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-files/internal/formats"
	"github.com/castrowithcee/qatlas-files/internal/release"
)

var (
	// ErrDevelopmentBuild is the error of a development build, which cannot change its version.
	ErrDevelopmentBuild = selfupdate.ErrDevelopmentBuild
	// ErrNoNetwork is the error where the release server cannot be reached. The cause is wrapped with it.
	ErrNoNetwork = errors.New("the release server cannot be reached")
)

// VersionEntry is a release in the list of "change version".
type VersionEntry struct {
	Version string
	// Prerelease marks a release candidate. Installed marks the running version. Older marks a release older than the
	// running one.
	Prerelease, Installed, Older bool
}

// VersionList is what "change version" offers, newest first: the ten newest stable releases, the pre-releases newer
// than the newest stable one, and the running version, which is in the list even where no release of it can be found.
type VersionList struct {
	Installed string
	Entries   []VersionEntry
	// Choose says what a change to an entry means. It looks the release up again, so it may fail like the list.
	Choose func(ctx context.Context, version string) (Change, error)
}

// Unreadable is data that a release cannot read. Format names it for the interface and Holds words it in English.
type Unreadable struct{ Format, Holds string }

// Change is what a change to one release means.
type Change struct {
	Installed, Version string
	Older, Prerelease  bool
	// Others counts the other running processes of qfiles, or is negative where they cannot be counted.
	Others int
	// Unreadable is the data that the release cannot read. It stays on the disk, and the release runs without it.
	Unreadable []Unreadable
	// Loses is the data that the release would lose. The change is refused then and Install is nil.
	Loses []Unreadable
	// Install verifies and installs the release as Release.Install does, and remembers the release left behind when
	// this is an older one.
	Install func(context.Context) (unfinished, err error)
}

// ChangeVersion returns the function that lists the releases a person may change to. Unlike Update it exists in a
// development build, where it fails with ErrDevelopmentBuild, so that the interface can say why.
func ChangeVersion() func(context.Context) (VersionList, error) {
	return func(ctx context.Context) (VersionList, error) {
		if version == "dev" {
			return VersionList{}, ErrDevelopmentBuild
		}
		updater, err := newUpdateClient()
		if err != nil {
			return VersionList{}, err
		}
		entries, err := updater.List(ctx)
		if err != nil {
			return VersionList{}, networkError(err)
		}
		list := VersionList{Installed: version}
		for _, e := range withInstalled(entries) {
			list.Entries = append(list.Entries, VersionEntry{Version: e.Version, Prerelease: e.Prerelease, Installed: e.Current, Older: e.Older})
		}
		list.Choose = func(ctx context.Context, tag string) (Change, error) { return choose(ctx, updater, tag) }
		return list, nil
	}
}

// withInstalled puts the running version into the list where the release server has no eligible release of it.
func withInstalled(entries []selfupdate.Entry) []selfupdate.Entry {
	for _, e := range entries {
		if e.Current {
			return entries
		}
	}
	at := len(entries)
	for i, e := range entries {
		if release.Compare(e.Version, version) < 0 {
			at = i
			break
		}
	}
	own := selfupdate.Entry{Version: version, Prerelease: strings.Contains(version, "-"), Current: true}
	return append(entries[:at:at], append([]selfupdate.Entry{own}, entries[at:]...)...)
}

// networkError names a failed request to the release server.
func networkError(err error) error {
	var network net.Error
	if errors.As(err, &network) {
		return fmt.Errorf("%w: %w", ErrNoNetwork, err)
	}
	return err
}

func choose(ctx context.Context, updater *selfupdate.Client, tag string) (Change, error) {
	target, err := updater.Target(ctx, tag)
	if err != nil {
		return Change{}, networkError(err)
	}
	if target.Current {
		return Change{}, &selfupdate.TargetError{Version: tag, Reason: selfupdate.TargetRunning}
	}
	report, err := planChange(target)
	if err != nil {
		return Change{}, err
	}
	q := updater.Consequences(target)
	change := Change{Installed: version, Version: target.Version, Older: q.Older, Prerelease: q.Prerelease, Others: q.OtherProcesses,
		Unreadable: unreadable(report.Stays), Loses: unreadable(report.Lost)}
	if len(report.Lost) == 0 {
		change.Install = func(ctx context.Context) (unfinished, err error) { return installQuietly(ctx, updater, target) }
	}
	return change, nil
}

func unreadable(findings []formats.Finding) []Unreadable {
	var out []Unreadable
	for _, f := range findings {
		out = append(out, Unreadable{Format: f.Format, Holds: f.Holds})
	}
	return out
}
