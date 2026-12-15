package search

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	textName  kit.TextID = "search.name"
	textTitle kit.TextID = "search.title"
	textQuery kit.TextID = "search.query"

	textFind     kit.TextID = "search.find"
	textInFolder kit.TextID = "search.infolder"
	textAll      kit.TextID = "search.all"
	textPreview  kit.TextID = "search.preview"
	textOpen     kit.TextID = "search.open"
	textStop     kit.TextID = "search.stop"
	textToList   kit.TextID = "search.tolist"
	textToQuery  kit.TextID = "search.toquery"

	textExplainFind     kit.TextID = "search.explain.find"
	textExplainInFolder kit.TextID = "search.explain.infolder"
	textExplainHidden   kit.TextID = "search.explain.hidden"
	textExplainAll      kit.TextID = "search.explain.all"
	textExplainPreview  kit.TextID = "search.explain.preview"
	textExplainReload   kit.TextID = "search.explain.reload"

	textOpening    kit.TextID = "search.opening"
	textCount      kit.TextID = "search.count"
	textFirst      kit.TextID = "search.first"
	textReading    kit.TextID = "search.reading"
	textStopped    kit.TextID = "search.stopped"
	textCut        kit.TextID = "search.cut"
	textWithHidden kit.TextID = "search.withhidden"
	textWithAll    kit.TextID = "search.withall"
	textBroken     kit.TextID = "search.broken"
	textUnreadable kit.TextID = "search.unreadable"
	textFailed     kit.TextID = "search.failed"
	textNoResult   kit.TextID = "search.noresult"
	textGone       kit.TextID = "search.gone"
)

func texts() i18n.Catalogs[kit.TextID] {
	out := i18n.Catalogs[kit.TextID]{i18n.English: english(), i18n.German: german()}
	for lang, preview := range viewer.Texts() {
		maps.Copy(out[lang], preview)
	}
	for lang, content := range contentTexts() {
		maps.Copy(out[lang], content)
	}
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:  "search",
		textTitle: "find in %s",
		textQuery: "Find:",

		textFind:     "find",
		textInFolder: "in folder",
		textAll:      "ignored",
		textPreview:  "preview",
		textOpen:     "open",
		textStop:     "stop",
		textToList:   "to the list",
		textToQuery:  "type",

		textExplainFind:     "Finds files and folders below this folder by their name.",
		textExplainInFolder: "Shows the marked result in its folder.",
		textExplainHidden:   "Takes entries whose name begins with a dot, or leaves them out.",
		textExplainAll:      "Takes what Git ignores and folders such as node_modules, or leaves them out.",
		textExplainPreview:  "Shows or hides the preview beside the results.",
		textExplainReload:   "Reads the folder again.",

		textOpening:    "Opening %s…",
		textCount:      "%d of %d",
		textFirst:      "the best %d show",
		textReading:    "still reading",
		textStopped:    "stopped, not everything was read",
		textWithHidden: "with hidden ones",
		textWithAll:    "with ignored ones",
		textCut:        "the folder holds more than qfiles searches",
		textBroken:     "not everything was read: %s",
		textUnreadable: "folders without permission: %d",
		textFailed:     "Could not search here: %s",
		textNoResult:   "No result is marked.",
		textGone:       "The marked result is no longer in the list. Mark another one.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:  "Suche",
		textTitle: "Suche in %s",
		textQuery: "Suche:",

		textFind:     "Suchen",
		textInFolder: "Im Ordner",
		textAll:      "Ignorierte",
		textPreview:  "Vorschau",
		textOpen:     "Öffnen",
		textStop:     "Abbrechen",
		textToList:   "Zur Liste",
		textToQuery:  "Eingeben",

		textExplainFind:     "Findet Dateien und Ordner unter diesem Ordner nach ihrem Namen.",
		textExplainInFolder: "Zeigt den markierten Treffer in seinem Ordner.",
		textExplainHidden:   "Nimmt Einträge, deren Name mit einem Punkt beginnt, auf oder lässt sie aus.",
		textExplainAll:      "Nimmt auf, was Git ignoriert, und Ordner wie node_modules, oder lässt sie aus.",
		textExplainPreview:  "Blendet die Vorschau neben den Treffern ein oder aus.",
		textExplainReload:   "Liest den Ordner noch einmal.",

		textOpening:    "Öffnet %s…",
		textCount:      "%d von %d",
		textFirst:      "die besten %d erscheinen",
		textReading:    "liest noch",
		textStopped:    "abgebrochen, nicht alles ist gelesen",
		textWithHidden: "mit versteckten",
		textWithAll:    "mit ignorierten",
		textCut:        "der Ordner enthält mehr, als qfiles durchsucht",
		textBroken:     "nicht alles ist gelesen: %s",
		textUnreadable: "Ordner ohne Zugriffsrecht: %d",
		textFailed:     "Hier ließ sich nicht suchen: %s",
		textNoResult:   "Kein Treffer ist markiert.",
		textGone:       "Der markierte Treffer steht nicht mehr in der Liste. Markiere einen anderen.",
	}
}
