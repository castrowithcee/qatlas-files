package cli

import (
	"fmt"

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

// skippedRelease is the release that a person left for an older one, which qfiles does not offer. It is "" where there
// is none and where the file cannot be read, so that an update is not held back for it.
func skippedRelease() string {
	file, err := openUpdates()
	if err != nil {
		return ""
	}
	updates, _, err := file.Load()
	if err != nil {
		return ""
	}
	return updates.Skipped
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
