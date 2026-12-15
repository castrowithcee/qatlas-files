package tui

import kit "github.com/castrowithcee/qatlas-kit/tui"

// Commands are the entries of the command search.
func Commands(s *Shell) []kit.Command { return s.commands() }
