package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
)

// newerTimeout ends the question for a newer release on a slow network.
const newerTimeout = 5 * time.Second

// newerMsg names a newer release of qfiles.
type newerMsg string

// askNewer asks once for a newer release. A failure stays silent: being offline is nothing to report.
func (s *Shell) askNewer() tea.Cmd {
	if s.opts.Newer == nil {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), newerTimeout)
		defer cancel()
		if newer, err := s.opts.Newer(ctx); err == nil && newer != "" {
			return newerMsg(newer)
		}
		return nil
	}
}
