package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textProduct      kit.TextID = "files.product"
	textTooSmall     kit.TextID = "files.toosmall"
	textEmpty        kit.TextID = "files.empty"
	textNoGit        kit.TextID = "files.git.none"
	textRoot         kit.TextID = "files.root"
	textThisDevice   kit.TextID = "files.thisdevice"
	textThemeNow     kit.TextID = "files.theme"
	textFiles        kit.TextID = "files.area"
	textExplainFiles kit.TextID = "files.explain.area"

	textNotHere kit.TextID = "files.refuse.here"
	// textEntryChanged says why an action of a context menu did not run.
	textEntryChanged kit.TextID = "files.refuse.entry"
	// TextArchive says why something does not work in an archive.
	TextArchive kit.TextID = "files.refuse.archive"
	// TextNotOnWindows says so of what qfiles cannot do there yet.
	TextNotOnWindows kit.TextID = "files.refuse.windows"
	textOneTab       kit.TextID = "files.refuse.onetab"
	textNoKind       kit.TextID = "files.refuse.kind"

	textNoQuestion    kit.TextID = "files.refuse.noquestion"
	textQuestionWaits kit.TextID = "files.question"
	textKeyAnswer     kit.TextID = "files.key.answer"
	textExplainAnswer kit.TextID = "files.explain.answer"

	textOK          kit.TextID = "files.ok"
	textCancel      kit.TextID = "files.cancel"
	textForAll      kit.TextID = "files.forall"
	textOnlyThis    kit.TextID = "files.onlythis"
	textLeaveTab    kit.TextID = "files.leave.tab"
	textLeaveAll    kit.TextID = "files.leave.all"
	textQuitDiscard kit.TextID = "files.leave.quit"
	textLeaveWork   kit.TextID = "files.leave.work"
	textWorkStops   kit.TextID = "files.leave.workstops"
	textQuitStop    kit.TextID = "files.leave.quitstop"

	textNoCaller        kit.TextID = "files.refuse.caller"
	textKeyQuitStay     kit.TextID = "files.key.quit.stay"
	textExplainQuitStay kit.TextID = "files.explain.quit.stay"

	textKeyTheme    kit.TextID = "files.key.theme"
	textKeyLanguage kit.TextID = "files.key.language"
	textKeyTabNew   kit.TextID = "files.key.tab.new"
	textKeyTabClose kit.TextID = "files.key.tab.close"
	textKeyTabLeft  kit.TextID = "files.key.tab.left"
	textKeyTabRight kit.TextID = "files.key.tab.right"

	textExplainQuit     kit.TextID = "files.explain.quit"
	textExplainTheme    kit.TextID = "files.explain.theme"
	textExplainLanguage kit.TextID = "files.explain.language"
	textExplainTabNew   kit.TextID = "files.explain.tab.new"
	textExplainTabClose kit.TextID = "files.explain.tab.close"
	textExplainTabList  kit.TextID = "files.explain.tab.list"
	textExplainTabPrev  kit.TextID = "files.explain.tab.prev"
	textExplainTabNext  kit.TextID = "files.explain.tab.next"
	textExplainTabLeft  kit.TextID = "files.explain.tab.left"
	textExplainTabRight kit.TextID = "files.explain.tab.right"
)

func frameTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{i18n.English: frameEnglish(), i18n.German: frameGerman()}
}

func frameEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textProduct:    "Qatlas Files",
		textNoGit:      "no Git state",
		textTooSmall:   "The terminal is too small.",
		textEmpty:      "No tab is open. {tab.new} opens one, {quit} quits.",
		textRoot:       "You are root",
		textThisDevice: "this device",
		textThemeNow:   "Theme: %s",
		textFiles:      "Files", textExplainFiles: "Shows the open tabs.",
		textNotHere:      "This does not work here.",
		textEntryChanged: "The entry or the selection has changed. Nothing was done.",
		TextArchive:      "This does not work in an archive, which is open for reading only.",

		TextNotOnWindows: "qfiles cannot do this on Windows yet.",
		textOneTab:       "Only one tab is open. Open another with {tab.new}.",
		textNoKind:       "qfiles cannot open this here: %q",

		textNoQuestion:    "No question waits for an answer.",
		textQuestionWaits: "question: {answer}",
		textKeyAnswer:     "answer",
		textExplainAnswer: "Shows a question that came up while you were typing.",

		textOK:          "ok",
		textCancel:      "cancel",
		textForAll:      "for all: yes",
		textOnlyThis:    "for all: no",
		textLeaveTab:    "%s has unsaved changes. Discard them?",
		textLeaveAll:    "Some tabs have unsaved changes. Discard them and quit?",
		textQuitDiscard: "discard and quit",
		textLeaveWork:   "Jobs are still running. Stop them and quit?",
		textWorkStops:   "What is complete by then stays. The rest is not done.",
		textQuitStop:    "stop and quit",

		textNoCaller:        "The calling shell does not follow qfiles. See qfiles help shell.",
		textKeyQuitStay:     "quit here",
		textExplainQuitStay: "Quits qfiles and leaves the calling shell in its folder.",

		textKeyTheme:    "theme",
		textKeyLanguage: "language",
		textKeyTabNew:   "new tab",
		textKeyTabClose: "close tab",
		textKeyTabLeft:  "move tab left",
		textKeyTabRight: "move tab right",

		textExplainQuit:     "Quits qfiles and asks first when changes are unsaved.",
		textExplainTheme:    "Changes to the next theme.",
		textExplainLanguage: "Changes between English and German.",
		textExplainTabNew:   "Opens the marked entry or the current place in a new tab.",
		textExplainTabClose: "Closes the tab and asks first when changes are unsaved.",
		textExplainTabList:  "Lists all open tabs to switch, move or close them.",
		textExplainTabPrev:  "Switches to the tab on the left.",
		textExplainTabNext:  "Switches to the tab on the right.",
		textExplainTabLeft:  "Moves the tab one place to the left.",
		textExplainTabRight: "Moves the tab one place to the right.",

		textRoot + WindowsEnding: "You are administrator",
	}
}

func frameGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textProduct:    "Qatlas Files",
		textNoGit:      "kein Git-Status",
		textTooSmall:   "Das Terminal ist zu klein.",
		textEmpty:      "Kein Tab offen. {tab.new} öffnet einen, {quit} beendet.",
		textRoot:       "Du bist root",
		textThisDevice: "dieses Gerät",
		textThemeNow:   "Theme: %s",
		textFiles:      "Dateien", textExplainFiles: "Zeigt die offenen Tabs.",
		textNotHere:      "Das geht hier nicht.",
		textEntryChanged: "Der Eintrag oder die Auswahl hat sich geändert. Nichts wurde ausgeführt.",
		TextArchive:      "Das geht nicht in einem Archiv, es ist nur zum Lesen offen.",

		TextNotOnWindows: "Das kann qfiles unter Windows noch nicht.",
		textOneTab:       "Nur ein Tab ist offen. Öffne einen weiteren mit {tab.new}.",
		textNoKind:       "qfiles kann das hier nicht öffnen: %q",

		textNoQuestion:    "Keine Frage wartet auf eine Antwort.",
		textQuestionWaits: "Frage: {answer}",
		textKeyAnswer:     "Antworten",
		textExplainAnswer: "Zeigt eine Frage, die während der Eingabe gekommen ist.",

		textOK:          "OK",
		textCancel:      "Abbrechen",
		textForAll:      "für alle: ja",
		textOnlyThis:    "für alle: nein",
		textLeaveTab:    "%s hat ungespeicherte Änderungen. Verwerfen?",
		textLeaveAll:    "Einige Tabs haben ungespeicherte Änderungen. Verwerfen und beenden?",
		textQuitDiscard: "Verwerfen und beenden",
		textLeaveWork:   "Es laufen noch Aufträge. Abbrechen und beenden?",
		textWorkStops:   "Was bis dahin fertig ist, bleibt. Der Rest geschieht nicht.",
		textQuitStop:    "Abbrechen und beenden",

		textNoCaller:        "Die aufrufende Shell folgt qfiles nicht. Siehe qfiles help shell.",
		textKeyQuitStay:     "Hier beenden",
		textExplainQuitStay: "Beendet qfiles und lässt die aufrufende Shell in ihrem Ordner.",

		textKeyTheme:    "Theme",
		textKeyLanguage: "Sprache",
		textKeyTabNew:   "Neuer Tab",
		textKeyTabClose: "Tab schließen",
		textKeyTabLeft:  "Tab nach links",
		textKeyTabRight: "Tab nach rechts",

		textExplainQuit:     "Beendet qfiles und fragt vorher bei ungespeicherten Änderungen.",
		textExplainTheme:    "Wechselt zum nächsten Theme.",
		textExplainLanguage: "Wechselt zwischen Englisch und Deutsch.",
		textExplainTabNew:   "Öffnet den markierten Eintrag oder den aktuellen Ort in einem neuen Tab.",
		textExplainTabClose: "Schließt den Tab und fragt vorher bei ungespeicherten Änderungen.",
		textExplainTabList:  "Zeigt alle offenen Tabs zum Wechseln, Verschieben und Schließen.",
		textExplainTabPrev:  "Wechselt zum Tab links davon.",
		textExplainTabNext:  "Wechselt zum Tab rechts davon.",
		textExplainTabLeft:  "Verschiebt den Tab um einen Platz nach links.",
		textExplainTabRight: "Verschiebt den Tab um einen Platz nach rechts.",

		textRoot + WindowsEnding: "Du bist Administrator",
	}
}
