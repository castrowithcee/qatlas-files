package commands

import (
	"io"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"
)

// The keys and texts of the picker without the interface fit together, the words filter, and leaving returns nothing.
func TestPick(t *testing.T) {
	all := []snippets.Snippet{{Name: "alpha", Command: "echo a"}, {Name: "beta", Command: "echo b"}}
	for _, c := range []struct {
		input, line string
		chosen      bool
	}{{"\r\r", "echo b", true}, {"\x03", "", false}} {
		line, chosen, err := Pick(strings.NewReader(c.input), io.Discard, []string{"TERM=xterm"}, all, nil, "bet")
		if err != nil || line != c.line || chosen != c.chosen {
			t.Errorf("%q: %q %v %v", c.input, line, chosen, err)
		}
	}
}
