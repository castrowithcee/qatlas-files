package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textCompare        kit.TextID = "folder.compare"
	textExplainCompare kit.TextID = "folder.explain.compare"
	textCompareTwo     kit.TextID = "folder.compare.two"
	textCompareSides   kit.TextID = "folder.compare.sides"
	textCompareFiles   kit.TextID = "folder.compare.files"
)

func compareEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCompare:        "compare",
		textExplainCompare: "Shows how two selected files differ, or the marked ones of two folders side by side.",
		textCompareTwo:     "Select two files to compare, or open a second folder with {folder.split}.",
		textCompareSides:   "Mark one file in each folder to compare, or select two in one.",
		textCompareFiles:   "Only files can be compared.",
	}
}

func compareGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCompare:        "Vergleichen",
		textExplainCompare: "Zeigt, worin sich zwei ausgewählte Dateien unterscheiden, oder die markierten zweier Ordner nebeneinander.",
		textCompareTwo:     "Wähle zwei Dateien zum Vergleichen aus, oder öffne mit {folder.split} einen zweiten Ordner.",
		textCompareSides:   "Markiere zum Vergleichen in jedem Ordner eine Datei, oder wähle in einem zwei aus.",
		textCompareFiles:   "Nur Dateien lassen sich vergleichen.",
	}
}
