package folder

import (
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textGit         kit.TextID = "folder.git"
	textGitConflict kit.TextID = "folder.git.conflict"
	textGitChanged  kit.TextID = "folder.git.changed"
	textGitNew      kit.TextID = "folder.git.new"
	textGitIgnored  kit.TextID = "folder.git.ignored"
	textGitFailed   kit.TextID = "folder.git.failed"
	textGitMissing  kit.TextID = "folder.git.missing"
	textNoGit       kit.TextID = "folder.git.none"

	textSuggest     kit.TextID = "folder.project.suggest"
	textPin         kit.TextID = "folder.project.pin"
	textRenamePin   kit.TextID = "folder.project.rename"
	textPinTitle    kit.TextID = "folder.project.pin.title"
	textPinYes      kit.TextID = "folder.project.pin.yes"
	textPinned      kit.TextID = "folder.project.pinned"
	textRenameTitle kit.TextID = "folder.project.rename.title"
	textRenameYes   kit.TextID = "folder.project.rename.yes"
	textProjectName kit.TextID = "folder.project.name"
	textRepo        kit.TextID = "folder.project.repo"
	textNotPinned   kit.TextID = "folder.project.notpinned"
	textUnpinTitle  kit.TextID = "folder.project.unpin.title"
	textUnpin       kit.TextID = "folder.project.unpin.question"
	textUnpinThen   kit.TextID = "folder.project.unpin.then"
	textUnpinYes    kit.TextID = "folder.project.unpin.yes"

	textExplainPin       kit.TextID = "folder.explain.pin"
	textExplainRenamePin kit.TextID = "folder.explain.rename.pin"
)

func projectEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textGit:         "Git",
		textGitConflict: "conflict",
		textGitChanged:  "changed",
		textGitNew:      "new",
		textGitIgnored:  "ignored",
		textGitFailed:   "Git shows no state here: %s",
		textGitMissing:  "Git is not installed on %s, so no state shows. Everything else works.",
		textNoGit:       "no Git state",

		textSuggest:     "%s looks like a project. {folder.pin} pins it.",
		textPin:         "pin or unpin",
		textRenamePin:   "rename project",
		textPinTitle:    "Pin project",
		textPinYes:      "pin",
		textPinned:      "Pinned: %s",
		textRenameTitle: "Rename project",
		textRenameYes:   "rename",
		textProjectName: "Name",
		textRepo:        "Repository",
		textNotPinned:   "This folder is in no pinned project.",
		textUnpinTitle:  "Unpin project",
		textUnpin:       "Remove %s from the pinned projects?",
		textUnpinThen:   "The folder and everything in it stay.",
		textUnpinYes:    "unpin",

		textExplainPin:       "Pins the project of this folder, or removes it from the pinned ones.",
		textExplainRenamePin: "Gives the pinned project of this folder another name.",
	}
}

func projectGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textGit:         "Git",
		textGitConflict: "Konflikt",
		textGitChanged:  "geändert",
		textGitNew:      "neu",
		textGitIgnored:  "ignoriert",
		textGitFailed:   "Git zeigt hier keinen Status: %s",
		textGitMissing:  "Git fehlt auf %s, deshalb gibt es keinen Status. Alles andere geht.",
		textNoGit:       "kein Git-Status",

		textSuggest:     "%s sieht nach einem Projekt aus. {folder.pin} heftet es an.",
		textPin:         "Anheften oder lösen",
		textRenamePin:   "Projekt umbenennen",
		textPinTitle:    "Projekt anheften",
		textPinYes:      "Anheften",
		textPinned:      "Angeheftet: %s",
		textRenameTitle: "Projekt umbenennen",
		textRenameYes:   "Umbenennen",
		textProjectName: "Name",
		textRepo:        "Repository",
		textNotPinned:   "Dieser Ordner liegt in keinem angehefteten Projekt.",
		textUnpinTitle:  "Projekt lösen",
		textUnpin:       "%s aus den angehefteten Projekten entfernen?",
		textUnpinThen:   "Der Ordner und sein Inhalt bleiben.",
		textUnpinYes:    "Lösen",

		textExplainPin:       "Heftet das Projekt dieses Ordners an oder entfernt es aus den angehefteten.",
		textExplainRenamePin: "Gibt dem angehefteten Projekt dieses Ordners einen anderen Namen.",
	}
}
