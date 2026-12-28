package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textOwnerMarks     kit.TextID = "folder.security.owner"
	textAccess         kit.TextID = "folder.security.access"
	textAddEntry       kit.TextID = "folder.security.new"
	textAccountHint    kit.TextID = "folder.security.owner.hint"
	textMarksSet       kit.TextID = "folder.security.marks.set"
	textMarksClear     kit.TextID = "folder.security.marks.clear"
	textInherit        kit.TextID = "folder.security.inherit"
	textInheritHint    kit.TextID = "folder.security.inherit.hint"
	textInheritIsOn    kit.TextID = "folder.security.inherit.is.on"
	textInheritIsOff   kit.TextID = "folder.security.inherit.is.off"
	textInheritDiffers kit.TextID = "folder.security.inherit.differs"
	textInheritOn      kit.TextID = "folder.security.inherit.on"
	textInheritCopy    kit.TextID = "folder.security.inherit.copy"
	textInheritDrop    kit.TextID = "folder.security.inherit.drop"
	textInheritChosen  kit.TextID = "folder.security.inherit.chosen"
	textListMissing    kit.TextID = "folder.security.open"
	textAllowLevel     kit.TextID = "folder.security.allow"
	textDenyLevel      kit.TextID = "folder.security.deny"
	textRemoveEntry    kit.TextID = "folder.security.remove"
	textOwnEntry       kit.TextID = "folder.security.entry"
	textOwnEntryHint   kit.TextID = "folder.security.entry.hint"
	textSpecialHint    kit.TextID = "folder.security.special.hint"
	textInheritedEntry kit.TextID = "folder.security.inherited"
	textInheritedHint  kit.TextID = "folder.security.inherited.hint"
	textOnlySome       kit.TextID = "folder.security.some"
	textEntryWas       kit.TextID = "folder.security.was"
	textAllGetIt       kit.TextID = "folder.security.some.note"
	textOnlyHere       kit.TextID = "folder.security.here"
	textOnlyInside     kit.TextID = "folder.security.inside"
	textPartly         kit.TextID = "folder.security.partly"
	textNewAccount     kit.TextID = "folder.security.new.account"
	textNewAccountHint kit.TextID = "folder.security.new.account.hint"
	textNewRightsHint  kit.TextID = "folder.security.new.rights.hint"
	textBelowThenUndo  kit.TextID = "folder.security.ask.then"
	textLosingTitle    kit.TextID = "folder.security.losing.title"
	textLosing         kit.TextID = "folder.security.losing"
	textLosingThen     kit.TextID = "folder.security.losing.then"
	textLosingFirst    kit.TextID = "folder.security.losing.first"
	textLosingYes      kit.TextID = "folder.security.losing.yes"
)

func securityEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOwnerMarks:     "Owner and attributes",
		textAccess:         "Access list",
		textAddEntry:       "New entry",
		textAccountHint:    `A name such as PC\me. Empty leaves it as it is.`,
		textMarksSet:       "Attributes on",
		textMarksClear:     "Attributes off",
		textInherit:        "Inheritance",
		textInheritHint:    "Whether the entries of the folder it is in count here as well. Turned off, they stay as own entries or go.",
		textInheritIsOn:    "stays on",
		textInheritIsOff:   "stays off",
		textInheritDiffers: "stays, on for some and off for others",
		textInheritOn:      "on",
		textInheritCopy:    "off, keep entries",
		textInheritDrop:    "off, drop entries",
		textInheritChosen:  "Only for the chosen entries. What is in the folders goes on taking over.",
		textListMissing:    "Without a list everybody may do everything. A new entry comes in addition to that.",
		textAllowLevel:     "allow %s",
		textDenyLevel:      "deny %s",
		textRemoveEntry:    "remove",
		textOwnEntry:       "Entry",
		textOwnEntryHint:   "Stays as it is until you choose something else.",
		textSpecialHint:    "Finer rights than read, modify or full. They stay as they are until you choose something else.",
		textInheritedEntry: "Inherited",
		textInheritedHint:  "Comes from the folder and changes there. Turn the inheritance off to change it here.",
		textOnlySome:       "only some",
		textEntryWas:       "Now: %s.",
		textAllGetIt:       "All chosen entries get this.",
		textOnlyHere:       "only this folder",
		textOnlyInside:     "only what is inside",
		textPartly:         "not for everything inside",
		textNewAccount:     "Account",
		textNewAccountHint: `A name such as PC\me, or several with a ; between them.`,
		textNewRightsHint:  "In a folder this is for everything inside as well.",
		textBelowThenUndo:  "Folders: %d, files: %d. Undo takes it back.",
		textLosingTitle:    "Your own access",
		textLosing:         "Take rights away from yourself? Entries: %d",
		textLosingThen:     "After that you may no longer read them, change them or give out their rights. Undo may then fail as well.",
		textLosingFirst:    "The first one: %s",
		textLosingYes:      "take them away",
	}
}

func securityGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOwnerMarks:     "Besitzer und Attribute",
		textAccess:         "Zugriffsliste",
		textAddEntry:       "Neuer Eintrag",
		textAccountHint:    `Ein Name wie PC\ich. Leer bleibt er, wie er ist.`,
		textMarksSet:       "Attribute an",
		textMarksClear:     "Attribute aus",
		textInherit:        "Vererbung",
		textInheritHint:    "Ob die Einträge des Ordners darüber auch hier gelten. Schaltest du sie aus, bleiben diese als eigene oder fallen weg.",
		textInheritIsOn:    "bleibt an",
		textInheritIsOff:   "bleibt aus",
		textInheritDiffers: "bleibt, bei einigen an und bei anderen aus",
		textInheritOn:      "an",
		textInheritCopy:    "aus, Einträge behalten",
		textInheritDrop:    "aus, Einträge verwerfen",
		textInheritChosen:  "Nur für die ausgewählten Einträge. Was in den Ordnern liegt, erbt weiter.",
		textListMissing:    "Ohne Liste darf jeder alles. Ein neuer Eintrag kommt dazu.",
		textAllowLevel:     "%s erlauben",
		textDenyLevel:      "%s verweigern",
		textRemoveEntry:    "entfernen",
		textOwnEntry:       "Eintrag",
		textOwnEntryHint:   "Bleibt, wie er ist, bis du etwas anderes wählst.",
		textSpecialHint:    "Feinere Rechte als Lesen, Ändern oder Vollzugriff. Sie bleiben, wie sie sind, bis du etwas anderes wählst.",
		textInheritedEntry: "Geerbt",
		textInheritedHint:  "Kommt vom Ordner und ändert sich dort. Schalte die Vererbung aus, um ihn hier zu ändern.",
		textOnlySome:       "nur einige",
		textEntryWas:       "Jetzt: %s.",
		textAllGetIt:       "Alle ausgewählten Einträge bekommen das.",
		textOnlyHere:       "nur dieser Ordner",
		textOnlyInside:     "nur der Inhalt",
		textPartly:         "nicht für den ganzen Inhalt",
		textNewAccount:     "Konto",
		textNewAccountHint: `Ein Name wie PC\ich oder mehrere mit einem ; dazwischen.`,
		textNewRightsHint:  "Bei einem Ordner gilt das auch für alles darin.",
		textBelowThenUndo:  "Ordner: %d, Dateien: %d. Rückgängig nimmt es zurück.",
		textLosingTitle:    "Dein eigener Zugriff",
		textLosing:         "Dir selbst Rechte nehmen? Einträge: %d",
		textLosingThen:     "Danach darfst du sie nicht mehr lesen, ändern oder ihre Rechte vergeben. Auch Rückgängig kann dann scheitern.",
		textLosingFirst:    "Der erste: %s",
		textLosingYes:      "Rechte nehmen",
	}
}
