package admin

import (
	"errors"
	"testing"
)

func TestInvitation(t *testing.T) {
	want := invitation{name: "ABC", pid: 4711, born: 1_700_000_000_123_456_700, user: "S-1-5-21-1", key: 128}
	if got, err := invited(want.args()); err != nil || got != want {
		t.Errorf("got %+v, %v", got, err)
	}
	for i, wrong := range map[int][]string{0: {"", "--files"}, 1: {"", "a", `A\B`, "A/B", "A.", "A B"}, 2: {"", "0", "-1", "4294967296", "x"}, 3: {"", "0", "-1", "x"}, 4: {""}, 5: {"", "0", "-1", "4294967295", "x"}} {
		for _, text := range wrong {
			args := want.args()
			args[i] = text
			if got, err := invited(args); !errors.Is(err, errInvitation) {
				t.Errorf("%q gives %+v, %v", args, got, err)
			}
		}
	}
	for _, args := range [][]string{nil, want.args()[:5], append(want.args(), "more")} {
		if _, err := invited(args); !errors.Is(err, errInvitation) {
			t.Errorf("%q: %v", args, err)
		}
	}
}
