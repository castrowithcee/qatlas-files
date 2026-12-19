package rename

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textTitle       kit.TextID = "rename.title"
	textExplainSave kit.TextID = "rename.explain.save"
	textOpening     kit.TextID = "rename.opening"
	textNotOpen     kit.TextID = "rename.notopen"
	textChecking    kit.TextID = "rename.checking"
	textWas         kit.TextID = "rename.was"
	textTyped       kit.TextID = "rename.typed"
	textNoChange    kit.TextID = "rename.nochange"
	textLines       kit.TextID = "rename.lines"
	textLine        kit.TextID = "rename.line"
	textTwice       kit.TextID = "rename.twice"
	textControl     kit.TextID = "rename.control"
	textMore        kit.TextID = "rename.more"
	textAsk         kit.TextID = "rename.ask"
	textThen        kit.TextID = "rename.then"
	textJob         kit.TextID = "rename.job"
	textFailedTitle kit.TextID = "rename.failed.title"
	textFailed      kit.TextID = "rename.failed"
	textDone        kit.TextID = "rename.done"
	textChanged     kit.TextID = "rename.changed"
)

func catalogs() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textTitle:       "Rename entries",
			textExplainSave: "Checks the names, shows what changes and renames after a yes.",
			textOpening:     "Reading the names on %s …",
			textNotOpen:     "The list is not open.",
			textChecking:    "Checking the names …",
			textWas:         "was %s",
			textTyped:       "The names changed during the check. Start it again.",
			textNoChange:    "No name is different.",
			textLines:       "Lines: %d, entries: %d. Each entry needs its own line.",
			textLine:        "Line %d: %s",
			textTwice:       "Line %d has this name as well.",
			textControl:     "A tab or another control character cannot stand here.",
			textMore:        "and %d more",
			textAsk:         "Give these entries new names? Entries: %d",
			textThen:        "Nothing is replaced, and one undo brings all old names back.",
			textJob:         "Rename %d entries",
			textFailedTitle: "Not everything is renamed",
			textFailed:      "Some entries did not get their new name. The area Jobs can try them again, and undo brings all old names back.",
			textDone:        "Renamed: %d",
			textChanged:     "Something else changed it meanwhile.",
		},
		i18n.German: {
			textTitle:       "Einträge umbenennen",
			textExplainSave: "Prüft die Namen, zeigt die Änderungen und benennt nach einem Ja um.",
			textOpening:     "Namen auf %s werden gelesen …",
			textNotOpen:     "Die Liste ist nicht offen.",
			textChecking:    "Namen werden geprüft …",
			textWas:         "vorher %s",
			textTyped:       "Die Namen haben sich während der Prüfung geändert. Starte sie neu.",
			textNoChange:    "Kein Name ist anders.",
			textLines:       "Zeilen: %d, Einträge: %d. Jeder Eintrag braucht seine eigene Zeile.",
			textLine:        "Zeile %d: %s",
			textTwice:       "Zeile %d hat diesen Namen auch.",
			textControl:     "Ein Tabulator oder anderes Steuerzeichen kann hier nicht stehen.",
			textMore:        "und %d weitere",
			textAsk:         "Diesen Einträgen neue Namen geben? Einträge: %d",
			textThen:        "Nichts wird ersetzt, und einmal Rückgängig bringt alle alten Namen zurück.",
			textJob:         "%d Einträge umbenennen",
			textFailedTitle: "Nicht alles ist umbenannt",
			textFailed:      "Einige Einträge haben ihren neuen Namen nicht bekommen. Der Bereich Aufträge kann es erneut versuchen, und Rückgängig bringt alle alten Namen zurück.",
			textDone:        "Umbenannt: %d",
			textChanged:     "Etwas anderes hat den Inhalt inzwischen geändert.",
		},
	}
}
