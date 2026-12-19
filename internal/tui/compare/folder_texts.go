package compare

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textContents        kit.TextID = "compare.folders.contents"
	textExplainContents kit.TextID = "compare.folders.explain.contents"
	textExplainCopy     kit.TextID = "compare.folders.explain.copy"
	textExplainFilter   kit.TextID = "compare.folders.explain.filter"
	textExplainDetails  kit.TextID = "compare.folders.explain.details"
	textExplainAgain    kit.TextID = "compare.folders.explain.again"

	textLeft        kit.TextID = "compare.folders.left"
	textRight       kit.TextID = "compare.folders.right"
	textDifferences kit.TextID = "compare.folders.differences"
	textOnlyLeft    kit.TextID = "compare.folders.onlyleft"
	textOnlyRight   kit.TextID = "compare.folders.onlyright"
	textDifferent   kit.TextID = "compare.folders.different"
	textMaybe       kit.TextID = "compare.folders.maybe"
	textUnread      kit.TextID = "compare.folders.unread"
	textEqual       kit.TextID = "compare.folders.equal"
	textSameEntry   kit.TextID = "compare.folders.sameentry"

	textColumnName  kit.TextID = "compare.folders.column.name"
	textColumnState kit.TextID = "compare.folders.column.state"
	textColumnWhy   kit.TextID = "compare.folders.column.why"
	textFolder      kit.TextID = "compare.folders.column.folder"
	textByKind      kit.TextID = "compare.folders.bykind"
	textBySize      kit.TextID = "compare.folders.bysize"
	textByTime      kit.TextID = "compare.folders.bytime"
	textByContent   kit.TextID = "compare.folders.bycontent"
	textByLink      kit.TextID = "compare.folders.bylink"
	textSameContent kit.TextID = "compare.folders.samecontent"
	textSameFacts   kit.TextID = "compare.folders.samefacts"

	textNotReadable kit.TextID = "compare.folders.notreadable"
	textNoFile      kit.TextID = "compare.folders.nofile"
	textOpen        kit.TextID = "compare.folders.open"

	textReading         kit.TextID = "compare.folders.reading"
	textCheckingContent kit.TextID = "compare.folders.checking"
	textQuick           kit.TextID = "compare.folders.quick"
	textSomeOpen        kit.TextID = "compare.folders.someopen"
	textChecked         kit.TextID = "compare.folders.checked"
	textNoneAlike       kit.TextID = "compare.folders.nonealike"
	textPartly          kit.TextID = "compare.folders.partly"
	textTooMany         kit.TextID = "compare.folders.toomany"
	textFoldersFailed   kit.TextID = "compare.folders.foldersfailed"
	textStale           kit.TextID = "compare.folders.stale"
	textFirstRows       kit.TextID = "compare.folders.firstrows"

	textNothingHere   kit.TextID = "compare.folders.nothinghere"
	textNotThere      kit.TextID = "compare.folders.notthere"
	textNothingToRead kit.TextID = "compare.folders.nothingtoread"
	textBusy          kit.TextID = "compare.folders.busy"
	textNotWhole      kit.TextID = "compare.folders.notwhole"
	textNoContent     kit.TextID = "compare.folders.nocontent"
	textNoEntry       kit.TextID = "compare.folders.noentry"
	textWhichSide     kit.TextID = "compare.folders.whichside"
	textSide          kit.TextID = "compare.folders.side"
	textBothSides     kit.TextID = "compare.folders.bothsides"
)

func folderTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{i18n.English: folderEnglish(), i18n.German: folderGerman()}
}

func folderEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textContents:        "compare contents",
		textExplainContents: "Compares the checksums of all files of the same size.",
		textExplainCopy:     "Holds the selected entries until you paste them in a folder.",
		textExplainFilter:   "Shows the next group: all differences, one kind of them, or what is the same.",
		textExplainDetails:  "Shows or hides size, date, rights and owner of the marked entry on both sides.",
		textExplainAgain:    "Reads both folders again and compares them.",

		textLeft:        "Left",
		textRight:       "Right",
		textDifferences: "differences",
		textOnlyLeft:    "only left",
		textOnlyRight:   "only right",
		textDifferent:   "different",
		textMaybe:       "maybe different",
		textUnread:      "not compared",
		textEqual:       "same",
		textSameEntry:   "same",

		textColumnName:  "Name",
		textColumnState: "Result",
		textColumnWhy:   "Reason",
		textFolder:      "Folder",
		textByKind:      "other kind",
		textBySize:      "other size",
		textByTime:      "other date",
		textByContent:   "other content",
		textByLink:      "other target",
		textSameContent: "same content",
		textSameFacts:   "same size and date",

		textNotReadable: "not readable",
		textNoFile:      "no file",
		textOpen:        "open",

		textReading:         "Comparing… %d entries so far",
		textCheckingContent: "Comparing contents… %d %%",
		textQuick:           "Only size and date are compared, not the content. {compare.contents} compares the content of %d files.",
		textSomeOpen:        "The content of %d files is compared, that of %d is not. {compare.contents} goes on.",
		textChecked:         "The content of all files of the same size is compared: %d.",
		textNoneAlike:       "No files have the same size, so there is no content to compare.",
		textPartly:          "Stopped. Not everything is compared. {reload} starts again.",
		textTooMany:         "The folders hold more than qfiles compares at once. Not everything is compared. Choose folders further below.",
		textFoldersFailed:   "Not everything is compared: %s {reload} tries again.",
		textStale:           "Something has changed since. {reload} compares again.",
		textFirstRows:       "The first %d show.",

		textNothingHere:   "Nothing in this group.",
		textNotThere:      "not there",
		textNothingToRead: "a device, pipe or socket, which has no content to compare",
		textBusy:          "The comparison still runs.",
		textNotWhole:      "Not all folders are compared yet. {reload} starts again.",
		textNoContent:     "There is no content left to compare.",
		textNoEntry:       "No entry is marked.",
		textWhichSide:     "Copy from which side?",
		textSide:          "Side",
		textBothSides:     "Some entries are only left, others only right. Select those of one side.",
	}
}

func folderGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textContents:        "Inhalt vergleichen",
		textExplainContents: "Vergleicht die Prüfsummen aller Dateien gleicher Größe.",
		textExplainCopy:     "Merkt die ausgewählten Einträge, bis du sie in einem Ordner einfügst.",
		textExplainFilter:   "Zeigt die nächste Gruppe: alle Unterschiede, eine Art davon oder was gleich ist.",
		textExplainDetails:  "Blendet Größe, Datum, Rechte und Besitzer des markierten Eintrags auf beiden Seiten ein oder aus.",
		textExplainAgain:    "Liest beide Ordner noch einmal und vergleicht sie.",

		textLeft:        "Links",
		textRight:       "Rechts",
		textDifferences: "Unterschiede",
		textOnlyLeft:    "nur links",
		textOnlyRight:   "nur rechts",
		textDifferent:   "verschieden",
		textMaybe:       "möglicherweise verschieden",
		textUnread:      "nicht verglichen",
		textEqual:       "gleich",
		textSameEntry:   "gleich",

		textColumnName:  "Name",
		textColumnState: "Ergebnis",
		textColumnWhy:   "Grund",
		textFolder:      "Ordner",
		textByKind:      "andere Art",
		textBySize:      "andere Größe",
		textByTime:      "anderes Datum",
		textByContent:   "anderer Inhalt",
		textByLink:      "anderes Ziel",
		textSameContent: "gleicher Inhalt",
		textSameFacts:   "gleiche Größe, gleiches Datum",

		textNotReadable: "nicht lesbar",
		textNoFile:      "keine Datei",
		textOpen:        "Öffnen",

		textReading:         "Vergleicht… bisher %d Einträge",
		textCheckingContent: "Vergleicht Inhalte… %d %%",
		textQuick:           "Verglichen sind nur Größe und Datum, nicht der Inhalt. {compare.contents} vergleicht den Inhalt von %d Dateien.",
		textSomeOpen:        "Der Inhalt von %d Dateien ist verglichen, der von %d noch nicht. {compare.contents} macht weiter.",
		textChecked:         "Der Inhalt aller Dateien gleicher Größe ist verglichen: %d.",
		textNoneAlike:       "Keine Dateien haben die gleiche Größe, also gibt es keinen Inhalt zu vergleichen.",
		textPartly:          "Abgebrochen. Nicht alles ist verglichen. {reload} beginnt noch einmal.",
		textTooMany:         "Die Ordner enthalten mehr, als qfiles auf einmal vergleicht. Nicht alles ist verglichen. Wähle Ordner weiter unten.",
		textFoldersFailed:   "Nicht alles ist verglichen: %s {reload} versucht es noch einmal.",
		textStale:           "Seitdem hat sich etwas geändert. {reload} vergleicht noch einmal.",
		textFirstRows:       "Die ersten %d erscheinen.",

		textNothingHere:   "In dieser Gruppe ist nichts.",
		textNotThere:      "nicht vorhanden",
		textNothingToRead: "Gerät, Pipe oder Socket ohne Inhalt, der sich vergleichen lässt",
		textBusy:          "Der Vergleich läuft noch.",
		textNotWhole:      "Noch sind nicht alle Ordner verglichen. {reload} beginnt noch einmal.",
		textNoContent:     "Es gibt keinen Inhalt mehr zu vergleichen.",
		textNoEntry:       "Kein Eintrag ist markiert.",
		textWhichSide:     "Von welcher Seite kopieren?",
		textSide:          "Seite",
		textBothSides:     "Einige Einträge gibt es nur links, andere nur rechts. Wähle die einer Seite aus.",
	}
}
