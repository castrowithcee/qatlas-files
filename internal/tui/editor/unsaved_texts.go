package editor

import (
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	textUnsaved        kit.TextID = "unsaved.name"
	textUnsavedArea    kit.TextID = "unsaved.area"
	textExplainUnsaved kit.TextID = "unsaved.explain"
	textAboutUnsaved   kit.TextID = "unsaved.about"
	textNothingLeft    kit.TextID = "unsaved.none"
	textNoneMarked     kit.TextID = "unsaved.nonemarked"
	textColumnFile     kit.TextID = "unsaved.file"
	textColumnFolder   kit.TextID = "unsaved.folder"
	textColumnHost     kit.TextID = "unsaved.host"
	textColumnKept     kit.TextID = "unsaved.kept"
	textRestore        kit.TextID = "unsaved.restore"
	textExplainRestore kit.TextID = "unsaved.explain.restore"
	textCompare        kit.TextID = "unsaved.compare"
	textExplainCompare kit.TextID = "unsaved.explain.compare"
	textExplainDrop    kit.TextID = "unsaved.explain.drop"
	textDropAsk        kit.TextID = "unsaved.drop.ask"
	textDropThen       kit.TextID = "unsaved.drop.then"
	textNotDropped     kit.TextID = "unsaved.notdropped"
	textNotRead        kit.TextID = "unsaved.notread"
	textNotInVault     kit.TextID = "unsaved.notinvault"
	textNotListed      kit.TextID = "unsaved.notlisted"
	textOpenChanged    kit.TextID = "unsaved.openchanged"
	textDiffers        kit.TextID = "unsaved.differs"
	textSame           kit.TextID = "unsaved.same"
	textRestored       kit.TextID = "unsaved.restored"
	textSavedAlready   kit.TextID = "unsaved.saved"
	textNoVault        kit.TextID = "unsaved.novault"
	textNotKept        kit.TextID = "unsaved.notkept"
)

func unsavedEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textUnsavedArea:    "Unsaved",
		textUnsaved:        "unsaved changes",
		textExplainUnsaved: "Lists changes that an earlier start of qfiles could not save.",
		textAboutUnsaved:   "These changes were not saved when qfiles ended. They stay until you restore or discard them.",
		textNothingLeft:    "Nothing is left unsaved.",
		textNoneMarked:     "No change is marked.",
		textColumnFile:     "File",
		textColumnFolder:   "Folder",
		textColumnHost:     "Host",
		textColumnKept:     "Time",
		textRestore:        "restore",
		textExplainRestore: "Opens the file with the unsaved text. Nothing is saved yet.",
		textCompare:        "compare",
		textExplainCompare: "Shows what differs between the file and the unsaved text.",
		textExplainDrop:    "Gives up the unsaved text for good.",
		textDropAsk:        "Discard the unsaved changes to %s?",
		textDropThen:       "The text is lost. The file stays as it is.",
		textNotDropped:     "Not discarded: %s",
		textNotRead:        "Could not do this: %s",
		textNotInVault:     "The vault does not hold this text any more.",
		textNotListed:      "Some changes could not be read: %s",
		textOpenChanged:    "This file is open with other unsaved changes. Save or close it first.",
		textDiffers:        "- only in the file %s, + only in the unsaved text",
		textSame:           "%s holds the same text.",
		textRestored:       "Restored. The text is not saved yet.",
		textSavedAlready:   "%s holds this text already.",
		textNoVault:        "Only root can read this file. Without a vault, unsaved changes are lost if qfiles breaks off.",
		textNotKept:        "Unsaved changes are not kept for the next start: %s",

		textNoVault + tui.WindowsEnding: "Only administrators can read this file. Without a vault, unsaved changes are lost if qfiles breaks off.",
	}
}

func unsavedGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textUnsavedArea:    "Ungesichert",
		textUnsaved:        "Ungespeicherte Änderungen",
		textExplainUnsaved: "Zeigt Änderungen, die bei einem früheren Start nicht gespeichert wurden.",
		textAboutUnsaved:   "Diese Änderungen waren nicht gespeichert, als qfiles endete. Sie bleiben, bis du sie wiederherstellst oder verwirfst.",
		textNothingLeft:    "Nichts ist ungespeichert geblieben.",
		textNoneMarked:     "Keine Änderung ist markiert.",
		textColumnFile:     "Datei",
		textColumnFolder:   "Ordner",
		textColumnHost:     "Host",
		textColumnKept:     "Zeit",
		textRestore:        "Wiederherstellen",
		textExplainRestore: "Öffnet die Datei mit dem ungespeicherten Text. Gespeichert wird dabei noch nichts.",
		textCompare:        "Vergleichen",
		textExplainCompare: "Zeigt, worin sich die Datei und der ungespeicherte Text unterscheiden.",
		textExplainDrop:    "Verwirft den ungespeicherten Text endgültig.",
		textDropAsk:        "Ungespeicherte Änderungen an %s verwerfen?",
		textDropThen:       "Der Text geht verloren. Die Datei bleibt, wie sie ist.",
		textNotDropped:     "Nicht verworfen: %s",
		textNotRead:        "Das ging nicht: %s",
		textNotInVault:     "Der Tresor enthält diesen Text nicht mehr.",
		textNotListed:      "Einige Änderungen ließen sich nicht lesen: %s",
		textOpenChanged:    "Diese Datei ist mit anderen ungespeicherten Änderungen offen. Speichere oder schließe sie zuerst.",
		textDiffers:        "- nur in der Datei %s, + nur im ungespeicherten Text",
		textSame:           "%s enthält denselben Text.",
		textRestored:       "Wiederhergestellt. Der Text ist noch nicht gespeichert.",
		textSavedAlready:   "%s enthält diesen Text schon.",
		textNoVault:        "Nur root darf diese Datei lesen. Ohne Tresor sind ungespeicherte Änderungen weg, wenn qfiles abbricht.",
		textNotKept:        "Ungespeicherte Änderungen sind nicht für den nächsten Start gesichert: %s",

		textNoVault + tui.WindowsEnding: "Nur Administratoren dürfen diese Datei lesen. Ohne Tresor sind ungespeicherte Änderungen weg, wenn qfiles abbricht.",
	}
}
