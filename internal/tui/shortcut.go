package tui

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Shortcut is a key of the person's own, such as that of a stored command. It works in the folder tabs, and like an
// action that writes not in an archive. It is no action of the key table, which therefore always wins: see KeyTaken.
type Shortcut struct {
	// Key is a key name as kit.KeyName returns it.
	Key, Name string
	Run       func(Tab) tea.Cmd
	// Fits, where not nil, says whether the key acts in that folder.
	Fits func(Workplace) bool
}

const (
	textShortcut        kit.TextID = "shortcut.name"
	textExplainShortcut kit.TextID = "shortcut.explain"
	textKeyHeld         kit.TextID = "shortcut.held"
	textKeyReserved     kit.TextID = "shortcut.reserved"
	textKeyUnusable     kit.TextID = "shortcut.unusable"
)

// shortcutID starts the action ID a shortcut has in the action overview, followed by its place.
const shortcutID = "shortcut."

func shortcutTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textShortcut: "snippet", textExplainShortcut: "Runs this snippet in this folder.",
			textKeyHeld: "The key %s belongs to the action %s.", textKeyReserved: "The key %s is reserved for %s.",
			textKeyUnusable: "%s is a key that cannot be used.",
		},
		i18n.German: {
			textShortcut: "Snippet", textExplainShortcut: "Führt dieses Snippet in diesem Ordner aus.",
			textKeyHeld: "Die Taste %s gehört zur Aktion %s.", textKeyReserved: "Die Taste %s ist reserviert für %s.",
			textKeyUnusable: "Die Taste %s kann nicht belegt werden.",
		},
	}
}

// KeyTaken says why key can be no Shortcut, or "". Every action of every page holds its keys, and the rules of the kit
// refuse the rest.
func (s *Shell) KeyTaken(key string) string {
	label := s.keys.KeyNameLabel(key)
	for _, a := range s.keys.Actions() {
		if slices.Contains(s.keys.Keys(a.ID), key) {
			return s.text.Lookup(textKeyHeld, label, s.text.Lookup(a.Help))
		}
	}
	// The table need not hold every standard action of the kit.
	for _, a := range kit.StandardActions() {
		if slices.Contains(a.DefaultKeys, key) {
			return s.text.Lookup(textKeyReserved, label, s.text.Lookup(a.Help))
		}
	}
	if _, err := kit.NewKeymap(append(s.keys.Actions(), shortcutAction(shortcutID+"0", key)), s.term.Charset); err != nil {
		return s.text.Lookup(textKeyUnusable, label)
	}
	return ""
}

func shortcutAction(id, key string) kit.Action {
	a := kit.Action{ID: kit.ActionID(id), Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: textShortcut,
		Explain: textExplainShortcut}
	if utf8.RuneCountInString(key) > 1 {
		// The kit checks the name of a key only for a binding a person may change.
		a.Level, a.Rebind = kit.LevelGlobal, kit.RebindReplace
	}
	return a
}

// shortcuts are those that act in the active tab.
func (s *Shell) shortcuts() []Shortcut {
	w, ok := s.Active().(Worker)
	if !ok {
		return nil
	}
	at, ok := w.Workplace()
	if !ok {
		return nil
	}
	var out []Shortcut
	for _, source := range s.shortcutSources {
		for _, c := range source() {
			if c.Fits == nil || c.Fits(at) {
				out = append(out, c)
			}
		}
	}
	return out
}

// shortcutFor is the ID of the shortcut that msg presses.
func (s *Shell) shortcutFor(msg tea.KeyPressMsg) (kit.ActionID, bool) {
	name := kit.KeyName(msg)
	if s.input() == kit.InputText && (msg.Text != "" || utf8.RuneCountInString(name) == 1) {
		return "", false
	}
	i := slices.IndexFunc(s.shortcuts(), func(c Shortcut) bool { return c.Key == name })
	return kit.ActionID(shortcutID + strconv.Itoa(i)), i >= 0
}

// runShortcut runs the shortcut with the action ID id and reports whether there is one.
func (s *Shell) runShortcut(id kit.ActionID) (tea.Cmd, bool) {
	place, ok := strings.CutPrefix(string(id), shortcutID)
	i, err := strconv.Atoi(place)
	all := s.shortcuts()
	if !ok || err != nil || i < 0 || i >= len(all) {
		return nil, false
	}
	if r, ok := s.Active().(ReadOnly); ok && r.ReadOnly() {
		s.Notify(kit.MessageWarning, s.text.Lookup(TextArchive))
		return nil, true
	}
	return all[i].Run(s.Active()), true
}

// shortcutRows adds the shortcuts of the active tab to keys, for the action overview.
func (s *Shell) shortcutRows(keys *kit.Keymap) (*kit.Keymap, []kit.ActionOverviewRow, error) {
	all := s.shortcuts()
	if len(all) == 0 {
		return keys, nil, nil
	}
	table, kind := s.keys.Actions(), string(s.activeKind())
	var rows []kit.ActionOverviewRow
	for i, c := range all {
		a := shortcutAction(shortcutID+strconv.Itoa(i), c.Key)
		a.Pages = []string{kind}
		table = append(table, a)
		// The kit draws an ID without a text as it is.
		rows = append(rows, kit.ActionOverviewRow{Action: a.ID, Name: kit.TextID(c.Name)})
	}
	with, err := kit.NewKeymap(table, s.term.Charset)
	if err != nil {
		return nil, nil, err
	}
	return with.Page(kind), rows, nil
}
