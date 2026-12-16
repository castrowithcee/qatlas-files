package trash

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	textName    kit.TextID = "trash.name"
	textNothing kit.TextID = "trash.nothing"
	textNoItem  kit.TextID = "trash.noitem"
	textLoading kit.TextID = "trash.loading"
	textFailed  kit.TextID = "trash.failed"
	textUnknown kit.TextID = "trash.unknown"
	textItems   kit.TextID = "trash.items"
	textIn      kit.TextID = "trash.in"

	textColumnName    kit.TextID = "trash.column.name"
	textColumnFrom    kit.TextID = "trash.column.from"
	textColumnDeleted kit.TextID = "trash.column.deleted"

	textRestore      kit.TextID = "trash.restore"
	textEmpty        kit.TextID = "trash.empty"
	textRestoreTitle kit.TextID = "trash.job.restore"
	textDeleteTitle  kit.TextID = "trash.job.delete"
	textForGood      kit.TextID = "trash.forgood"
	textForGoodThen  kit.TextID = "trash.forgood.then"
	textAskDelete    kit.TextID = "trash.ask.delete"
	textAskEmpty     kit.TextID = "trash.ask.empty"

	textPlace          kit.TextID = "trash.place"
	textExplainOpen    kit.TextID = "trash.explain.open"
	textExplainRestore kit.TextID = "trash.explain.restore"
	textExplainDelete  kit.TextID = "trash.explain.delete"
	textExplainEmpty   kit.TextID = "trash.explain.empty"
	textExplainReload  kit.TextID = "trash.explain.reload"
)

func texts() i18n.Catalogs[kit.TextID] {
	out := i18n.Catalogs[kit.TextID]{i18n.English: english(), i18n.German: german()}
	for lang, about := range fileinfo.Texts() {
		maps.Copy(out[lang], about)
	}
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:    "Trash",
		textPlace:   "Trash: %s",
		textNothing: "The trash is empty.",
		textNoItem:  "No entry is marked.",
		textLoading: "Reading the trash…",
		textFailed:  "Could not read the trash: %s {reload} tries again.",
		textUnknown: "unknown",
		textItems:   "%d entries",
		textIn:      "Lies in",

		textColumnName:    "Name",
		textColumnFrom:    "From",
		textColumnDeleted: "Deleted",

		textRestore:      "restore",
		textEmpty:        "empty",
		textRestoreTitle: "restore %s",
		textDeleteTitle:  "delete %s for good",
		textForGood:      "Delete for good",
		textForGoodThen:  "This cannot be undone.",
		textAskDelete:    "Delete %s from the trash of %s?",
		textAskEmpty:     "Empty the trash, with %s on %s?",

		textExplainOpen:    "Shows the trash of the host you are on.",
		textExplainRestore: "Puts the ticked or marked entries back to where they were.",
		textExplainDelete:  "Deletes the ticked or marked entries for good.",
		textExplainEmpty:   "Deletes everything in this list for good.",
		textExplainReload:  "Reads the trash again.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:    "Papierkorb",
		textPlace:   "Papierkorb: %s",
		textNothing: "Der Papierkorb ist leer.",
		textNoItem:  "Kein Eintrag ist markiert.",
		textLoading: "Liest den Papierkorb…",
		textFailed:  "Der Papierkorb ließ sich nicht lesen: %s {reload} versucht es noch einmal.",
		textUnknown: "unbekannt",
		textItems:   "%d Einträge",
		textIn:      "Liegt in",

		textColumnName:    "Name",
		textColumnFrom:    "Herkunft",
		textColumnDeleted: "Gelöscht",

		textRestore:      "Wiederherstellen",
		textEmpty:        "Leeren",
		textRestoreTitle: "Stelle %s wieder her",
		textDeleteTitle:  "Lösche %s endgültig",
		textForGood:      "Endgültig löschen",
		textForGoodThen:  "Das lässt sich nicht rückgängig machen.",
		textAskDelete:    "%s aus dem Papierkorb von %s löschen?",
		textAskEmpty:     "Den Papierkorb leeren, mit %s auf %s?",

		textExplainOpen:    "Zeigt den Papierkorb des Hosts, auf dem du bist.",
		textExplainRestore: "Legt die angehakten oder den markierten Eintrag dorthin zurück, wo sie waren.",
		textExplainDelete:  "Löscht die angehakten oder den markierten Eintrag endgültig.",
		textExplainEmpty:   "Löscht alles in dieser Liste endgültig.",
		textExplainReload:  "Liest den Papierkorb noch einmal.",
	}
}
