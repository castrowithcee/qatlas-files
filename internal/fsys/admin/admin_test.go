package admin

import (
	"errors"
	"runtime"
	"slices"
	"testing"
)

func TestInvitation(t *testing.T) {
	want := invitation{name: "ABC", pid: 4711, user: "S-1-5-21-1", key: 128}
	if got, err := invited(want.args()); err != nil || got != want {
		t.Errorf("got %+v, %v", got, err)
	}
	for i, wrong := range map[int][]string{0: {"", "--files"}, 1: {""}, 2: {"", "0", "-1", "4294967296", "x"}, 3: {""}, 4: {"", "0", "-1", "4294967295", "x"}} {
		for _, text := range wrong {
			args := want.args()
			args[i] = text
			if got, err := invited(args); !errors.Is(err, errInvitation) {
				t.Errorf("%q gives %+v, %v", args, got, err)
			}
		}
	}
	for _, args := range [][]string{nil, want.args()[:4], append(want.args(), "more")} {
		if _, err := invited(args); !errors.Is(err, errInvitation) {
			t.Errorf("%q: %v", args, err)
		}
	}
}

func TestServing(t *testing.T) {
	if Serving(nil) || Serving([]string{"--help"}) || Serving(slices.Insert(invitation{}.args(), 0, "x")) {
		t.Error("another start counts as one for this")
	}
	if Serving([]string{mark}) != (runtime.GOOS == "windows") {
		t.Error("the start counts on the wrong system")
	}
}
