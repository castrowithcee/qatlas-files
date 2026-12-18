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

	textCloneOver     kit.TextID = "folder.clone.list.cloneover"
	textCloneOverHint kit.TextID = "folder.clone.list.cloneoverhint"
	textRepos         kit.TextID = "folder.clone.list.button"
	textExplainRepos  kit.TextID = "folder.clone.list.explainrepos"
	textReposTitle    kit.TextID = "folder.clone.list.repostitle"
	textNoRepo        kit.TextID = "folder.clone.list.norepo"
	textRepoName      kit.TextID = "folder.clone.list.name"
	textRepoState     kit.TextID = "folder.clone.list.repostate"
	textRepoChanged   kit.TextID = "folder.clone.list.repochanged"
	textRepoAbout     kit.TextID = "folder.clone.list.repoabout"
	textReposBusy     kit.TextID = "folder.clone.list.reposbusy"
	textOtherRepo     kit.TextID = "folder.clone.list.otherrepo"
	textByURL         kit.TextID = "folder.clone.list.byurl"
	textAddAccount    kit.TextID = "folder.clone.list.addaccount"
	textUnlock        kit.TextID = "folder.clone.list.unlock"
	textNoRepos       kit.TextID = "folder.clone.list.norepos"
	textRepoAgain     kit.TextID = "folder.clone.list.repoagain"
	textRepoNoURL     kit.TextID = "folder.clone.list.reponourl"
	textRepoPublic    kit.TextID = "folder.clone.list.repopublic"
	textRepoPrivate   kit.TextID = "folder.clone.list.repoprivate"
	textRepoFork      kit.TextID = "folder.clone.list.repofork"
	textRepoArchived  kit.TextID = "folder.clone.list.repoarchived"
	textRepoHere      kit.TextID = "folder.clone.list.repohere"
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
		textExplainClone:  "Clones a Git repository from your accounts or a URL, pins it and opens it.",

		textCloneOver:     "Over",
		textCloneOverHint: "The host logs in with its own SSH key, or with what git has there for HTTPS.",
		textRepos:         "repositories",
		textExplainRepos:  "Shows the repositories of your accounts at Git hosts, to clone one of them.",
		textReposTitle:    "Clone a repository",
		textNoRepo:        "There is no repository.",
		textRepoName:      "Repository",
		textRepoState:     "State",
		textRepoChanged:   "Changed",
		textRepoAbout:     "Description",
		textReposBusy:     "Asking the Git hosts …",
		textOtherRepo:     "Another repository",
		textByURL:         "Enter a URL",
		textAddAccount:    "Add a Git account",
		textUnlock:        "Open the vault to list them",
		textNoRepos:       "No repositories",
		textRepoAgain:     "Ask again",
		textRepoNoURL:     "%s has no URL that qfiles clones from.",
		textRepoPublic:    "public",
		textRepoPrivate:   "private",
		textRepoFork:      "fork",
		textRepoArchived:  "archived",
		textRepoHere:      "cloned",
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
		textExplainClone:  "Klont ein Git-Repository aus deinen Konten oder von einer URL, heftet es an und öffnet es.",

		textCloneOver:     "Über",
		textCloneOverHint: "Der Host meldet sich mit seinem eigenen SSH-Schlüssel an, bei HTTPS mit dem, was git dort hat.",
		textRepos:         "Repositorys",
		textExplainRepos:  "Zeigt die Repositorys deiner Konten bei Git-Hosts, um eines davon zu klonen.",
		textReposTitle:    "Repository klonen",
		textNoRepo:        "Es gibt kein Repository.",
		textRepoName:      "Repository",
		textRepoState:     "Status",
		textRepoChanged:   "Geändert",
		textRepoAbout:     "Beschreibung",
		textReposBusy:     "Frage die Git-Hosts …",
		textOtherRepo:     "Anderes Repository",
		textByURL:         "URL eingeben",
		textAddAccount:    "Git-Konto hinzufügen",
		textUnlock:        "Für die Liste Tresor öffnen",
		textNoRepos:       "Keine Repositorys",
		textRepoAgain:     "Erneut fragen",
		textRepoNoURL:     "%s hat keine URL, von der qfiles klont.",
		textRepoPublic:    "öffentlich",
		textRepoPrivate:   "privat",
		textRepoFork:      "Fork",
		textRepoArchived:  "archiviert",
		textRepoHere:      "geklont",
	}
}
