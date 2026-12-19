package first

import (
	"runtime"
	"testing"
)

func TestMarked(t *testing.T) {
	if Marked(nil) || Marked([]string{"--help"}) || Marked([]string{"x", Mark}) {
		t.Error("another start counts as one with more rights")
	}
	if Marked([]string{Mark}) != (runtime.GOOS == "windows") {
		t.Error("the start counts on the wrong system")
	}
}
