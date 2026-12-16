package main

import "testing"

// TestHelpOverAWindowShowsItsPage opens f9 over a form, a dialog that takes text and a question: each shows the page that
// explains it, and closing it leads back to the window with everything typed.
func TestHelpOverAWindowShowsItsPage(t *testing.T) {
	s, _ := startAll(t, 120, 40)

	s.Press("n")
	s.Type("draft.txt")
	s.Has("draft.txt")
	s.Press("f9")
	s.Has("Creating, copying and moving", "The forms")
	s.Lacks("draft.txt")
	s.Press("esc")
	s.Has("draft.txt")
	s.Press("esc")

	s.Click("Hosts")
	s.Press("n")
	s.Type("me@elsewhere")
	s.Press("f9")
	s.Has("Remote hosts", "A name that is no host is refused")
	s.Press("esc")
	s.Has("me@elsewhere")
	s.Press("esc")

	s.Click("Settings")
	s.Press("right")
	s.Click("Jobs")
	s.Has("Settings has unsaved changes. Discard them?")
	s.Press("f9")
	s.Has("Tabs", "Discarding changes")
	s.Press("esc")
	s.Has("Settings has unsaved changes. Discard them?")
}
