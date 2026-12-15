package search

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textContentName       kit.TextID = "grep.name"
	textContentTab        kit.TextID = "grep.tab"
	textContent           kit.TextID = "grep.find"
	textExplainContent    kit.TextID = "grep.explain.find"
	textExplainAgain      kit.TextID = "grep.explain.again"
	textContentTitle      kit.TextID = "grep.title"
	textContentText       kit.TextID = "grep.text"
	textContentNames      kit.TextID = "grep.names"
	textNamesHint         kit.TextID = "grep.names.hint"
	textContentOptions    kit.TextID = "grep.options"
	textRegexp            kit.TextID = "grep.regexp"
	textCase              kit.TextID = "grep.case"
	textWord              kit.TextID = "grep.word"
	textNoText            kit.TextID = "grep.notext"
	textWrongNames        kit.TextID = "grep.wrongnames"
	textSyntax            kit.TextID = "grep.syntax"
	textNoTool            kit.TextID = "grep.notool"
	textNothingAsked      kit.TextID = "grep.nothing"
	textMatches           kit.TextID = "grep.matches"
	textListing           kit.TextID = "grep.listing"
	textSearching         kit.TextID = "grep.searching"
	textSearched          kit.TextID = "grep.searched"
	textWithTool          kit.TextID = "grep.with"
	textContentStopped    kit.TextID = "grep.stopped"
	textFull              kit.TextID = "grep.full"
	textContentBroken     kit.TextID = "grep.broken"
	textContentUnreadable kit.TextID = "grep.unreadable"
	textLongLines         kit.TextID = "grep.longlines"
)

func contentTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{i18n.English: contentEnglish(), i18n.German: contentGerman()}
}

func contentEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textContentName:       "text search",
		textContentTab:        "“%s”",
		textContent:           "find text",
		textExplainContent:    "Finds text in the files below this folder.",
		textExplainAgain:      "Searches once more.",
		textContentTitle:      "Find text in files",
		textContentText:       "Text",
		textContentNames:      "Only in files",
		textNamesHint:         "Patterns such as *.conf !old*. Empty means all files.",
		textContentOptions:    "Options",
		textRegexp:            "regular expression",
		textCase:              "match case",
		textWord:              "whole words",
		textNoText:            "Type what to look for.",
		textWrongNames:        "This is no valid pattern.",
		textSyntax:            "The expression is not valid: %s",
		textNoTool:            "This host cannot search. It has to have rg or grep and to let qfiles run commands.",
		textNothingAsked:      "nothing searched yet",
		textMatches:           "matches: %d in files: %d",
		textListing:           "reading the folder",
		textSearching:         "searching, files: %d",
		textSearched:          "searched files: %d",
		textWithTool:          "with %s",
		textContentStopped:    "stopped, not everything was searched",
		textFull:              "too many matches, the search has stopped",
		textContentBroken:     "the search broke off: %s",
		textContentUnreadable: "not readable: %d",
		textLongLines:         "lines too long: %d",
	}
}

func contentGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textContentName:       "Textsuche",
		textContentTab:        "„%s“",
		textContent:           "Text suchen",
		textExplainContent:    "Findet Text in den Dateien unter diesem Ordner.",
		textExplainAgain:      "Sucht noch einmal.",
		textContentTitle:      "Text in Dateien suchen",
		textContentText:       "Text",
		textContentNames:      "Nur in Dateien",
		textNamesHint:         "Muster wie *.conf !alt*. Leer heißt alle Dateien.",
		textContentOptions:    "Optionen",
		textRegexp:            "regulärer Ausdruck",
		textCase:              "Groß und klein",
		textWord:              "ganze Wörter",
		textNoText:            "Gib ein, wonach qfiles suchen soll.",
		textWrongNames:        "Das ist kein gültiges Muster.",
		textSyntax:            "Der Ausdruck ist nicht gültig: %s",
		textNoTool:            "Dieser Host kann nicht suchen. Er braucht dafür rg oder grep und muss Befehle zulassen.",
		textNothingAsked:      "noch nichts gesucht",
		textMatches:           "Treffer: %d in Dateien: %d",
		textListing:           "liest den Ordner",
		textSearching:         "sucht, Dateien: %d",
		textSearched:          "durchsuchte Dateien: %d",
		textWithTool:          "mit %s",
		textContentStopped:    "abgebrochen, nicht alles ist durchsucht",
		textFull:              "zu viele Treffer, die Suche hat angehalten",
		textContentBroken:     "die Suche ist abgebrochen: %s",
		textContentUnreadable: "nicht lesbar: %d",
		textLongLines:         "zu lange Zeilen: %d",
	}
}
