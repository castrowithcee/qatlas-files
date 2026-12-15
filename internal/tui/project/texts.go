package project

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	textName      kit.TextID = "project.name"
	textDiff      kit.TextID = "project.diff"
	textOpen      kit.TextID = "project.open"
	textStage     kit.TextID = "project.stage"
	textUnstage   kit.TextID = "project.unstage"
	textCommit    kit.TextID = "project.commit"
	textAmend     kit.TextID = "project.amend"
	textEdit      kit.TextID = "project.edit"
	textOther     kit.TextID = "project.other"
	textLeave     kit.TextID = "project.leave"
	textStop      kit.TextID = "project.stop"
	textCommitYes kit.TextID = "project.commit.yes"

	textExplainOpen      kit.TextID = "project.explain.open"
	textExplainStage     kit.TextID = "project.explain.stage"
	textExplainUnstage   kit.TextID = "project.explain.unstage"
	textExplainCommit    kit.TextID = "project.explain.commit"
	textExplainAmend     kit.TextID = "project.explain.amend"
	textExplainEdit      kit.TextID = "project.explain.edit"
	textExplainReload    kit.TextID = "project.explain.reload"
	textExplainCommitYes kit.TextID = "project.explain.commit.yes"

	textColumnFile   kit.TextID = "project.column.file"
	textColumnWhere  kit.TextID = "project.column.where"
	textConflicts    kit.TextID = "project.side.conflicts"
	textStaged       kit.TextID = "project.side.staged"
	textChanged      kit.TextID = "project.side.changed"
	textUntracked    kit.TextID = "project.side.untracked"
	textNoStatus     kit.TextID = "project.nostatus"
	textMerging      kit.TextID = "project.merging"
	textUnborn       kit.TextID = "project.unborn"
	textNoUpstream   kit.TextID = "project.noupstream"
	textClean        kit.TextID = "project.clean"
	textAllCommitted kit.TextID = "project.allcommitted"
	textNoRepo       kit.TextID = "project.norepo"
	textOpening      kit.TextID = "project.opening"
	textFailed       kit.TextID = "project.failed"
	textGitMissing   kit.TextID = "project.gitmissing"
	textBlocked      kit.TextID = "project.blocked"

	textNoFolder         kit.TextID = "project.refuse.folder"
	textNoProject        kit.TextID = "project.refuse.project"
	textNoFile           kit.TextID = "project.refuse.file"
	textIsRepo           kit.TextID = "project.refuse.repo"
	textIsGone           kit.TextID = "project.refuse.gone"
	textInCommit         kit.TextID = "project.refuse.incommit"
	textBusy             kit.TextID = "project.refuse.busy"
	textNothingToStage   kit.TextID = "project.refuse.stage"
	textNothingStaged    kit.TextID = "project.refuse.unstage"
	textWhichRepo        kit.TextID = "project.refuse.which"
	textConflictsLeft    kit.TextID = "project.refuse.conflicts"
	textNothingToCommit  kit.TextID = "project.refuse.commit"
	textNoCommit         kit.TextID = "project.refuse.nocommit"
	textMergeFirst       kit.TextID = "project.refuse.merge"
	textNothingToDiscard kit.TextID = "project.refuse.discard"
	textNoForm           kit.TextID = "project.refuse.form"
	textNeedsMessage     kit.TextID = "project.refuse.message"

	textSideIndex   kit.TextID = "project.compare.index"
	textSideTree    kit.TextID = "project.compare.tree"
	textSideOurs    kit.TextID = "project.compare.ours"
	textComparing   kit.TextID = "project.comparing"
	textBinary      kit.TextID = "project.binary"
	textSameContent kit.TextID = "project.same"
	textModes       kit.TextID = "project.modes"
	textCut         kit.TextID = "project.cut"
	textNoBreak     kit.TextID = "project.nobreak"

	textPick                kit.TextID = "project.pick"
	textExplainStageLines   kit.TextID = "project.explain.stage.lines"
	textExplainUnstageLines kit.TextID = "project.explain.unstage.lines"
	textStale               kit.TextID = "project.stale"
	textFiltered            kit.TextID = "project.refuse.filtered"
	textWholeOnly           kit.TextID = "project.refuse.whole"
	textNoLine              kit.TextID = "project.refuse.line"

	textFormCommit    kit.TextID = "project.form.commit"
	textFormAmend     kit.TextID = "project.form.amend"
	textRunning       kit.TextID = "project.running"
	textCommitting    kit.TextID = "project.committing"
	textCommitted     kit.TextID = "project.committed"
	textCommitStopped kit.TextID = "project.commit.stopped"
	textHooksTitle    kit.TextID = "project.hooks"
	textHooksSaid     kit.TextID = "project.hooks.said"
	textRefusedTitle  kit.TextID = "project.refused.title"
	textRefused       kit.TextID = "project.refused"
	textRefusedThen   kit.TextID = "project.refused.then"
	textOpenShell     kit.TextID = "project.shell"
	textAmendTitle    kit.TextID = "project.amend.title"
	textAmendRemote   kit.TextID = "project.amend.remote"
	textAmendThen     kit.TextID = "project.amend.then"

	textDiscard        kit.TextID = "project.discard"
	textExplainDiscard kit.TextID = "project.explain.discard"
	textDiscardTitle   kit.TextID = "project.discard.title"
	textDiscardAsk     kit.TextID = "project.discard.ask"
	textDiscardThen    kit.TextID = "project.discard.then"
	textNoTrash        kit.TextID = "project.notrash"
	textAndMore        kit.TextID = "project.andmore"
	textErrorsTitle    kit.TextID = "project.errors.title"
	textErrors         kit.TextID = "project.errors"
)

func texts() i18n.Catalogs[kit.TextID] {
	out := fileinfo.Texts()
	maps.Copy(out[i18n.English], english())
	maps.Copy(out[i18n.German], german())
	maps.Copy(out[i18n.English], commitEnglish())
	maps.Copy(out[i18n.German], commitGerman())
	maps.Copy(out[i18n.English], historyEnglish())
	maps.Copy(out[i18n.German], historyGerman())
	maps.Copy(out[i18n.English], remoteEnglish())
	maps.Copy(out[i18n.German], remoteGerman())
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:      "project",
		textDiff:      "comparison",
		textOpen:      "project",
		textStage:     "stage",
		textUnstage:   "unstage",
		textCommit:    "commit",
		textAmend:     "amend",
		textEdit:      "open",
		textOther:     "list or comparison",
		textLeave:     "back",
		textStop:      "stop",
		textCommitYes: "commit now",

		textExplainOpen:      "Shows what is not committed in the project of this folder.",
		textExplainStage:     "Puts the ticked or marked files into the next commit.",
		textExplainUnstage:   "Takes the ticked or marked files out of the next commit.",
		textExplainCommit:    "Writes a message and commits what is staged.",
		textExplainAmend:     "Replaces the last commit, with its message and what is staged.",
		textExplainEdit:      "Opens the marked file.",
		textExplainReload:    "Asks Git again.",
		textExplainCommitYes: "Commits with this message. The hooks of the repository run.",

		textColumnFile:   "File",
		textColumnWhere:  "Folder",
		textConflicts:    "in conflict: %d",
		textStaged:       "staged: %d",
		textChanged:      "changed: %d",
		textUntracked:    "new: %d",
		textNoStatus:     "Git shows no state",
		textMerging:      "merging",
		textUnborn:       "no commit yet",
		textNoUpstream:   "no remote branch",
		textClean:        "nothing to commit",
		textAllCommitted: "Everything is committed.",
		textNoRepo:       "There is no Git repository in this folder.",
		textOpening:      "Opening %s…",
		textFailed:       "Could not read this project: %s {reload} tries again.",
		textGitMissing:   "Git is missing on this host.",
		textBlocked:      "Something else took the place of the file or of its folder.",

		textSideIndex:   "Staged: %s",
		textSideTree:    "Not staged: %s",
		textSideOurs:    "In conflict, compared with this branch: %s",
		textComparing:   "Comparing…",
		textBinary:      "The content is no text, so there are no lines to compare.",
		textSameContent: "The content does not differ.",
		textModes:       "Mode %s became %s",
		textCut:         "The comparison is too long and ends here.",
		textNoBreak:     "(no line break at the end)",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:      "Projekt",
		textDiff:      "Vergleich",
		textOpen:      "Projekt",
		textStage:     "Vormerken",
		textUnstage:   "Zurücknehmen",
		textCommit:    "Commit",
		textAmend:     "Ändern",
		textEdit:      "Öffnen",
		textOther:     "Liste oder Vergleich",
		textLeave:     "Zurück",
		textStop:      "Abbrechen",
		textCommitYes: "Jetzt committen",

		textExplainOpen:      "Zeigt, was im Projekt dieses Ordners noch nicht committet ist.",
		textExplainStage:     "Merkt die angekreuzten oder die markierte Datei für den nächsten Commit vor.",
		textExplainUnstage:   "Nimmt die angekreuzten oder die markierte Datei aus dem nächsten Commit.",
		textExplainCommit:    "Öffnet die Nachricht und committet, was vorgemerkt ist.",
		textExplainAmend:     "Ersetzt den letzten Commit, mit seiner Nachricht und dem, was vorgemerkt ist.",
		textExplainEdit:      "Öffnet die markierte Datei.",
		textExplainReload:    "Fragt Git erneut.",
		textExplainCommitYes: "Committet mit dieser Nachricht. Die Hooks des Repositorys laufen.",

		textColumnFile:   "Datei",
		textColumnWhere:  "Ordner",
		textConflicts:    "im Konflikt: %d",
		textStaged:       "vorgemerkt: %d",
		textChanged:      "geändert: %d",
		textUntracked:    "neu: %d",
		textNoStatus:     "kein Git-Status",
		textMerging:      "Merge läuft",
		textUnborn:       "noch kein Commit",
		textNoUpstream:   "kein Remote-Branch",
		textClean:        "nichts zu committen",
		textAllCommitted: "Alles ist committet.",
		textNoRepo:       "In diesem Ordner gibt es kein Git-Repository.",
		textOpening:      "Öffnet %s…",
		textFailed:       "Das Projekt ließ sich nicht lesen: %s {reload} versucht es noch einmal.",
		textGitMissing:   "Auf diesem Host fehlt Git.",
		textBlocked:      "An der Stelle der Datei oder ihres Ordners liegt etwas anderes.",

		textSideIndex:   "Vorgemerkt: %s",
		textSideTree:    "Nicht vorgemerkt: %s",
		textSideOurs:    "Im Konflikt, verglichen mit diesem Branch: %s",
		textComparing:   "Vergleicht…",
		textBinary:      "Der Inhalt ist kein Text, deshalb gibt es keine Zeilen zu vergleichen.",
		textSameContent: "Der Inhalt unterscheidet sich nicht.",
		textModes:       "Modus %s wurde %s",
		textCut:         "Der Vergleich ist zu lang und endet hier.",
		textNoBreak:     "(kein Zeilenumbruch am Ende)",
	}
}
