package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Copy hands text to the clipboard of the terminal, also from a remote host and from inside tmux.
func (s *Shell) Copy(text string) tea.Cmd {
	s.keepCopy(text)
	s.Notify(kit.MessageStatus, s.text.Lookup(kit.TextCopyHandedOver))
	return tea.Raw(clipboardSequence(text, s.term.Tmux))
}

// Copied is what Copy or a text field took last, for a field that pastes it.
func (s *Shell) Copied() string { return s.keys.Copied() }

// keyTables are all tables parts of the kit read. Each remembers for its own text fields what was copied last.
func (s *Shell) keyTables() []*kit.Keymap {
	out := []*kit.Keymap{s.keys}
	for _, keys := range s.keysWith {
		out = append(out, keys)
	}
	if o, ok := s.top().(actionsOverlay); ok && !slices.Contains(out, o.keys) {
		out = append(out, o.keys)
	}
	return out
}

// keepCopy makes text what the next paste inserts, wherever that is.
func (s *Shell) keepCopy(text string) {
	for _, keys := range s.keyTables() {
		keys.KeepCopy(text)
	}
}

// takeCopy returns what a text field has just copied or cut.
func (s *Shell) takeCopy() (string, bool) {
	for _, keys := range s.keyTables() {
		if text, ok := keys.TakeCopy(); ok {
			return text, true
		}
	}
	return "", false
}
