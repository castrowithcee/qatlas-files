// Package transitions brings the stored state of an earlier release of qfiles to the running one.
package transitions

import (
	"context"
	"io"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/transition"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Register lists the steps in the order they run. A released step keeps its ID and meaning for good. It is empty
// until a release changes stored state.
var Register []transition.Transition

// Run runs every step that the log on this device does not name yet. version is recorded with each step, report
// receives one line per step.
func Run(ctx context.Context, version string, report io.Writer) error {
	dir, err := store.Dir()
	if err != nil {
		return err
	}
	dir = filepath.Join(store.LocalDir(dir), "transitions")
	return transition.Run(ctx, Register, transition.Options{
		Log:     filepath.Join(dir, "log.json"),
		Backups: filepath.Join(dir, "backups"),
		Version: version,
		Report:  report,
	})
}
