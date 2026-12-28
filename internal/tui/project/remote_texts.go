package project

import kit "github.com/castrowithcee/qatlas-kit/tui"

const (
	textBranches  kit.TextID = "project.branches"
	textNewBranch kit.TextID = "project.newbranch"
	textFetch     kit.TextID = "project.fetch"
	textPull      kit.TextID = "project.pull"
	textPush      kit.TextID = "project.push"

	textExplainBranches  kit.TextID = "project.explain.branches"
	textExplainNewBranch kit.TextID = "project.explain.newbranch"
	textExplainFetch     kit.TextID = "project.explain.fetch"
	textExplainPull      kit.TextID = "project.explain.pull"
	textExplainPush      kit.TextID = "project.explain.push"

	textBranch         kit.TextID = "project.branch"
	textBranchesHere   kit.TextID = "project.branches.here"
	textBranchesThere  kit.TextID = "project.branches.there"
	textNoBranches     kit.TextID = "project.branches.none"
	textAlreadyOn      kit.TextID = "project.branches.already"
	textSwitch         kit.TextID = "project.switch"
	textSwitched       kit.TextID = "project.switched"
	textNoSwitch       kit.TextID = "project.noswitch"
	textNewBranchTitle kit.TextID = "project.newbranch.title"
	textNewBranchAsk   kit.TextID = "project.newbranch.ask"

	// The jobs take the branch and the place, and the refusals the repository.
	textFetchJob    kit.TextID = "project.job.fetch"
	textPullJob     kit.TextID = "project.job.pull"
	textPushJob     kit.TextID = "project.job.push"
	textNoFetch     kit.TextID = "project.nofetch"
	textNoPull      kit.TextID = "project.nopull"
	textNoPush      kit.TextID = "project.nopush"
	textGitRefused  kit.TextID = "project.git.refused"
	textAsksInShell kit.TextID = "project.asks"
	textRejected    kit.TextID = "project.rejected"
	textDiverged    kit.TextID = "project.diverged"
	textNoRemote    kit.TextID = "project.noremote"
	textWhichRemote kit.TextID = "project.whichremote"
	textFollowsNone kit.TextID = "project.followsnone"
	textOtherName   kit.TextID = "project.othername"
	textMoved       kit.TextID = "project.moved"
	textDetached    kit.TextID = "project.detached"
)

// remoteEnglish and remoteGerman are what belongs to the branches and the remote.
func remoteEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textBranches:  "branches",
		textNewBranch: "new branch",
		textFetch:     "fetch",
		textPull:      "pull",
		textPush:      "push",

		textExplainBranches:  "Lists the branches here and on the remote to switch to one.",
		textExplainNewBranch: "Makes a branch at the last commit and switches to it.",
		textExplainFetch:     "Gets what is new on the remote. Your branches and files stay as they are.",
		textExplainPull:      "Brings the new commits of the remote into your branch.",
		textExplainPush:      "Brings your commits to the remote, never by force.",

		textBranch:         "Branch",
		textBranchesHere:   "here",
		textBranchesThere:  "on the remote",
		textNoBranches:     "There is no branch yet.",
		textAlreadyOn:      "You are on %s already.",
		textSwitch:         "switch",
		textSwitched:       "Now on %s.",
		textNoSwitch:       "Git did not switch to %s.",
		textNewBranchTitle: "New branch",
		textNewBranchAsk:   "Name of the new branch in %s, from %s",

		textFetchJob:    "fetch in %s",
		textPullJob:     "pull %s in %s",
		textPushJob:     "push %s in %s",
		textNoFetch:     "Git could not fetch in %s.",
		textNoPull:      "Git did not pull in %s.",
		textNoPush:      "Git did not push in %s.",
		textGitRefused:  "Git refused",
		textAsksInShell: "Git cannot ask for anything here. In a shell it can, such as for a password.",
		textRejected:    "The remote has commits that are missing here. Fetch them first, then pull and push again.",
		textDiverged:    "Your branch and the remote both have new commits, and no setting of Git says how to join them. Nothing has changed. The setting pull.rebase decides, or a merge or rebase in a shell.",
		textNoRemote:    "This repository has no remote.",
		textWhichRemote: "This repository has several remotes, and no setting of Git says which one is meant. The setting remote.pushDefault does.",
		textFollowsNone: "This branch follows none on a remote. {project.push} sets one.",
		textOtherName:   "This branch follows one with another name, so it is not clear where to push. The setting push.default decides.",
		textMoved:       "Another branch is checked out by now.",
		textDetached:    "No branch is checked out. {project.branches} switches to one, and {new} makes one.",
	}
}

func remoteGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textBranches:  "Branches",
		textNewBranch: "Neuer Branch",
		textFetch:     "Fetch",
		textPull:      "Pull",
		textPush:      "Push",

		textExplainBranches:  "Listet die Branches hier und auf dem Remote, um zu einem zu wechseln.",
		textExplainNewBranch: "Erstellt einen Branch am letzten Commit und wechselt dorthin.",
		textExplainFetch:     "Holt, was auf dem Remote neu ist. Deine Branches und Dateien bleiben, wie sie sind.",
		textExplainPull:      "Holt die neuen Commits des Remotes in deinen Branch.",
		textExplainPush:      "Bringt deine Commits auf das Remote, nie mit Gewalt.",

		textBranch:         "Branch",
		textBranchesHere:   "hier",
		textBranchesThere:  "auf dem Remote",
		textNoBranches:     "Es gibt noch keinen Branch.",
		textAlreadyOn:      "Du bist schon auf %s.",
		textSwitch:         "wechseln",
		textSwitched:       "Jetzt auf %s.",
		textNoSwitch:       "Git hat nicht zu %s gewechselt.",
		textNewBranchTitle: "Neuer Branch",
		textNewBranchAsk:   "Name des neuen Branches in %s, ab %s",

		textFetchJob:    "Fetch in %s",
		textPullJob:     "Pull %s in %s",
		textPushJob:     "Push %s in %s",
		textNoFetch:     "Der Fetch in %s ist fehlgeschlagen.",
		textNoPull:      "Der Pull in %s ist fehlgeschlagen.",
		textNoPush:      "Der Push in %s ist fehlgeschlagen.",
		textGitRefused:  "Git hat abgelehnt",
		textAsksInShell: "Hier kann Git nichts abfragen. In einer Shell kann es das, etwa ein Passwort.",
		textRejected:    "Auf dem Remote sind Commits, die hier fehlen. Hole sie zuerst mit Fetch, danach Pull und noch einmal Push.",
		textDiverged:    "Dein Branch und das Remote haben beide neue Commits, und keine Einstellung von Git sagt, wie sie zusammenkommen. Nichts hat sich geändert. Das entscheidet die Einstellung pull.rebase oder ein Merge oder Rebase in einer Shell.",
		textNoRemote:    "Dieses Repository hat kein Remote.",
		textWhichRemote: "Dieses Repository hat mehrere Remotes, und keine Einstellung von Git sagt, welches gemeint ist. Das tut die Einstellung remote.pushDefault.",
		textFollowsNone: "Dieser Branch folgt keinem auf einem Remote. {project.push} legt einen fest.",
		textOtherName:   "Dieser Branch folgt einem mit anderem Namen, deshalb ist nicht klar, wohin der Push geht. Das entscheidet die Einstellung push.default.",
		textMoved:       "Inzwischen ist ein anderer Branch ausgecheckt.",
		textDetached:    "Kein Branch ist ausgecheckt. {project.branches} wechselt zu einem, und {new} erstellt einen.",
	}
}
