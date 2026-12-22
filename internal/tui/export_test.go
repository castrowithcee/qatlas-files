package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// Commands are the entries of the command search.
func Commands(s *Shell) []kit.Command {
	out, _ := s.commands()
	return out
}

// OpenDialog is the dialog of the first prompt.
func OpenDialog(s *Shell) *kit.Dialog { return s.asks[0].dialog }
