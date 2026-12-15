package transitions

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/transition"

	"github.com/castrowithcee/qatlas-files/internal/store"
)

func TestRunAppliesEachStepOnce(t *testing.T) {
	t.Setenv(store.DirEnv, t.TempDir())
	if err := Run(context.Background(), "v0.1.0", &bytes.Buffer{}); err != nil {
		t.Fatalf("empty register: %v", err)
	}
	applied := 0
	old := Register
	t.Cleanup(func() { Register = old })
	Register = []transition.Transition{{
		ID:    "v0.1.0-example",
		Done:  func(context.Context, transition.Host) (bool, error) { return false, nil },
		Apply: func(context.Context, transition.Host) error { applied++; return nil },
	}}
	var report bytes.Buffer
	for range 2 {
		if err := Run(context.Background(), "v0.1.0", &report); err != nil {
			t.Fatal(err)
		}
	}
	if applied != 1 || !strings.Contains(report.String(), "v0.1.0-example") {
		t.Fatalf("applied %d times, report %q", applied, report.String())
	}
}
