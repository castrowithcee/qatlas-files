package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textCompare        kit.TextID = "folder.compare"
	textExplainCompare kit.TextID = "folder.explain.compare"
	textCompareTwo     kit.TextID = "folder.compare.two"
	textCompareSides   kit.TextID = "folder.compare.sides"
	textCompareKinds   kit.TextID = "folder.compare.kinds"
	textCompareItself  kit.TextID = "folder.compare.itself"
)

func compareEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCompare:        "compare",
		textExplainCompare: "Shows how two selected files or folders differ, or two folders side by side where nothing is selected.",
		textCompareTwo:     "Select two files or two folders to compare, or open a second folder with {folder.split}.",
		textCompareSides:   "Select one entry in each folder to compare, or two in one. With nothing selected, both folders are compared.",
		textCompareKinds:   "A file cannot be compared with a folder.",
		textCompareItself:  "Both sides show the same folder. Open the other one first.",
	}
}

func compareGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCompare:        "Vergleichen",
		textExplainCompare: "Zeigt, worin sich zwei ausgewählte Dateien oder Ordner unterscheiden, oder ohne Auswahl zwei Ordner nebeneinander.",
		textCompareTwo:     "Wähle zwei Dateien oder zwei Ordner zum Vergleichen aus, oder öffne mit {folder.split} einen zweiten Ordner.",
		textCompareSides:   "Wähle zum Vergleichen in jedem Ordner einen Eintrag aus, oder zwei in einem. Ohne Auswahl vergleicht qfiles beide Ordner.",
		textCompareKinds:   "Eine Datei lässt sich nicht mit einem Ordner vergleichen.",
		textCompareItself:  "Beide Seiten zeigen denselben Ordner. Öffne zuerst den anderen.",
	}
}
