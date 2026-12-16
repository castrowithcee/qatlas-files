package main

import (
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// area is one of the navigation with a text only its page shows.
type area struct{ name, german, key, command, shows string }

var areasOfNavigation = []area{
	{"Files", "Dateien", "f", "files", "This folder is empty."},
	{"Hosts", "Hosts", "h", "hosts", "SSH configuration"},
	{"Jobs", "Aufträge", "j", "jobs", "No job ran yet."},
	{"Trash", "Papierkorb", "t", "trash", "Trash: this device"},
	{"Unsaved", "Ungesichert", "u", "unsaved changes", "These changes were not saved"},
	{"Vault", "Tresor", "v", "vault", "creates the vault"},
	{"Settings", "Einstellungen", "s", "settings", "Standard editor"},
}

func navigationLine(s *tuitest.Screen) string { return strings.Split(s.Text(), "\n")[1] }

func TestEveryAreaByClickMenuAndCommand(t *testing.T) {
	for _, way := range []string{"click", "menu", "command"} {
		s, _ := startAll(t, 120, 30)
		s.Has("This folder is empty.")
		for _, a := range append(areasOfNavigation[1:], areasOfNavigation[0]) {
			switch way {
			case "click":
				s.ClickArea(a.name)
			case "menu":
				s.Press("m")
				s.Has("All areas")
				s.Press(a.key)
			case "command":
				s.Command(a.command)
			}
			s.Drain()
			s.Has(a.shows)
			if !strings.Contains(navigationLine(s), "["+a.name) {
				t.Errorf("%s: %s is not the active area:\n%s", way, a.name, s.Text())
			}
			if tabs := strings.Contains(s.Text(), "×]"); tabs != (a.name == "Files") {
				t.Errorf("%s: tabs show in %s: %v\n%s", way, a.name, tabs, s.Text())
			}
		}
	}
}

func TestNavigationAtEveryWidth(t *testing.T) {
	for width := 40; width <= 160; width += 20 {
		s, _ := startAll(t, width, 24)
		for _, german := range []bool{false, true} {
			if german {
				s.Command("language")
			}
			for _, a := range areasOfNavigation {
				name := a.name
				if german {
					name = a.german
				}
				s.Press("m")
				s.Has(name)
				s.Press(a.key)
				s.Drain()
				line := navigationLine(s)
				if !strings.Contains(line, name) {
					t.Errorf("%d: the navigation hides %s: %q", width, name, line)
				}
			}
		}
	}
}

func TestBackLeadsWhereOneCameFrom(t *testing.T) {
	s, _ := startAll(t, 120, 30)
	at := func(want string) {
		t.Helper()
		s.Drain()
		if line := navigationLine(s); !strings.Contains(line, "["+want+"]") {
			t.Errorf("want %s: %q", want, line)
		}
	}
	s.Click("Jobs")
	s.Press("m", "v", "m", "j")
	at("Jobs")
	s.Press("/", "x", "esc")
	at("Jobs")
	s.Press("esc")
	at("Vault")
	s.Press("esc")
	at("Files")
	s.Press("esc")
	at("Files")
	s.Click("Trash")
	s.Click("esc")
	at("Files")
	s.Press("H", "J", "D", "V", "Y", ",")
	at("Files")
	// What is open on a page closes first.
	s.Press("m", "s", "enter", "esc")
	at("Settings")
	s.Press("esc")
	at("Files")
}

func TestTabsOutliveTheChangeOfTheArea(t *testing.T) {
	s, _ := startAll(t, 120, 30)
	s.Press("f7")
	s.Type("draft")
	s.Press("enter")
	s.WaitFor("new file")
	s.Type("unsaved words")
	for _, a := range areasOfNavigation[1:] {
		s.Click(a.name)
		s.Lacks("unsaved words")
	}
	s.ClickArea("Files")
	s.Has("unsaved words", "draft ●")
	s.Click("Jobs")
	s.Press("q")
	s.Has("draft (this device)")
}

func TestLeavingChangedSettingsAsks(t *testing.T) {
	ways := map[string]func(*tuitest.Screen){
		"esc":   func(s *tuitest.Screen) { s.Press("esc") },
		"click": func(s *tuitest.Screen) { s.Click("Jobs") },
		"open": func(s *tuitest.Screen) {
			s.Press("o")
			s.Type("nowhere")
			s.Press("esc", "esc")
			s.ClickArea("Files")
		},
	}
	for name, way := range ways {
		s, _ := startAll(t, 120, 30)
		s.Click("Settings")
		s.Press("right")
		way(s)
		s.Has("Settings has unsaved changes. Discard them?")
		s.Press("esc")
		if !strings.Contains(navigationLine(s), "[Settings]") {
			t.Errorf("%s: a no leaves the settings", name)
		}
		way(s)
		s.Press("y")
		if strings.Contains(navigationLine(s), "[Settings]") {
			t.Errorf("%s: a yes stays in the settings", name)
		}
	}
}
