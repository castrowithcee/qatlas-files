package project

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textCompareStates      kit.TextID = "project.compare.states"
	textExplainCompare     kit.TextID = "project.explain.compare"
	textExplainCompareHere kit.TextID = "project.explain.compare.branch"
	textSwap               kit.TextID = "project.swap"
	textExplainSwap        kit.TextID = "project.explain.swap"
	textSinceBase          kit.TextID = "project.range.sincebase"
	textFullDiff           kit.TextID = "project.range.full"
	textExplainBase        kit.TextID = "project.explain.base"

	textTooManyCommits kit.TextID = "project.refuse.toomany"
	textCompareSelf    kit.TextID = "project.refuse.self"
	textNotBranches    kit.TextID = "project.refuse.notbranches"

	textColumnLines  kit.TextID = "project.column.lines"
	textRangeOld     kit.TextID = "project.range.old"
	textRangeNew     kit.TextID = "project.range.new"
	textRangeCommits kit.TextID = "project.range.commits"
	textRangeSince   kit.TextID = "project.range.since"
	textRangeAll     kit.TextID = "project.range.all"
	textRangeNoBase  kit.TextID = "project.range.nobase"
	textRangeShallow kit.TextID = "project.range.shallow"
	textRangeEmpty   kit.TextID = "project.range.empty"
	textSideRange    kit.TextID = "project.compare.range"
)

func rangeEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCompareStates:      "compare",
		textExplainCompare:     "Compares the ticked commits with each other, or the marked one with the current state.",
		textExplainCompareHere: "Compares the marked branch with the one that is checked out.",
		textSwap:               "swap sides",
		textExplainSwap:        "Swaps the old and the new side.",
		textSinceBase:          "since base",
		textFullDiff:           "full difference",
		textExplainBase:        "Switches between what the new side changed since the common base and the full difference of both sides.",

		textTooManyCommits: "Tick two commits at most.",
		textCompareSelf:    "This branch is checked out. Mark another one to compare it with.",
		textNotBranches:    "Only a comparison of branches has a common base.",

		textColumnLines:  "Lines",
		textRangeOld:     "Old side: %s",
		textRangeNew:     "New side: %s",
		textRangeCommits: "The full difference of the two commits.",
		textRangeSince:   "What the new side changed since the common base %s. The command \"merge base\" shows the full difference.",
		textRangeAll:     "The full difference of both branches. The command \"merge base\" shows what the new side changed since the common base.",
		textRangeNoBase:  "The branches have no common ancestor, so this is their full difference.",
		textRangeShallow: "This clone is shallow, so a common ancestor may lie beyond its history. This is the full difference of both branches.",
		textRangeEmpty:   "No file differs.",
		textSideRange:    "From %s to %s: %s",
	}
}

func rangeGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCompareStates:      "Vergleichen",
		textExplainCompare:     "Vergleicht die angekreuzten Commits miteinander, oder den markierten mit dem aktuellen Stand.",
		textExplainCompareHere: "Vergleicht den markierten Branch mit dem, der ausgecheckt ist.",
		textSwap:               "Seiten tauschen",
		textExplainSwap:        "Tauscht die alte und die neue Seite.",
		textSinceBase:          "Seit der Basis",
		textFullDiff:           "Voller Unterschied",
		textExplainBase:        "Wechselt zwischen dem, was die neue Seite seit der gemeinsamen Basis geändert hat, und dem vollen Unterschied beider Seiten.",

		textTooManyCommits: "Kreuze höchstens zwei Commits an.",
		textCompareSelf:    "Dieser Branch ist ausgecheckt. Markiere einen anderen zum Vergleichen.",
		textNotBranches:    "Nur der Vergleich von Branches hat eine gemeinsame Basis.",

		textColumnLines:  "Zeilen",
		textRangeOld:     "Alte Seite: %s",
		textRangeNew:     "Neue Seite: %s",
		textRangeCommits: "Der volle Unterschied der beiden Commits.",
		textRangeSince:   "Was die neue Seite seit der gemeinsamen Basis %s geändert hat. Der Befehl \"merge base\" zeigt den vollen Unterschied.",
		textRangeAll:     "Der volle Unterschied beider Branches. Der Befehl \"merge base\" zeigt, was die neue Seite seit der gemeinsamen Basis geändert hat.",
		textRangeNoBase:  "Die Branches haben keinen gemeinsamen Vorfahren, deshalb gilt ihr voller Unterschied.",
		textRangeShallow: "Dieser Klon ist flach, ein gemeinsamer Vorfahre kann deshalb jenseits seines Verlaufs liegen. Es gilt der volle Unterschied beider Branches.",
		textRangeEmpty:   "Keine Datei unterscheidet sich.",
		textSideRange:    "Von %s bis %s: %s",
	}
}
