package compare

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textNext      kit.TextID = "compare.next"
	textPrev      kit.TextID = "compare.prev"
	textStop      kit.TextID = "compare.stop"
	textEndSearch kit.TextID = "compare.endsearch"
	textNoLines   kit.TextID = "compare.nolines"

	textExplainNext   kit.TextID = "compare.explain.next"
	textExplainPrev   kit.TextID = "compare.explain.prev"
	textExplainReload kit.TextID = "compare.explain.reload"

	textComparing kit.TextID = "compare.comparing"
	textStopped   kit.TextID = "compare.stopped"
	textNothing   kit.TextID = "compare.nothing"
	textFailed    kit.TextID = "compare.failed"
	textSpecial   kit.TextID = "compare.special"
	textSame      kit.TextID = "compare.same"
	textSameLines kit.TextID = "compare.samelines"
	textNoText    kit.TextID = "compare.notext"
	textEnds      kit.TextID = "compare.ends"
	textMixed     kit.TextID = "compare.mixed"
	textBOMOld    kit.TextID = "compare.bom.old"
	textBOMNew    kit.TextID = "compare.bom.new"

	textSearchTitle kit.TextID = "compare.search.title"
	textSearchField kit.TextID = "compare.search.field"
	textNoMatch     kit.TextID = "compare.nomatch"
)

func catalogs() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textNext:      "next difference",
			textPrev:      "previous difference",
			textStop:      "stop",
			textEndSearch: "end search",
			textNoLines:   "There are no lines that differ.",

			textExplainNext:   "Goes to the next lines that differ, or to the next match of a search.",
			textExplainPrev:   "Goes to the lines before that differ, or to the match before.",
			textExplainReload: "Reads both files again and compares them.",

			textComparing: "Comparing… %d %%",
			textStopped:   "Stopped.",
			textNothing:   "Nothing is compared. {reload} starts again.",
			textFailed:    "Could not compare: %s {reload} tries again.",
			textSpecial:   "This is no file.",
			textSame:      "The files are the same.",
			textSameLines: "The lines are the same.",
			textNoText:    "The files differ. The first difference is at byte %d (%s). qfiles compares lines only for text up to 8 MiB.",
			textEnds:      "The line endings differ: %s and %s.",
			textMixed:     "mixed",
			textBOMOld:    "Only the first file starts with a byte order mark (BOM).",
			textBOMNew:    "Only the second file starts with a byte order mark (BOM).",

			textSearchTitle: "Search the comparison",
			textSearchField: "Text",
			textNoMatch:     "Nothing found for “%s”.",
		},
		i18n.German: {
			textNext:      "Nächster Unterschied",
			textPrev:      "Voriger Unterschied",
			textStop:      "Abbrechen",
			textEndSearch: "Suche beenden",
			textNoLines:   "Es gibt keine Zeilen, die sich unterscheiden.",

			textExplainNext:   "Geht zu den nächsten Zeilen, die sich unterscheiden, oder zum nächsten Treffer einer Suche.",
			textExplainPrev:   "Geht zu den vorigen Zeilen, die sich unterscheiden, oder zum vorigen Treffer.",
			textExplainReload: "Liest beide Dateien noch einmal und vergleicht sie.",

			textComparing: "Vergleicht… %d %%",
			textStopped:   "Abgebrochen.",
			textNothing:   "Es ist nichts verglichen. {reload} beginnt noch einmal.",
			textFailed:    "Der Vergleich ist gescheitert: %s {reload} versucht es noch einmal.",
			textSpecial:   "Das ist keine Datei.",
			textSame:      "Die Dateien sind gleich.",
			textSameLines: "Die Zeilen sind gleich.",
			textNoText:    "Die Dateien unterscheiden sich. Der erste Unterschied liegt bei Byte %d (%s). Zeilen vergleicht qfiles nur bei Text bis 8 MiB.",
			textEnds:      "Die Zeilenenden unterscheiden sich: %s und %s.",
			textMixed:     "gemischt",
			textBOMOld:    "Nur die erste Datei beginnt mit einer Byte-Reihenfolge-Marke (BOM).",
			textBOMNew:    "Nur die zweite Datei beginnt mit einer Byte-Reihenfolge-Marke (BOM).",

			textSearchTitle: "Im Vergleich suchen",
			textSearchField: "Text",
			textNoMatch:     "Nichts gefunden für „%s“.",
		},
	}
}
