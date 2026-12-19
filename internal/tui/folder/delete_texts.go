package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textExplainDelete kit.TextID = "folder.explain.delete"
	textDeleteTitle   kit.TextID = "folder.job.delete"

	textNoTrashTitle    kit.TextID = "folder.notrash.title"
	textNoTrash         kit.TextID = "folder.notrash"
	textForGoodThen     kit.TextID = "folder.notrash.then"
	textForGood         kit.TextID = "folder.notrash.yes"
	textKeep            kit.TextID = "folder.notrash.no"
	textAndMore         kit.TextID = "folder.notrash.more"
	textTrashForeign    kit.TextID = "folder.notrash.foreign"
	textTrashFileSystem kit.TextID = "folder.notrash.filesystem"
	textTrashItself     kit.TextID = "folder.notrash.itself"
	textTrashAdmin      kit.TextID = "folder.notrash.admin"
	textTrashFull       kit.TextID = "folder.notrash.full"
	textTrashDenied     kit.TextID = "folder.notrash.denied"
	textTrashWindows    kit.TextID = "folder.notrash.windows"
	textTrashOff        kit.TextID = "folder.notrash.off"
	textTrashTooLarge   kit.TextID = "folder.notrash.large"

	textUndo          kit.TextID = "folder.undo"
	textExplainUndo   kit.TextID = "folder.explain.undo"
	textNothingToUndo kit.TextID = "folder.undo.nothing"
	textUndoGone      kit.TextID = "folder.undo.gone"
	textUndoTitle     kit.TextID = "folder.undo.title"
	textUndoJob       kit.TextID = "folder.job.undo"
	textUndoAsk       kit.TextID = "folder.undo.ask"
	textUndoBack      kit.TextID = "folder.undo.back"
	textUndoAway      kit.TextID = "folder.undo.away"
	textUndoRename    kit.TextID = "folder.undo.rename"
	textUndoRenames   kit.TextID = "folder.undo.renames"
	textUndoLost      kit.TextID = "folder.undo.lost"
	textUndoReplaced  kit.TextID = "folder.undo.replaced"

	textApartThen kit.TextID = "folder.conflict.apart.then"

	textKindCreate kit.TextID = "folder.undo.kind.create"
	textKindRename kit.TextID = "folder.undo.kind.rename"
	textKindCopy   kit.TextID = "folder.undo.kind.copy"
	textKindMove   kit.TextID = "folder.undo.kind.move"
	textKindDelete kit.TextID = "folder.undo.kind.delete"
	textKindRights kit.TextID = "folder.undo.kind.rights"
	textUndoRights kit.TextID = "folder.undo.rights"
)

func deleteEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainDelete: "Puts the selected or marked entries into the trash of their host.",
		textDeleteTitle:   "delete %s",

		textNoTrashTitle:    "No trash",
		textNoTrash:         "%s cannot go to the trash. %s",
		textForGoodThen:     "Deleting for good cannot be undone.",
		textForGood:         "delete for good",
		textKeep:            "keep",
		textAndMore:         "and %d more",
		textTrashForeign:    "The trash there is a link or belongs to somebody else.",
		textTrashFileSystem: "Its file system has no trash, and qfiles does not copy it into another one.",
		textTrashItself:     "It belongs to the trash itself.",
		textTrashAdmin:      "Only administrator rights can delete it, and they do not use the Recycle Bin.",
		textTrashFull:       "The disk is full.",
		textTrashWindows:    "qfiles does not use the Recycle Bin of Windows yet.",
		textTrashOff:        "The Recycle Bin is turned off there.",
		textTrashTooLarge:   "It is larger than the Recycle Bin may be.",
		textTrashDenied:     "You may not create a trash there.",

		textUndo:          "undo",
		textExplainUndo:   "Takes the last operation back: delete, rename, move, copy or create.",
		textNothingToUndo: "There is nothing to undo.",
		textUndoGone:      "The last operation deleted for good. Nothing of it can come back.",
		textUndoTitle:     "Undo",
		textUndoJob:       "undo: %s %s",
		textUndoAsk:       "Undo the last operation: %s %s?",
		textUndoBack:      "It goes back to %s.",
		textUndoAway:      "What is new in %s goes to the trash.",
		textUndoRename:    "It is called %s again.",
		textUndoRenames:   "All of them get their old names back.",
		textUndoLost:      "Deleted for good, so it does not come back: %d",
		textUndoReplaced:  "Replaced files that do not come back: %d",

		textKindCreate: "create",
		textKindRename: "rename",
		textKindCopy:   "copy",
		textKindMove:   "move",
		textKindDelete: "delete",
		textKindRights: "change rights of",
		textUndoRights: "The rights, owner and attributes go back as they were.",

		textApartThen: "Both stay where one of them gets another name.",
	}
}

func deleteGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textExplainDelete: "Legt die ausgewählten oder den markierten Eintrag in den Papierkorb seines Hosts.",
		textDeleteTitle:   "Lösche %s",

		textNoTrashTitle:    "Kein Papierkorb",
		textNoTrash:         "%s kann nicht in den Papierkorb. %s",
		textForGoodThen:     "Endgültiges Löschen lässt sich nicht rückgängig machen.",
		textForGood:         "Endgültig löschen",
		textKeep:            "Behalten",
		textAndMore:         "und %d weitere",
		textTrashForeign:    "Der Papierkorb dort ist ein Link oder gehört jemand anderem.",
		textTrashFileSystem: "Das Dateisystem hat keinen Papierkorb, und qfiles kopiert nicht in einen anderen.",
		textTrashItself:     "Der Eintrag gehört zum Papierkorb selbst.",
		textTrashAdmin:      "Nur Administratorrechte können das löschen, und sie nutzen den Papierkorb nicht.",
		textTrashFull:       "Der Datenträger ist voll.",
		textTrashWindows:    "qfiles nutzt den Papierkorb von Windows noch nicht.",
		textTrashOff:        "Der Papierkorb ist dort ausgeschaltet.",
		textTrashTooLarge:   "Das ist größer, als der Papierkorb werden darf.",
		textTrashDenied:     "Du darfst dort keinen Papierkorb anlegen.",

		textUndo:          "Rückgängig",
		textExplainUndo:   "Nimmt die letzte Operation zurück: Löschen, Umbenennen, Verschieben, Kopieren oder Anlegen.",
		textNothingToUndo: "Es gibt nichts rückgängig zu machen.",
		textUndoGone:      "Die letzte Operation hat endgültig gelöscht. Davon kommt nichts zurück.",
		textUndoTitle:     "Rückgängig",
		textUndoJob:       "Rückgängig: %s %s",
		textUndoAsk:       "Letzte Operation rückgängig machen: %s %s?",
		textUndoBack:      "Es kommt zurück nach %s.",
		textUndoAway:      "Was in %s neu ist, kommt in den Papierkorb.",
		textUndoRename:    "Es heißt wieder %s.",
		textUndoRenames:   "Alle bekommen ihre alten Namen zurück.",
		textUndoLost:      "Endgültig gelöscht und deshalb nicht dabei: %d",
		textUndoReplaced:  "Ersetzte Dateien, die nicht zurückkommen: %d",

		textKindCreate: "Anlegen von",
		textKindRename: "Umbenennen in",
		textKindCopy:   "Kopieren von",
		textKindMove:   "Verschieben von",
		textKindDelete: "Löschen von",
		textKindRights: "Ändern der Rechte von",
		textUndoRights: "Rechte, Besitzer und Attribute kommen zurück, wie sie waren.",

		textApartThen: "Beide bleiben, wenn einer einen anderen Namen bekommt.",
	}
}
