package cli

import (
	"fmt"

	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

func openUpdates() (*store.File[store.Updates], error) {
	dir, err := store.Dir()
	if err != nil {
		return nil, err
	}
	files, err := store.Open(dir)
	if err != nil {
		return nil, err
	}
	return files.Updates, nil
}

// loadUpdates is what the device remembers about updates. It is empty where the file cannot be read, so that an update
// is not held back for it and only stable releases are taken.
func loadUpdates() store.Updates {
	file, err := openUpdates()
	if err != nil {
		return store.Updates{}
	}
	updates, _, err := file.Load()
	if err != nil {
		return store.Updates{}
	}
	return updates
}

// skippedRelease is the release that a person left for an older one, which qfiles does not offer, or "".
func skippedRelease() string { return loadUpdates().Skipped }

// updateChannel is the channel the person chose for this device.
func updateChannel() selfupdate.Channel {
	if loadUpdates().ReleaseCandidates() {
		return selfupdate.ChannelPrerelease
	}
	return selfupdate.ChannelStable
}

// rememberLeft saves what an installation of installed, which left the release left, means for the skipped release.
// It runs once the installation is done, so that a failed one changes nothing. The older releases of qfiles do not
// know the file: they neither save nor clear it, which only keeps a release from being offered once.
func rememberLeft(left, installed string) error {
	file, err := openUpdates()
	if err == nil {
		var updates store.Updates
		if updates, _, err = file.Load(); err == nil {
			// A file nobody needs is not made.
			if next := nextSkipped(updates.Skipped, left, installed); next != updates.Skipped {
				err = file.Update(func(u *store.Updates) error { u.Skipped = next; return nil })
			}
		}
	}
	if err != nil {
		return fmt.Errorf("the release left behind could not be remembered: %w", err)
	}
	return nil
}

// nextSkipped is the skipped release after installed replaced left. A change to an older release skips the one left,
// unless a newer one is skipped already. Reaching the skipped release or a newer one ends the skip.
func nextSkipped(skipped, left, installed string) string {
	switch {
	case release.Compare(installed, left) < 0:
		if skipped == "" || release.Compare(left, skipped) > 0 {
			return left
		}
	case skipped != "" && release.Compare(installed, skipped) >= 0:
		return ""
	}
	return skipped
}
