package editor

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textOpenWith        kit.TextID = "openwith.name"
	textExplainOpenWith kit.TextID = "openwith.explain"
	textNoFileMarked    kit.TextID = "openwith.nofile"
	textColumnProgram   kit.TextID = "openwith.program"
	textColumnCommand   kit.TextID = "openwith.command"
	textOwnEditor       kit.TextID = "openwith.own"
	textExternalEditor  kit.TextID = "openwith.external"
	textNoProgram       kit.TextID = "openwith.noprogram"
	textNotOpened       kit.TextID = "openwith.notopened"
	textNoMemory        kit.TextID = "openwith.nomemory"
	textTooMuch         kit.TextID = "openwith.toomuch"
	textRuns            kit.TextID = "openwith.runs"
	textRunsAlready     kit.TextID = "openwith.already"
	textProgramFailed   kit.TextID = "openwith.failed"
	textUnchanged       kit.TextID = "openwith.unchanged"
	textStillOpen       kit.TextID = "openwith.still"
	textStillOpenThen   kit.TextID = "openwith.still.then"
	textTakeOver        kit.TextID = "openwith.take"
	textElseLost        kit.TextID = "openwith.lost"
	textOverElseLost    kit.TextID = "openwith.over"
	textSaveAgain       kit.TextID = "openwith.again"
	textSystemProgram   kit.TextID = "openwith.system"
	textHandedOver      kit.TextID = "openwith.handed"
	textWouldRun        kit.TextID = "openwith.wouldrun"
	textScript          kit.TextID = "openwith.script"
	textCopyLeft        kit.TextID = "openwith.copyleft"
)

func externalEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpenWith:        "open with",
		textExplainOpenWith: "Opens the file in another editor or in a program from your settings.",
		textNoFileMarked:    "No file is marked.",
		textColumnProgram:   "Program",
		textColumnCommand:   "Command",
		textOwnEditor:       "editor of qfiles",
		textExternalEditor:  "external editor",
		textNoProgram:       "This program cannot start: %s",
		textNotOpened:       "Not opened in %s: %s",
		textNoMemory:        "Only root can read this file, and this device has no folder in memory for a copy. It opens only in the editor of qfiles.",
		textTooMuch:         "The file is larger than 64 MiB.",
		textRuns:            "%s has %s open",
		textRunsAlready:     "This file is open in a program already.",
		textProgramFailed:   "%s failed, and %s stays as it was: %s",
		textUnchanged:       "Nothing changed: %s",
		textStillOpen:       "%s ended at once. Another window may still show %s.",
		textStillOpenThen:   "Save there first, then take the changes over. Cancelling removes the copy.",
		textTakeOver:        "take over",
		textElseLost:        "Cancelling loses your changes.",
		textOverElseLost:    "Overwriting loses what is only in the file. Cancelling loses your changes.",
		textSaveAgain:       "save again",
		textSystemProgram:   "Windows default program",
		textHandedOver:      "%s has %s now. qfiles cannot tell when you are done there.",
		textWouldRun:        "Windows would run %s and not show it. qfiles does not start it this way.",
		textScript:          "A .cmd or .bat file would read the path of the copy as a command. Name the program itself.",
		textCopyLeft:        "The copy in %s could not be removed: %s. qfiles tries again when it ends.",
	}
}

func externalGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpenWith:        "Öffnen mit",
		textExplainOpenWith: "Öffnet die Datei in einem anderen Editor oder in einem Programm aus deinen Einstellungen.",
		textNoFileMarked:    "Keine Datei ist markiert.",
		textColumnProgram:   "Programm",
		textColumnCommand:   "Befehl",
		textOwnEditor:       "Editor von qfiles",
		textExternalEditor:  "Externer Editor",
		textNoProgram:       "Das Programm lässt sich nicht starten: %s",
		textNotOpened:       "Nicht mit %s geöffnet: %s",
		textNoMemory:        "Nur root darf diese Datei lesen, und dieses Gerät hat keinen Ordner im Arbeitsspeicher für eine Kopie. Sie öffnet sich nur im Editor von qfiles.",
		textTooMuch:         "Die Datei ist größer als 64 MiB.",
		textRuns:            "%s hat %s offen",
		textRunsAlready:     "Diese Datei ist schon in einem Programm offen.",
		textProgramFailed:   "%s ist fehlgeschlagen, %s bleibt wie zuvor: %s",
		textUnchanged:       "Nichts geändert: %s",
		textStillOpen:       "%s hat sich sofort beendet. Ein anderes Fenster zeigt %s vielleicht noch.",
		textStillOpenThen:   "Speichere zuerst dort und übernimm dann die Änderungen. Abbrechen entfernt die Kopie.",
		textTakeOver:        "Übernehmen",
		textElseLost:        "Abbrechen verwirft deine Änderungen.",
		textOverElseLost:    "Überschreiben verwirft, was nur in der Datei steht. Abbrechen verwirft deine Änderungen.",
		textSaveAgain:       "Erneut speichern",
		textSystemProgram:   "Standardprogramm von Windows",
		textHandedOver:      "%s hat %s jetzt. qfiles kann nicht erkennen, wann du dort fertig bist.",
		textWouldRun:        "Windows würde %s ausführen und nicht anzeigen. So startet qfiles die Datei nicht.",
		textScript:          "Eine .cmd- oder .bat-Datei läse den Pfad der Kopie als Befehl. Nenne das Programm selbst.",
		textCopyLeft:        "Die Kopie in %s ließ sich nicht entfernen: %s. qfiles versucht es beim Beenden noch einmal.",
	}
}
