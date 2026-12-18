package jobs

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	textName    kit.TextID = "jobs.name"
	textNoJobs  kit.TextID = "jobs.none"
	textMore    kit.TextID = "jobs.more"
	textStop    kit.TextID = "jobs.stop"
	textRetry   kit.TextID = "jobs.retry"
	textClear   kit.TextID = "jobs.clear"
	textCount   kit.TextID = "jobs.count"
	textWaiting kit.TextID = "jobs.waiting"
	textRunning kit.TextID = "jobs.running"
	textDone    kit.TextID = "jobs.done"
	textFailed  kit.TextID = "jobs.failed"
	textStopped kit.TextID = "jobs.stopped"

	textCounting      kit.TextID = "jobs.counting"
	textFailuresTitle kit.TextID = "jobs.failures"
	textOutputTitle   kit.TextID = "jobs.output"

	textColumnJob   kit.TextID = "jobs.column.job"
	textColumnState kit.TextID = "jobs.column.state"
	textColumnDone  kit.TextID = "jobs.column.done"
	textColumnSpeed kit.TextID = "jobs.column.speed"

	textMarkActive  kit.TextID = "jobs.mark.active"
	textMarkFailed  kit.TextID = "jobs.mark.failed"
	textTellDone    kit.TextID = "jobs.tell.done"
	textTellFailed  kit.TextID = "jobs.tell.failed"
	textTellStopped kit.TextID = "jobs.tell.stopped"

	textNoActive kit.TextID = "jobs.refuse.active"
	textNoFailed kit.TextID = "jobs.refuse.failed"
	textNoEnded  kit.TextID = "jobs.refuse.ended"

	textExplainOpen  kit.TextID = "jobs.explain.open"
	textExplainStop  kit.TextID = "jobs.explain.stop"
	textExplainRetry kit.TextID = "jobs.explain.retry"
	textExplainClear kit.TextID = "jobs.explain.clear"

	textIntoItself    kit.TextID = "jobs.why.intoitself"
	textSameFile      kit.TextID = "jobs.why.samefile"
	textSpecial       kit.TextID = "jobs.why.special"
	textChanged       kit.TextID = "jobs.why.changed"
	textNoSpace       kit.TextID = "jobs.why.nospace"
	textNotEmpty      kit.TextID = "jobs.why.notempty"
	textExists        kit.TextID = "jobs.why.exists"
	textNoGit         kit.TextID = "jobs.why.nogit"
	textNoLogin       kit.TextID = "jobs.why.nologin"
	textNoOrigin      kit.TextID = "jobs.why.noorigin"
	textUndone        kit.TextID = "jobs.why.undone"
	textBusy          kit.TextID = "jobs.why.busy"
	textGone          kit.TextID = "jobs.why.gone"
	textNoArchive     kit.TextID = "jobs.why.noarchive"
	textNothingToPack kit.TextID = "jobs.why.nothingtopack"
	textNotAnArchive  kit.TextID = "jobs.why.notanarchive"
	textUnsafe        kit.TextID = "jobs.why.unsafe"
	textEncrypted     kit.TextID = "jobs.why.encrypted"
	textDamaged       kit.TextID = "jobs.why.damaged"
)

var stateTexts = map[jobs.State]kit.TextID{
	jobs.Waiting: textWaiting, jobs.Running: textRunning, jobs.Done: textDone, jobs.Failed: textFailed, jobs.Stopped: textStopped,
}

func texts() i18n.Catalogs[kit.TextID] {
	out := i18n.Catalogs[kit.TextID]{i18n.English: english(), i18n.German: german()}
	for lang, about := range fileinfo.Texts() {
		maps.Copy(out[lang], about)
	}
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:    "Jobs",
		textNoJobs:  "No job ran yet. Copying, moving and deleting files makes one.",
		textMore:    "  More: {enter}",
		textStop:    "cancel",
		textRetry:   "start",
		textClear:   "empty",
		textWaiting: "waiting",
		textRunning: "running",
		textDone:    "done",
		textFailed:  "failed",
		textStopped: "stopped",

		textCount:         "%d of %d files, %s of %s",
		textCounting:      "%d files done, %d found, %s of %s",
		textFailuresTitle: "Left out",
		textOutputTitle:   "Output",

		textColumnJob:   "Job",
		textColumnState: "State",
		textColumnDone:  "Done",
		textColumnSpeed: "Speed",

		textMarkActive:  "jobs: %d, %s",
		textMarkFailed:  "job failed",
		textTellDone:    "Done: %s",
		textTellFailed:  "Not complete: %s. The area Jobs shows why.",
		textTellStopped: "Stopped: %s",

		textNoActive: "The marked job has ended.",
		textNoFailed: "Only a job that failed or was stopped can go on.",
		textNoEnded:  "No job has ended.",

		textExplainOpen:  "Shows all jobs with their progress.",
		textExplainStop:  "Stops the marked job. What is complete by then stays.",
		textExplainRetry: "Lets the marked job do what is left.",
		textExplainClear: "Takes all jobs that have ended off the list.",

		textIntoItself:    "A folder cannot go into itself.",
		textSameFile:      "Source and destination are the same file.",
		textSpecial:       "Devices, pipes and sockets cannot be copied.",
		textChanged:       "Something else changed it meanwhile.",
		textNoSpace:       "There is no space left at the destination.",
		textNotEmpty:      "The folder got new entries meanwhile, so it stays.",
		textExists:        "The name is taken.",
		textNoGit:         "The host has no git.",
		textNoLogin:       "This host logs in at the Git host by itself. Make an SSH key on it with ssh-keygen, add its public half at the Git host, and test that in a shell with ssh -T.",
		textNoOrigin:      "The trash does not say where it was.",
		textUndone:        "It was undone, so it cannot go on.",
		textBusy:          "The operation still runs.",
		textGone:          "It was deleted for good.",
		textNoArchive:     "There is no archive, because something could not be read.",
		textNothingToPack: "Nothing here can go into an archive.",
		textNotAnArchive:  "The file is no archive that qfiles knows.",
		textUnsafe:        "The archive puts it at a place that is not allowed.",
		textEncrypted:     "The archive is protected by a password.",
		textDamaged:       "The archive is damaged.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:    "Aufträge",
		textNoJobs:  "Noch lief kein Auftrag. Kopieren, Verschieben und Löschen legt einen an.",
		textMore:    "  Mehr: {enter}",
		textStop:    "Abbrechen",
		textRetry:   "Starten",
		textClear:   "Leeren",
		textWaiting: "wartet",
		textRunning: "läuft",
		textDone:    "fertig",
		textFailed:  "fehlgeschlagen",
		textStopped: "abgebrochen",

		textCount:         "%d von %d Dateien, %s von %s",
		textCounting:      "%d Dateien fertig, %d gefunden, %s von %s",
		textFailuresTitle: "Ausgelassen",
		textOutputTitle:   "Ausgabe",

		textColumnJob:   "Auftrag",
		textColumnState: "Stand",
		textColumnDone:  "Fertig",
		textColumnSpeed: "Tempo",

		textMarkActive:  "Aufträge: %d, %s",
		textMarkFailed:  "Auftrag fehlgeschlagen",
		textTellDone:    "Fertig: %s",
		textTellFailed:  "Nicht vollständig: %s. Der Bereich Aufträge zeigt den Grund.",
		textTellStopped: "Abgebrochen: %s",

		textNoActive: "Der markierte Auftrag ist beendet.",
		textNoFailed: "Nur ein fehlgeschlagener oder abgebrochener Auftrag lässt sich fortsetzen.",
		textNoEnded:  "Kein Auftrag ist beendet.",

		textExplainOpen:  "Zeigt alle Aufträge mit ihrem Fortschritt.",
		textExplainStop:  "Bricht den markierten Auftrag ab. Was bis dahin fertig ist, bleibt.",
		textExplainRetry: "Lässt den markierten Auftrag den Rest erledigen.",
		textExplainClear: "Nimmt alle beendeten Aufträge aus der Liste.",

		textIntoItself:    "Ein Ordner kann nicht in sich selbst.",
		textSameFile:      "Quelle und Ziel sind dieselbe Datei.",
		textSpecial:       "Geräte, Pipes und Sockets lassen sich nicht kopieren.",
		textChanged:       "Etwas anderes hat den Inhalt inzwischen geändert.",
		textNoSpace:       "Am Ziel ist kein Platz mehr frei.",
		textNotEmpty:      "Der Ordner hat inzwischen neue Einträge und bleibt deshalb.",
		textExists:        "Der Name ist belegt.",
		textNoGit:         "Auf dem Host fehlt git.",
		textNoLogin:       "Dieser Host meldet sich selbst beim Git-Host an. Erzeuge auf ihm mit ssh-keygen einen SSH-Schlüssel, hinterlege dessen öffentlichen Teil beim Git-Host und prüfe das in einer Shell mit ssh -T.",
		textNoOrigin:      "Der Papierkorb nennt die Herkunft nicht.",
		textUndone:        "Er wurde rückgängig gemacht und kann deshalb nicht weitergehen.",
		textBusy:          "Die Operation läuft noch.",
		textGone:          "Es wurde endgültig gelöscht.",
		textNoArchive:     "Es gibt kein Archiv, weil sich etwas nicht lesen ließ.",
		textNothingToPack: "Hier kann nichts in ein Archiv.",
		textNotAnArchive:  "Die Datei ist kein Archiv, das qfiles kennt.",
		textUnsafe:        "Das Archiv legt es an einen Ort, der nicht erlaubt ist.",
		textEncrypted:     "Das Archiv ist mit einem Passwort geschützt.",
		textDamaged:       "Das Archiv ist beschädigt.",
	}
}
