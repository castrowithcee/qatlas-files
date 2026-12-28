package main

import (
	"context"
	"errors"

	"github.com/castrowithcee/qatlas-files/internal/cli"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// changeVersion hands "change version" of the command line to the interface.
func changeVersion() func(context.Context) (tui.VersionList, error) {
	list := cli.ChangeVersion()
	return func(ctx context.Context) (tui.VersionList, error) {
		found, err := list(ctx)
		if err != nil {
			return tui.VersionList{}, versionError(err)
		}
		out := tui.VersionList{Entries: make([]tui.VersionEntry, len(found.Entries))}
		for i, e := range found.Entries {
			out.Entries[i] = tui.VersionEntry(e)
		}
		out.Choose = func(ctx context.Context, version string) (tui.Change, error) {
			c, err := found.Choose(ctx, version)
			if err != nil {
				return tui.Change{}, versionError(err)
			}
			return tui.Change{Installed: c.Installed, Version: c.Version, Older: c.Older, Prerelease: c.Prerelease, Others: c.Others,
				Unreadable: unreadable(c.Unreadable), Loses: unreadable(c.Loses), Install: c.Install}, nil
		}
		return out, nil
	}
}

func unreadable(all []cli.Unreadable) []tui.Unreadable {
	var out []tui.Unreadable
	for _, u := range all {
		out = append(out, tui.Unreadable(u))
	}
	return out
}

// asKnown is an error of the command line that also counts as the sentinel of the interface, without saying it twice.
type asKnown struct {
	error
	as error
}

func (e asKnown) Unwrap() error        { return e.error }
func (e asKnown) Is(target error) bool { return target == e.as }

// versionError gives an error of the command line the sentinel that the interface knows.
func versionError(err error) error {
	switch {
	case errors.Is(err, cli.ErrDevelopmentBuild):
		return asKnown{err, tui.ErrDevelopmentBuild}
	case errors.Is(err, cli.ErrNoNetwork):
		return asKnown{err, tui.ErrNoNetwork}
	}
	return err
}
