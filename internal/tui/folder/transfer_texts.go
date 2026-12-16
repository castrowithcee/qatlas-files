package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textCopyOver kit.TextID = "folder.copy.over"
	textMoveOver kit.TextID = "folder.move.over"
	textCut      kit.TextID = "folder.cut"
	textPaste    kit.TextID = "folder.paste"

	textExplainCopyOver  kit.TextID = "folder.explain.copy.over"
	textExplainMoveOver  kit.TextID = "folder.explain.move.over"
	textExplainCopy      kit.TextID = "folder.explain.copy"
	textDuplicate        kit.TextID = "folder.duplicate"
	textExplainDuplicate kit.TextID = "folder.explain.duplicate"
	textDuplicateTitle   kit.TextID = "folder.job.duplicate"
	textExplainCut       kit.TextID = "folder.explain.cut"
	textExplainPaste     kit.TextID = "folder.explain.paste"

	textNoOther     kit.TextID = "folder.noother"
	textNothingHeld kit.TextID = "folder.nothingheld"
	textHeldCopy    kit.TextID = "folder.held.copy"
	textHeldMove    kit.TextID = "folder.held.move"
	textEntries     kit.TextID = "folder.entries"
	textCopyTitle   kit.TextID = "folder.job.copy"
	textMoveTitle   kit.TextID = "folder.job.move"

	textConflict        kit.TextID = "folder.conflict"
	textFileThere       kit.TextID = "folder.conflict.file"
	textFolderThere     kit.TextID = "folder.conflict.folder"
	textOtherThere      kit.TextID = "folder.conflict.other"
	textReplaceThen     kit.TextID = "folder.conflict.file.then"
	textMergeThen       kit.TextID = "folder.conflict.folder.then"
	textOtherThen       kit.TextID = "folder.conflict.other.then"
	textOldEntry        kit.TextID = "folder.conflict.old"
	textNewEntry        kit.TextID = "folder.conflict.new"
	textSkip            kit.TextID = "folder.conflict.skip"
	textExplainSkip     kit.TextID = "folder.conflict.skip.explain"
	textExplainKeepBoth kit.TextID = "folder.conflict.both.explain"
	textKeepBoth        kit.TextID = "folder.conflict.both"
	textReplace         kit.TextID = "folder.conflict.replace"
	textMerge           kit.TextID = "folder.conflict.merge"
	textStopJob         kit.TextID = "folder.conflict.stop"
)

func transferEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCopyOver: "copy over",
		textMoveOver: "move over",
		textCut:      "cut",
		textPaste:    "paste",

		textExplainCopyOver:  "Copies the selected or marked entries to the other folder.",
		textExplainMoveOver:  "Moves the selected or marked entries to the other folder.",
		textDuplicate:        "duplicate",
		textExplainDuplicate: "Makes a copy of the selected entries, or of the marked one, beside each of them.",
		textDuplicateTitle:   "duplicate %s",
		textExplainCopy:      "Remembers the selected or marked entries to copy them elsewhere.",
		textExplainCut:       "Remembers the selected or marked entries to move them elsewhere.",
		textExplainPaste:     "Copies or moves the remembered entries into this folder.",

		textNoOther:     "There is no other folder. {folder.split} opens one.",
		textNothingHeld: "Nothing is remembered. {copy} or {folder.cut} does that.",
		textHeldCopy:    "%s: {folder.paste} copies it into another folder.",
		textHeldMove:    "%s: {folder.paste} moves it into another folder.",
		textEntries:     "%d entries",
		textCopyTitle:   "copy %s to %s",
		textMoveTitle:   "move %s to %s",

		textConflict:        "Name taken",
		textFileThere:       "%s is there already.",
		textFolderThere:     "The folder %s is there already.",
		textOtherThere:      "%s is there already, as something else.",
		textReplaceThen:     "Replacing it deletes the old content for good.",
		textMergeThen:       "Merging keeps what is there and adds the rest.",
		textOtherThen:       "A folder and a file cannot replace each other.",
		textOldEntry:        "There: %s",
		textNewEntry:        "New: %s",
		textSkip:            "skip",
		textExplainSkip:     "Leaves this entry out and goes on.",
		textExplainKeepBoth: "Puts the new entry beside the old one under another name.",
		textKeepBoth:        "rename",
		textReplace:         "replace",
		textMerge:           "merge",
		textStopJob:         "stop job",
	}
}

func transferGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textCopyOver: "Hinüber kopieren",
		textMoveOver: "Hinüber verschieben",
		textCut:      "Ausschneiden",
		textPaste:    "Einfügen",

		textExplainCopyOver:  "Kopiert die ausgewählten oder den markierten Eintrag in den anderen Ordner.",
		textExplainMoveOver:  "Verschiebt die ausgewählten oder den markierten Eintrag in den anderen Ordner.",
		textDuplicate:        "Duplizieren",
		textExplainDuplicate: "Legt von den ausgewählten oder dem markierten Eintrag je eine Kopie daneben an.",
		textDuplicateTitle:   "Dupliziere %s",
		textExplainCopy:      "Merkt die ausgewählten oder den markierten Eintrag, um ihn woandershin zu kopieren.",
		textExplainCut:       "Merkt die ausgewählten oder den markierten Eintrag, um ihn woandershin zu verschieben.",
		textExplainPaste:     "Kopiert oder verschiebt die gemerkten Einträge in diesen Ordner.",

		textNoOther:     "Es gibt keinen anderen Ordner. {folder.split} öffnet einen.",
		textNothingHeld: "Nichts ist gemerkt. Das tut {copy} oder {folder.cut}.",
		textHeldCopy:    "%s: {folder.paste} kopiert in einen anderen Ordner.",
		textHeldMove:    "%s: {folder.paste} verschiebt in einen anderen Ordner.",
		textEntries:     "%d Einträge",
		textCopyTitle:   "Kopiere %s nach %s",
		textMoveTitle:   "Verschiebe %s nach %s",

		textConflict:        "Name belegt",
		textFileThere:       "%s gibt es dort schon.",
		textFolderThere:     "Den Ordner %s gibt es dort schon.",
		textOtherThere:      "%s gibt es dort schon, aber als etwas anderes.",
		textReplaceThen:     "Ersetzen löscht den alten Inhalt endgültig.",
		textMergeThen:       "Zusammenführen behält, was dort ist, und ergänzt den Rest.",
		textOtherThen:       "Ein Ordner und eine Datei können sich nicht ersetzen.",
		textOldEntry:        "Dort: %s",
		textNewEntry:        "Neu: %s",
		textSkip:            "Auslassen",
		textExplainSkip:     "Lässt diesen Eintrag aus und macht weiter.",
		textExplainKeepBoth: "Legt den neuen Eintrag unter einem anderen Namen neben den alten.",
		textKeepBoth:        "Umbenennen",
		textReplace:         "Ersetzen",
		textMerge:           "Zusammenführen",
		textStopJob:         "Auftrag abbrechen",
	}
}
