package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textNewFile          kit.TextID = "folder.new.file"
	textNewFolder        kit.TextID = "folder.new.folder"
	textNewLink          kit.TextID = "folder.new.link"
	textCreate           kit.TextID = "folder.create"
	textNameField        kit.TextID = "folder.name.field"
	textNewHint          kit.TextID = "folder.new.hint"
	textRenameHint       kit.TextID = "folder.rename.hint"
	textTargetHint       kit.TextID = "folder.target.hint"
	textNeedsName        kit.TextID = "folder.needs.name"
	textNeedsTarget      kit.TextID = "folder.needs.target"
	textReserved         kit.TextID = "folder.reserved"
	textBadSlash         kit.TextID = "folder.badslash"
	textTooLong          kit.TextID = "folder.toolong"
	textTaken            kit.TextID = "folder.taken"
	textNoFolder         kit.TextID = "folder.nofolder"
	textTakenMeanwhile   kit.TextID = "folder.taken.meanwhile"
	textNotOpen          kit.TextID = "folder.notopen"
	textNoEntry          kit.TextID = "folder.noentry"
	textNoLinks          kit.TextID = "folder.nolinks"
	textExplainNewFile   kit.TextID = "folder.explain.new.file"
	textExplainNewFolder kit.TextID = "folder.explain.new.folder"
	textExplainNewLink   kit.TextID = "folder.explain.new.link"
	textExplainRename    kit.TextID = "folder.explain.rename"
)

func changeEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNewFile:          "new file",
		textNewFolder:        "new folder",
		textNewLink:          "new link",
		textCreate:           "create",
		textNameField:        "Name",
		textNewHint:          "a/b also makes the folder a",
		textRenameHint:       "Typing replaces the name up to its ending.",
		textTargetHint:       "Relative to the folder of the link, or from /",
		textNeedsName:        "A name is needed.",
		textNeedsTarget:      "A target is needed.",
		textReserved:         "This name is reserved.",
		textBadSlash:         "A / cannot stand here.",
		textTooLong:          "This name is too long.",
		textTaken:            "This name is taken.",
		textNoFolder:         "A file with this name stands in the way.",
		textTakenMeanwhile:   "Nothing changed: the name is taken.",
		textNotOpen:          "No folder is open.",
		textNoEntry:          "No entry is marked.",
		textNoLinks:          "Links cannot be made here.",
		textExplainNewFile:   "Creates an empty file in this folder.",
		textExplainNewFolder: "Creates a folder in this folder.",
		textExplainNewLink:   "Creates a symbolic link in this folder.",
		textExplainRename:    "Gives the marked entry another name. Several selected ones get theirs in a list.",
	}
}

func changeGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNewFile:          "Neue Datei",
		textNewFolder:        "Neuer Ordner",
		textNewLink:          "Neuer Link",
		textCreate:           "Anlegen",
		textNameField:        "Name",
		textNewHint:          "a/b legt auch den Ordner a an",
		textRenameHint:       "Tippen ersetzt den Namen bis zur Endung.",
		textTargetHint:       "Vom Ordner des Links aus oder ab /",
		textNeedsName:        "Es fehlt ein Name.",
		textNeedsTarget:      "Es fehlt ein Ziel.",
		textReserved:         "Dieser Name ist reserviert.",
		textBadSlash:         "Ein / kann hier nicht stehen.",
		textTooLong:          "Dieser Name ist zu lang.",
		textTaken:            "Dieser Name ist vergeben.",
		textNoFolder:         "Eine Datei mit diesem Namen ist im Weg.",
		textTakenMeanwhile:   "Nichts geändert: Der Name ist vergeben.",
		textNotOpen:          "Kein Ordner ist offen.",
		textNoEntry:          "Kein Eintrag ist markiert.",
		textNoLinks:          "Hier lassen sich keine Links anlegen.",
		textExplainNewFile:   "Legt in diesem Ordner eine leere Datei an.",
		textExplainNewFolder: "Legt in diesem Ordner einen Ordner an.",
		textExplainNewLink:   "Legt in diesem Ordner einen symbolischen Link an.",
		textExplainRename:    "Gibt dem markierten Eintrag einen anderen Namen. Mehrere ausgewählte bekommen ihre in einer Liste.",
	}
}
