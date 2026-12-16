package folder

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textClone         kit.TextID = "folder.clone"
	textCloneRepo     kit.TextID = "folder.clone.repo"
	textCloneTitle    kit.TextID = "folder.clone.title"
	textCloneURL      kit.TextID = "folder.clone.url"
	textCloneHint     kit.TextID = "folder.clone.hint"
	textCloneDir      kit.TextID = "folder.clone.dir"
	textCloneHost     kit.TextID = "folder.clone.host"
	textCloneForms    kit.TextID = "folder.clone.forms"
	textCloneExtra    kit.TextID = "folder.clone.extra"
	textClonePassword kit.TextID = "folder.clone.password"
	textCloneNoDir    kit.TextID = "folder.clone.nodir"
	textCloneJob      kit.TextID = "folder.job.clone"
	textExplainClone  kit.TextID = "folder.explain.clone"
)

func cloneEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textClone:         "clone",
		textCloneRepo:     "clone repository",
		textCloneTitle:    "Clone a repository",
		textCloneURL:      "URL",
		textCloneHint:     "A password in it is used once and never kept.",
		textCloneDir:      "Into folder",
		textCloneHost:     "Host",
		textCloneForms:    "It must begin with https:// or ssh://, or read user@host:path.",
		textCloneExtra:    "A ? or # has no place in it.",
		textClonePassword: "ssh takes no password from a URL.",
		textCloneNoDir:    "The folder must begin with / or ~/.",
		textCloneJob:      "clone %s into %s",
		textExplainClone:  "Clones a Git repository from a URL, pins it and opens it.",
	}
}

func cloneGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textClone:         "Klonen",
		textCloneRepo:     "Repository klonen",
		textCloneTitle:    "Repository klonen",
		textCloneURL:      "URL",
		textCloneHint:     "Ein Passwort darin gilt einmal und wird nie gespeichert.",
		textCloneDir:      "In Ordner",
		textCloneHost:     "Host",
		textCloneForms:    "Nötig ist https:// oder ssh:// am Anfang oder user@host:pfad.",
		textCloneExtra:    "Ein ? oder # gehört nicht hinein.",
		textClonePassword: "ssh nimmt kein Passwort aus einer URL.",
		textCloneNoDir:    "Der Ordner muss mit / oder ~/ beginnen.",
		textCloneJob:      "Klone %s nach %s",
		textExplainClone:  "Klont ein Git-Repository von einer URL, heftet es an und öffnet es.",
	}
}
