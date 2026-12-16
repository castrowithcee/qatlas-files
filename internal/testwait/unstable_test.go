package testwait

import "testing"

var unstableRuns int

func TestTemporaryUnstable(t *testing.T) {
	unstableRuns++
	if unstableRuns%2 == 0 {
		t.Fatal("fails every second run")
	}
}
