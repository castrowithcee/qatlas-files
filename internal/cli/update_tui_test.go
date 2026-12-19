package cli

import (
	"errors"
	"testing"
)

// TestOnlyAMemoryFailureIsUnkept keeps "update migrate" as the advice wherever data was not taken over.
func TestOnlyAMemoryFailureIsUnkept(t *testing.T) {
	disk, transitions := errors.New("disk full"), errors.New("transition failed")
	if _, ok := withUnkept(nil, disk).(interface{ Unkept() }); !ok {
		t.Error("a failed memory alone is not marked")
	}
	if got := withUnkept(transitions, disk); !errors.Is(got, transitions) || !errors.Is(got, disk) {
		t.Errorf("both failures must stay in %v", got)
	} else if _, ok := got.(interface{ Unkept() }); ok {
		t.Error("data that was not taken over must not be marked")
	}
	if withUnkept(transitions, nil) != transitions || withUnkept(nil, nil) != nil {
		t.Error("without a failed memory nothing changes")
	}
}
