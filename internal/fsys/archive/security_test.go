package archive_test

import (
	"errors"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// TestSecurity wants the rights of the archive itself and none of what it holds.
func TestSecurity(t *testing.T) {
	h := newHost(t, "a.zip", formats[".zip"](t, entry{name: "file", content: "x"}))
	h.mem.Windows = true
	was, err := h.files.Security(t.Context(), h.path)
	must(t, err)
	now := was
	now.Attributes = fsys.HiddenEntry
	must(t, h.files.SetSecurity(t.Context(), h.path, was, now))
	_, read := h.files.Security(t.Context(), h.path+"/file")
	for _, err := range []error{read, h.files.SetSecurity(t.Context(), h.path+"/file", was, now)} {
		if !errors.Is(err, fsys.ErrUnsupported) {
			t.Errorf("got %v", err)
		}
	}
}
