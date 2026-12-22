package commands

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	"github.com/castrowithcee/qatlas-kit/snippets"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// tool is the name of qfiles in the keys of a snippet, which holds one for each tool.
const tool = "qfiles"

// withKeyTexts adds the texts of the keys of the snippets.
func withKeyTexts(texts i18n.Catalogs[kit.TextID]) i18n.Catalogs[kit.TextID] {
	maps.Copy(texts[i18n.English], map[kit.TextID]string{
		textKeyTag: "key %s", textKeyOfSnippet: "The key %s belongs to the snippet %s.",
		textKeysTitle: "Snippet keys", textKeysRefused: "These snippets have no key. They stay in the list.",
		textKeyGone:    "The snippet %s no longer has this key.",
		textKeyUnread:  "The snippets cannot be read: %s",
		textKeyNotHere: "The snippet %s does not fit the selected entries.",
	})
	maps.Copy(texts[i18n.German], map[kit.TextID]string{
		textKeyTag: "Taste %s", textKeyOfSnippet: "Die Taste %s gehört zum Snippet %s.",
		textKeysTitle: "Tasten der Snippets", textKeysRefused: "Diese Snippets haben keine Taste. Sie bleiben in der Liste.",
		textKeyGone:    "Das Snippet %s hat diese Taste nicht mehr.",
		textKeyUnread:  "Die Snippets sind nicht lesbar: %s",
		textKeyNotHere: "Das Snippet %s passt nicht zu den ausgewählten Einträgen.",
	})
	return texts
}

// normalKey spells key as a key press does: a single character keeps its case, a name is lower case.
func normalKey(key string) string {
	key = strings.TrimSpace(key)
	if utf8.RuneCountInString(key) > 1 {
		key = strings.ToLower(key)
	}
	return key
}

// keyProblem says why the snippet called name cannot have key, or "". Another snippet of all holds its own key.
func (a *area) keyProblem(name, key string) string {
	if why := a.shell.KeyTaken(key); why != "" {
		return why
	}
	all, err := a.load()
	if err != nil {
		return "" // the collection refuses the write with its reason
	}
	for _, s := range all {
		if s.Name != name && normalKey(s.Keys[tool]) == key {
			return a.text(textKeyOfSnippet, a.shell.Keys(tui.FormPage).KeyNameLabel(key), s.Name)
		}
	}
	return ""
}

// assign gives the snippets of all their keys and returns a line for each that cannot have its own. The first in the
// file keeps a key that two hold.
func (a *area) assign(all []snippets.Snippet) (refused []string) {
	a.keys, a.keyOf = nil, map[string]string{}
	holder := map[string]string{}
	for _, s := range all {
		key := normalKey(s.Keys[tool])
		if key == "" {
			continue
		}
		why := a.shell.KeyTaken(key)
		if other, ok := holder[key]; why == "" && ok {
			why = a.text(textKeyOfSnippet, a.shell.Keys(tui.FormPage).KeyNameLabel(key), other)
		}
		if why != "" {
			refused = append(refused, s.Name+": "+why)
			continue
		}
		holder[key], a.keyOf[s.Name] = s.Name, key
		name := s.Name
		a.keys = append(a.keys, tui.Shortcut{Key: key, Name: name,
			Run: func(t tui.Tab) tea.Cmd { return a.byKey(t, name, key) }})
	}
	return refused
}

// startKeys reads the keys once. A collection that cannot be read says so in the list.
func (a *area) startKeys() tea.Cmd {
	all, err := a.load()
	if err != nil {
		return nil
	}
	refused := a.assign(all)
	if len(refused) == 0 {
		return nil
	}
	return a.shell.Confirm(tui.Prompt{Screen: "snippets", Title: textKeysTitle, Question: a.text(textKeysRefused),
		Details: refused, Notice: true}, func() tea.Cmd { return nil })
}

// byKey takes the snippet called name as a choice in the list would. It reads it anew, so that a key never runs a
// command the collection no longer holds.
func (a *area) byKey(t tui.Tab, name, key string) tea.Cmd {
	all, err := a.load()
	if err != nil {
		a.shell.Notify(kit.MessageError, a.text(textKeyUnread, err.Error()))
		return nil
	}
	i := slices.IndexFunc(all, func(s snippets.Snippet) bool { return s.Name == name })
	if i < 0 || normalKey(all[i].Keys[tool]) != key {
		a.shell.Notify(kit.MessageWarning, a.text(textKeyGone, name))
		return nil
	}
	at, _ := workplace(t)
	if !offered(fitting(all, at.Selected)[i]) {
		a.shell.Notify(kit.MessageWarning, a.text(textKeyNotHere, name))
		return nil
	}
	return a.pick(t, all, nil, name)
}
