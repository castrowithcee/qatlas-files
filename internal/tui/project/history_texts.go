package project

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textHistory        kit.TextID = "project.history"
	textMessage        kit.TextID = "project.message"
	textExplainHistory kit.TextID = "project.explain.history"
	textExplainMessage kit.TextID = "project.explain.message"
	textColumnCommit   kit.TextID = "project.column.commit"
	textColumnSubject  kit.TextID = "project.column.subject"
	textColumnAuthor   kit.TextID = "project.column.author"
	textColumnWhen     kit.TextID = "project.column.when"
	// textCommitBy takes the commit, its author and its time.
	textCommitBy     kit.TextID = "project.history.by"
	textIsMerge      kit.TextID = "project.history.merge"
	textMoreMessage  kit.TextID = "project.history.more"
	textEmptyCommit  kit.TextID = "project.history.empty"
	textNoOpenCommit kit.TextID = "project.history.noopen"
	textInHistory    kit.TextID = "project.history.fixed"
	textSideCommit   kit.TextID = "project.compare.commit"
)

// historyEnglish and historyGerman are what belongs to the commits of a repository.
func historyEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textHistory:        "history",
		textMessage:        "whole message",
		textExplainHistory: "Shows the commits of the marked repository.",
		textExplainMessage: "Shows the whole message of the commit.",
		textColumnCommit:   "Commit",
		textColumnSubject:  "Message",
		textColumnAuthor:   "Author",
		textColumnWhen:     "Time",
		textCommitBy:       "%s by %s, %s",
		textIsMerge:        "A merge, compared with the branch it went into.",
		textMoreMessage:    "The message goes on: {info}",
		textEmptyCommit:    "This commit changes no file.",
		textNoOpenCommit:   "{enter} opens a commit first.",
		textInHistory:      "This is in the history and cannot be staged.",
		textSideCommit:     "Commit %s: %s",
	}
}

func historyGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textHistory:        "Verlauf",
		textMessage:        "Ganze Nachricht",
		textExplainHistory: "Zeigt die Commits des markierten Repositorys.",
		textExplainMessage: "Zeigt die ganze Nachricht des Commits.",
		textColumnCommit:   "Commit",
		textColumnSubject:  "Nachricht",
		textColumnAuthor:   "Autor",
		textColumnWhen:     "Zeit",
		textCommitBy:       "%s von %s, %s",
		textIsMerge:        "Ein Merge, verglichen mit dem Branch, in den er ging.",
		textMoreMessage:    "Die Nachricht geht weiter: {info}",
		textEmptyCommit:    "Dieser Commit ändert keine Datei.",
		textNoOpenCommit:   "{enter} öffnet zuerst einen Commit.",
		textInHistory:      "Das steht im Verlauf und lässt sich nicht vormerken.",
		textSideCommit:     "Commit %s: %s",
	}
}
