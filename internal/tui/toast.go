package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// toastStep is how often a standing toast is drawn again, which moves its bar and takes it away at its end.
const toastStep = 100 * time.Millisecond

// toastTick is the message of that drawing.
type toastTick struct{}

func tickAfter(d time.Duration, msg tea.Msg) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

// Notify shows text in a toast, which fades by itself. An error is kept in the messages as well, so it can still be read
// afterwards. A warning that belongs to no page goes through Warn instead.
func (s *Shell) Notify(kind kit.MessageKind, text string) {
	s.message, s.notified = &kit.Message{Kind: kind, Text: text}, s.now()
	if kind == kit.MessageError {
		s.Report(kind, text)
	}
}

// Warn is Notify for a warning that belongs to no single page.
func (s *Shell) Warn(text string) {
	s.Notify(kit.MessageWarning, text)
	s.Report(kit.MessageWarning, text)
}

func (s *Shell) toast() kit.Toast {
	if s.message == nil {
		return kit.Toast{}
	}
	return kit.Toast{Kind: s.message.Kind, Text: s.message.Text, Shown: s.notified}
}

// nextTick asks for the next drawing while the screen shows a toast and none is on its way. The clock would not do: a toast
// whose time ends right after the drawing would stay.
func (s *Shell) nextTick() tea.Cmd {
	if s.ticking || !s.toasted {
		return nil
	}
	s.ticking = true
	return s.tick(toastStep, toastTick{})
}

// drawToast draws the toast over view, which may hold windows. The kit draws a toast only as part of a frame, so the
// card is cut out of one drawn with it and put over view.
func (s *Shell) drawToast(frame *kit.Frame, spec kit.FrameSpec, view string, targets []kit.Target) (string, []kit.Target) {
	spec.Toast, spec.Now = s.toast(), s.now()
	s.toasted = spec.Toast.Active(spec.Now)
	if !s.toasted {
		return view, targets
	}
	with, found := frame.Render(s.styles, spec)
	for _, t := range found {
		if t.Item != kit.ItemToast {
			continue
		}
		rows, card := strings.Split(view, "\n"), strings.Split(with, "\n")
		for y := t.Rect.Y; y < t.Rect.Y+t.Rect.Height && y < len(rows) && y < len(card); y++ {
			rows[y] = splice(rows[y], ansi.Cut(card[y], t.Rect.X, t.Rect.X+t.Rect.Width), t.Rect.X, t.Rect.Width)
		}
		return strings.Join(rows, "\n"), append(targets, t)
	}
	return view, targets
}

// splice puts part, width cells wide, over row from cell x on.
func splice(row, part string, x, width int) string {
	left := ansi.Truncate(row, x, "")
	gap := strings.Repeat(" ", max(x-ansi.StringWidth(left), 0))
	if strings.Contains(left, "\x1b") {
		gap = "\x1b[m" + gap
	}
	return left + gap + part + ansi.TruncateLeft(row, x+width, "")
}
