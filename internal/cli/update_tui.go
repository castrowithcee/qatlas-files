package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/castrowithcee/qatlas-kit/selfupdate"
)

// Release is the newest release of the update channel as the interface offers it. Version is empty where this program is up to date.
type Release struct {
	Installed, Version string
	// Skipped is the newest release where it is not offered, because a person left it for an older one. Version
	// is empty then. Change version still installs it.
	Skipped string
	// Others counts the other running processes of qfiles, or is negative where they cannot be counted.
	Others int
	// Install verifies and installs the release. unfinished is why the transitions of the new program did not all run
	// although it is installed. Ending the context stops the download, but nothing that has begun to change files.
	Install func(context.Context) (unfinished, err error)
	// Taken names, after Install, the short names beside the program that something else has.
	Taken func() []string
}

// Update returns the function that looks for the release "qfiles update" would install. It is nil in a development
// build, which cannot update.
func Update() func(context.Context) (Release, error) {
	if version == "dev" {
		return nil
	}
	return func(ctx context.Context) (Release, error) {
		updater, target, skipped, err := findRelease(ctx, "")
		if err != nil || target.Current {
			return Release{Installed: version, Skipped: skipped}, err
		}
		return Release{Installed: version, Version: target.Version, Others: updater.Consequences(target).OtherProcesses,
			Install: func(ctx context.Context) (unfinished, err error) { return installQuietly(ctx, updater, target) },
			Taken:   func() []string { return linkShortNames(context.Background()) }}, nil
	}
}

// unkept is the error of an installation that is done but could not remember the release it left. It alone tells the
// interface that "update migrate" would not help.
type unkept struct{ error }

func (e unkept) Unwrap() error { return e.error }

// Unkept marks the error for the interface.
func (unkept) Unkept() {}

func withUnkept(unfinished, kept error) error {
	switch {
	case kept == nil:
		return unfinished
	case unfinished == nil:
		return unkept{kept}
	}
	return errors.Join(unfinished, kept)
}

// installQuietly installs target without a word on the terminal, which belongs to the interface. What the transitions
// say goes into the error.
func installQuietly(ctx context.Context, updater *selfupdate.Client, target selfupdate.Target) (unfinished, err error) {
	prepared, err := updater.Prepare(ctx, target)
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	var said bytes.Buffer
	updater.TransitionStderr = &said
	unfinished, err = installRelease(context.WithoutCancel(ctx), updater, prepared)
	if err == nil {
		unfinished = withUnkept(unfinished, rememberLeft(version, prepared.Version()))
	}
	if text := bytes.TrimSpace(said.Bytes()); len(text) > 0 {
		if unfinished != nil {
			unfinished = fmt.Errorf("%w: %s", unfinished, text)
		}
		if err != nil {
			err = fmt.Errorf("%w: %s", err, text)
		}
	}
	return unfinished, err
}
