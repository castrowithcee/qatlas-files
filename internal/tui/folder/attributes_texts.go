package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textAttributes        kit.TextID = "folder.attributes"
	textExplainAttributes kit.TextID = "folder.explain.attributes"
	textAttributesTitle   kit.TextID = "folder.attributes.title"
	textAttributesJob     kit.TextID = "folder.job.attributes"
	textApply             kit.TextID = "folder.attributes.apply"
	textOwnerSection      kit.TextID = "folder.attributes.owner"
	textFolderRights      kit.TextID = "folder.attributes.folders"
	textFileRights        kit.TextID = "folder.attributes.files"
	textBelow             kit.TextID = "folder.attributes.below"
	textBelowHint         kit.TextID = "folder.attributes.below.hint"
	textBelowChoice       kit.TextID = "folder.attributes.below.choice"
	textOctal             kit.TextID = "folder.attributes.octal"
	textOctalHint         kit.TextID = "folder.attributes.octal.hint"
	textOwnerHint         kit.TextID = "folder.attributes.owner.hint"
	textOwnerStays        kit.TextID = "folder.attributes.owner.stays"
	textMixed             kit.TextID = "folder.attributes.mixed"
	textOthers            kit.TextID = "folder.attributes.others"
	textSpecialBits       kit.TextID = "folder.attributes.special"
	textRead              kit.TextID = "folder.attributes.read"
	textWrite             kit.TextID = "folder.attributes.write"
	textExecute           kit.TextID = "folder.attributes.execute"
	textSetuid            kit.TextID = "folder.attributes.setuid"
	textSetgid            kit.TextID = "folder.attributes.setgid"
	textSticky            kit.TextID = "folder.attributes.sticky"
	textBadOctal          kit.TextID = "folder.attributes.octal.bad"
	textNoAccount         kit.TextID = "folder.attributes.owner.bad"
	textOnlyLinks         kit.TextID = "folder.attributes.links"
	textNothingToChange   kit.TextID = "folder.attributes.nothing"
	textCounting          kit.TextID = "folder.attributes.counting"
	textAskBelow          kit.TextID = "folder.attributes.ask"
	textBelowThen         kit.TextID = "folder.attributes.ask.then"
	textUncounted         kit.TextID = "folder.attributes.uncounted"
	textDeclined          kit.TextID = "folder.declined"
)

func attributesEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textAttributes:        "permissions",
		textExplainAttributes: "Changes permissions, owner and group of the selected or marked entries.",
		textAttributesTitle:   "Permissions and owner",
		textAttributesJob:     "permissions of %s",
		textApply:             "apply",
		textOwnerSection:      "Owner",
		textFolderRights:      "Permissions of folders",
		textFileRights:        "Permissions of files",
		textBelow:             "Content",
		textBelowHint:         "Links stay as they are, and so does what they lead to.",
		textBelowChoice:       "everything in the folders too",
		textOctal:             "Octal",
		textOctalHint:         "Such as 0640. A ? leaves the digit as it is.",
		textOwnerHint:         "A name or a number. Empty leaves it as it is.",
		textOwnerStays:        "stays as it is",
		textMixed:             "mixed, stays: %s",
		textOthers:            "Others",
		textSpecialBits:       "Special",
		textRead:              "read",
		textWrite:             "write",
		textExecute:           "execute",
		textSetuid:            "setuid",
		textSetgid:            "setgid",
		textSticky:            "sticky",
		textBadOctal:          "This takes three or four digits from 0 to 7.",
		textNoAccount:         "The host does not know this name.",
		textOnlyLinks:         "A link has no permissions of its own.",
		textNothingToChange:   "Nothing to change.",
		textCounting:          "Counting the entries…",
		textAskBelow:          "Change %d entries?",
		textBelowThen:         "Folders: %d, files: %d. This cannot be undone.",
		textUncounted:         "Folders you may not read, with more in them: %d",
		textDeclined:          "Nothing was changed.",
	}
}

func attributesGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textAttributes:        "Rechte",
		textExplainAttributes: "Ändert Rechte, Besitzer und Gruppe der ausgewählten oder des markierten Eintrags.",
		textAttributesTitle:   "Rechte und Besitzer",
		textAttributesJob:     "Rechte von %s",
		textApply:             "Anwenden",
		textOwnerSection:      "Besitzer",
		textFolderRights:      "Rechte der Ordner",
		textFileRights:        "Rechte der Dateien",
		textBelow:             "Inhalt",
		textBelowHint:         "Links und das, wohin sie führen, bleiben unverändert.",
		textBelowChoice:       "auch alles in den Ordnern",
		textOctal:             "Oktal",
		textOctalHint:         "Etwa 0640. Ein ? lässt die Stelle, wie sie ist.",
		textOwnerHint:         "Ein Name oder eine Nummer. Leer bleibt er, wie er ist.",
		textOwnerStays:        "bleibt, wie er ist",
		textMixed:             "gemischt, bleibt: %s",
		textOthers:            "Andere",
		textSpecialBits:       "Besondere",
		textRead:              "Lesen",
		textWrite:             "Schreiben",
		textExecute:           "Ausführen",
		textSetuid:            "setuid",
		textSetgid:            "setgid",
		textSticky:            "sticky",
		textBadOctal:          "Hier stehen drei oder vier Ziffern von 0 bis 7.",
		textNoAccount:         "Der Host kennt diesen Namen nicht.",
		textOnlyLinks:         "Ein Link hat keine eigenen Rechte.",
		textNothingToChange:   "Nichts zu ändern.",
		textCounting:          "Zählt die Einträge…",
		textAskBelow:          "%d Einträge ändern?",
		textBelowThen:         "Ordner: %d, Dateien: %d. Das lässt sich nicht rückgängig machen.",
		textUncounted:         "Ordner ohne Leserecht, deren Inhalt dazukommt: %d",
		textDeclined:          "Nichts geändert.",
	}
}
