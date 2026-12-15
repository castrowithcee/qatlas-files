package tui_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func TestNewerReleaseIsShownUntilTheEnd(t *testing.T) {
	for _, c := range []struct {
		width  int
		answer string
		err    error
		want   string
	}{
		{100, "v0.2.0", nil, "v0.2.0 is out: qfiles update"},
		{80, "v0.2.0", nil, "v0.2.0 is out: qfiles update"},
		{100, "", nil, ""},
		{100, "v0.2.0", errors.New("offline"), ""},
	} {
		s, _ := start(t, tuitest.Plain, c.width, 24, tui.Options{Newer: func(context.Context) (string, error) { return c.answer, c.err }})
		s.Press("down")
		if c.want == "" && strings.Contains(s.Text(), "v0.2.0") || !strings.Contains(s.Text(), c.want) {
			t.Errorf("%d columns, %q, %v: want %q in\n%s", c.width, c.answer, c.err, c.want, s.Text())
		}
	}
}
