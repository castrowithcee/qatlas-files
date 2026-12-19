package tui

import (
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/formats"
)

// TestEveryFormatHasAGermanName keeps a new row of formats.Known from showing English text in the German interface.
func TestEveryFormatHasAGermanName(t *testing.T) {
	for _, row := range formats.Known {
		if holdsGerman[row.Format] == "" {
			t.Errorf("%s (%s) has no German name in holdsGerman", row.Format, row.Holds)
		}
	}
	known := map[string]bool{}
	for _, row := range formats.Known {
		known[row.Format] = true
	}
	for format := range holdsGerman {
		if !known[format] {
			t.Errorf("holdsGerman names %s, which formats.Known does not know", format)
		}
	}
}
