package project

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textBlame          kit.TextID = "project.blame"
	textBlameBack      kit.TextID = "project.blame.back"
	textBlameEndSearch kit.TextID = "project.blame.endsearch"
	textBlameForward   kit.TextID = "project.blame.forward"
	textBlameNext      kit.TextID = "project.blame.next"
	textBlamePrev      kit.TextID = "project.blame.prev"
	textBlameShow      kit.TextID = "project.blame.show"
	textBlameSearch    kit.TextID = "project.blame.search"
	textBlameSearchIn  kit.TextID = "project.blame.searchfield"

	textExplainBlame        kit.TextID = "project.explain.blame"
	textExplainBlameBack    kit.TextID = "project.explain.blame.back"
	textExplainBlameForward kit.TextID = "project.explain.blame.forward"
	textExplainBlameNext    kit.TextID = "project.explain.blame.next"
	textExplainBlamePrev    kit.TextID = "project.explain.blame.prev"

	textBlameNoFile      kit.TextID = "project.refuse.blame.file"
	textBlameOne         kit.TextID = "project.refuse.blame.one"
	textBlameWait        kit.TextID = "project.refuse.blame.wait"
	textBlameUncommitted kit.TextID = "project.refuse.blame.uncommitted"
	textBlameFirst       kit.TextID = "project.refuse.blame.first"
	textBlameShallowEnd  kit.TextID = "project.refuse.blame.shallow"
	textBlameNewest      kit.TextID = "project.refuse.blame.newest"
	textBlameNoSearch    kit.TextID = "project.refuse.blame.nosearch"
	textBlameNoMatch     kit.TextID = "project.blame.nomatch"

	textBlameNotFile    kit.TextID = "project.blame.notfile"
	textBlameNoRepo     kit.TextID = "project.blame.norepo"
	textBlameNotTracked kit.TextID = "project.blame.nottracked"
	textBlameNoCommits  kit.TextID = "project.blame.nocommits"
	textBlameBinary     kit.TextID = "project.blame.binary"
	textBlameEmpty      kit.TextID = "project.blame.empty"

	textBlameTree         kit.TextID = "project.blame.tree"
	textBlameAt           kit.TextID = "project.blame.at"
	textBlameReading      kit.TextID = "project.blame.reading"
	textBlameLoading      kit.TextID = "project.blame.loading"
	textBlameStopped      kit.TextID = "project.blame.stopped"
	textBlameCut          kit.TextID = "project.blame.cut"
	textBlameShallow      kit.TextID = "project.blame.shallowclone"
	textBlameNotCommitted kit.TextID = "project.blame.notcommitted"
)

func blameEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textBlame:          "blame",
		textBlameBack:      "back",
		textBlameEndSearch: "end search",
		textBlameForward:   "forward",
		textBlameNext:      "next match",
		textBlamePrev:      "previous match",
		textBlameShow:      "commit",
		textBlameSearch:    "Search in the file",
		textBlameSearchIn:  "Text",

		textExplainBlame:        "Shows beside each line of the marked file the commit that last changed it.",
		textExplainBlameBack:    "Shows the file as it was before the commit of the marked line.",
		textExplainBlameForward: "Goes back to the newer version of the file.",
		textExplainBlameNext:    "Goes to the next match of the search.",
		textExplainBlamePrev:    "Goes to the previous match of the search.",

		textBlameNoFile:      "Mark a file, or open one, to blame it.",
		textBlameOne:         "Select one file to blame.",
		textBlameWait:        "The commits are still loading.",
		textBlameUncommitted: "This line is not committed yet, so it has no commit.",
		textBlameFirst:       "The marked line comes from the first version of the file, so no version lies before it.",
		textBlameShallowEnd:  "This clone is shallow and has no commit before the marked one.",
		textBlameNewest:      "This is the newest version.",
		textBlameNoSearch:    "Search for a text first.",
		textBlameNoMatch:     "No match for %s.",

		textBlameNotFile:    "This is not a regular file, so there is nothing to blame.",
		textBlameNoRepo:     "This file is not in a Git repository.",
		textBlameNotTracked: "Git does not have this file in this version. It may be new, ignored or not part of the repository.",
		textBlameNoCommits:  "The repository has no commit yet.",
		textBlameBinary:     "This is a binary file, which has no lines to blame.",
		textBlameEmpty:      "The file is empty, so there is no line to blame.",

		textBlameTree:         "working tree",
		textBlameAt:           "at %s",
		textBlameReading:      "Reading the file…",
		textBlameLoading:      "Loading the commits… esc stops.",
		textBlameStopped:      "Stopped before the commits were loaded. Reload loads them again.",
		textBlameCut:          "Only the first %d lines are shown.",
		textBlameShallow:      "This clone is shallow, so its older history is missing.",
		textBlameNotCommitted: "Not committed",
	}
}

func blameGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textBlame:          "Blame",
		textBlameBack:      "Zurück",
		textBlameEndSearch: "Suche beenden",
		textBlameForward:   "Vor",
		textBlameNext:      "Nächster Treffer",
		textBlamePrev:      "Voriger Treffer",
		textBlameShow:      "Commit",
		textBlameSearch:    "In der Datei suchen",
		textBlameSearchIn:  "Text",

		textExplainBlame:        "Zeigt neben jeder Zeile der markierten Datei den Commit, der sie zuletzt geändert hat.",
		textExplainBlameBack:    "Zeigt die Datei, wie sie vor dem Commit der markierten Zeile war.",
		textExplainBlameForward: "Geht zurück zur neueren Version der Datei.",
		textExplainBlameNext:    "Geht zum nächsten Treffer der Suche.",
		textExplainBlamePrev:    "Geht zum vorigen Treffer der Suche.",

		textBlameNoFile:      "Markiere eine Datei oder öffne eine, um sie mit Blame anzusehen.",
		textBlameOne:         "Wähle eine Datei für Blame aus.",
		textBlameWait:        "Die Commits werden noch geladen.",
		textBlameUncommitted: "Diese Zeile ist noch nicht committet und hat deshalb keinen Commit.",
		textBlameFirst:       "Die markierte Zeile stammt aus der ersten Version der Datei, davor gibt es keine.",
		textBlameShallowEnd:  "Dieser Klon ist flach und hat keinen Commit vor dem markierten.",
		textBlameNewest:      "Das ist die neueste Version.",
		textBlameNoSearch:    "Suche zuerst nach einem Text.",
		textBlameNoMatch:     "Kein Treffer für %s.",

		textBlameNotFile:    "Das ist keine normale Datei, deshalb gibt es nichts zu zeigen.",
		textBlameNoRepo:     "Diese Datei liegt in keinem Git-Repository.",
		textBlameNotTracked: "Git kennt diese Datei in dieser Version nicht. Sie kann neu, ignoriert oder nicht Teil des Repositorys sein.",
		textBlameNoCommits:  "Das Repository hat noch keinen Commit.",
		textBlameBinary:     "Das ist eine Binärdatei, sie hat keine Zeilen.",
		textBlameEmpty:      "Die Datei ist leer, es gibt keine Zeile.",

		textBlameTree:         "Arbeitsstand",
		textBlameAt:           "bei %s",
		textBlameReading:      "Liest die Datei…",
		textBlameLoading:      "Lädt die Commits… esc bricht ab.",
		textBlameStopped:      "Abgebrochen, bevor die Commits geladen waren. Neu laden holt sie noch einmal.",
		textBlameCut:          "Nur die ersten %d Zeilen werden gezeigt.",
		textBlameShallow:      "Dieser Klon ist flach, deshalb fehlt sein älterer Verlauf.",
		textBlameNotCommitted: "Nicht committet",
	}
}
