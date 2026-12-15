package project

import kit "github.com/castrowithcee/qatlas-kit/tui"

// commitEnglish and commitGerman are the refusals and what belongs to a commit.
func commitEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNoFolder:        "Open a folder first.",
		textNoProject:       "There is no project around this folder. {folder.pin} pins it.",
		textNoFile:          "No file is marked.",
		textIsRepo:          "This is a repository of its own.",
		textIsGone:          "This file is deleted.",
		textInCommit:        "First commit or go back.",
		textBusy:            "Git still works.",
		textNothingToStage:  "Nothing here is left to stage.",
		textNothingStaged:   "Nothing here is staged.",
		textWhichRepo:       "Mark a file or a repository first.",
		textConflictsLeft:   "First resolve the conflicts and stage the files.",
		textNothingToCommit: "Nothing is staged. {project.stage} does that.",
		textNoCommit:        "There is no commit yet.",
		textMergeFirst:      "First end the merge with a commit.",
		textNoForm:          "{project.commit} opens a commit.",
		textNeedsMessage:    "A commit needs a message.",

		textFormCommit:    "Commit in %s on %s",
		textFormAmend:     "Change the last commit in %s on %s",
		textRunning:       "Committing…",
		textCommitting:    "commit in %s",
		textCommitted:     "Committed: %s",
		textCommitStopped: "The commit was stopped.",
		textHooksTitle:    "Committed",
		textHooksSaid:     "The hooks of the repository said:",
		textRefusedTitle:  "No commit",
		textRefused:       "Git did not commit in %s.",
		textRefusedThen:   "The message stays here. In a shell, Git and its hooks can also ask for something.",
		textOpenShell:     "open shell",
		textAmendTitle:    "Change the last commit",
		textAmendRemote:   "The last commit is already on the remote.",
		textAmendThen:     "Others may have it. Your branch and the remote then go separate ways.",
	}
}

func commitGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textNoFolder:        "Öffne zuerst einen Ordner.",
		textNoProject:       "Um diesen Ordner gibt es kein Projekt. {folder.pin} heftet es an.",
		textNoFile:          "Keine Datei ist markiert.",
		textIsRepo:          "Das ist ein eigenes Repository.",
		textIsGone:          "Diese Datei ist gelöscht.",
		textInCommit:        "Committe zuerst oder geh zurück.",
		textBusy:            "Git arbeitet noch.",
		textNothingToStage:  "Hier ist nichts mehr vorzumerken.",
		textNothingStaged:   "Hier ist nichts vorgemerkt.",
		textWhichRepo:       "Markiere zuerst eine Datei oder ein Repository.",
		textConflictsLeft:   "Löse zuerst die Konflikte und merke die Dateien vor.",
		textNothingToCommit: "Nichts ist vorgemerkt. Das tut {project.stage}.",
		textNoCommit:        "Es gibt noch keinen Commit.",
		textMergeFirst:      "Schließe zuerst den Merge mit einem Commit ab.",
		textNoForm:          "{project.commit} öffnet einen Commit.",
		textNeedsMessage:    "Ein Commit braucht eine Nachricht.",

		textFormCommit:    "Commit in %s auf %s",
		textFormAmend:     "Letzten Commit ändern in %s auf %s",
		textRunning:       "Committet…",
		textCommitting:    "Commit in %s",
		textCommitted:     "Committet: %s",
		textCommitStopped: "Der Commit wurde abgebrochen.",
		textHooksTitle:    "Committet",
		textHooksSaid:     "Die Hooks des Repositorys melden:",
		textRefusedTitle:  "Kein Commit",
		textRefused:       "Git hat in %s nicht committet.",
		textRefusedThen:   "Die Nachricht bleibt hier. In einer Shell können Git und die Hooks auch etwas abfragen.",
		textOpenShell:     "Shell öffnen",
		textAmendTitle:    "Letzten Commit ändern",
		textAmendRemote:   "Der letzte Commit ist schon auf dem Remote.",
		textAmendThen:     "Andere können ihn schon haben. Dein Branch und das Remote laufen dann auseinander.",
	}
}
