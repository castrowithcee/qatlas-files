package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-files/internal/formats"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// rollbackReport finds what the release target cannot read of the data on this device. Where the data cannot be
// examined, nothing about the change is known.
func rollbackReport(target string) (formats.Report, error) {
	dir, err := store.Dir()
	if err != nil {
		return formats.Report{}, fmt.Errorf("find the data of qfiles: %w", err)
	}
	return formats.Check(dir, target)
}

// planChange examines a change to an older release. A newer one reads everything an older one wrote.
func planChange(target selfupdate.Target) (formats.Report, error) {
	if !target.Older {
		return formats.Report{}, nil
	}
	return rollbackReport(target.Version)
}

// validateRollback is the last check before the program is replaced by an older one: the data may have changed since
// the question.
func validateRollback(_ context.Context, p *selfupdate.Prepared) error {
	report, err := rollbackReport(p.Version())
	if err != nil {
		return err
	}
	return lossError(p.Version(), report.Lost)
}

// lossError is nil without data to lose, else it names what the release would lose.
func lossError(target string, lost []formats.Finding) error {
	if len(lost) == 0 {
		return nil
	}
	return fmt.Errorf("%s would lose %s; the installation is unchanged", named(target), holds(lost))
}

// holds names the data of findings in one phrase.
func holds(findings []formats.Finding) string {
	var names []string
	for _, f := range findings {
		names = append(names, f.Holds)
	}
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}
