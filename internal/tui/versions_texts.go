package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textVersionKey        kit.TextID = "files.version.key"
	textVersionExplain    kit.TextID = "files.version.explain"
	textVersionsTitle     kit.TextID = "files.version.title"
	textVersionsLooking   kit.TextID = "files.version.looking"
	textVersionLooksAt    kit.TextID = "files.version.looksat"
	textVersionColumn     kit.TextID = "files.version.column"
	textVersionNote       kit.TextID = "files.version.note"
	textVersionGroup      kit.TextID = "files.version.group"
	textVersionInstalled  kit.TextID = "files.version.installed"
	textVersionPrerelease kit.TextID = "files.version.prerelease"
	textVersionOlderNote  kit.TextID = "files.version.oldernote"
	textVersionRunning    kit.TextID = "files.version.running"
	textVersionAsk        kit.TextID = "files.version.ask"
	textVersionOlder      kit.TextID = "files.version.older"
	textVersionPre        kit.TextID = "files.version.pre"
	textVersionUnreadable kit.TextID = "files.version.unreadable"
	textVersionYes        kit.TextID = "files.version.yes"
	textVersionRefused    kit.TextID = "files.version.refused"
	textVersionLoses      kit.TextID = "files.version.loses"
	textVersionStay       kit.TextID = "files.version.stay"
	textVersionDev        kit.TextID = "files.version.dev"
	textVersionOffline    kit.TextID = "files.version.offline"
	textVersionFailed     kit.TextID = "files.version.failed"
	textVersionNext       kit.TextID = "files.version.next"
)

func versionTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textVersionKey:        "change version",
			textVersionExplain:    "Lists the versions of qfiles, including older ones and pre-releases, and installs the one you choose.",
			textVersionsTitle:     "Change version",
			textVersionsLooking:   "Looking for versions of qfiles.",
			textVersionLooksAt:    "Looking at qfiles %s.",
			textVersionColumn:     "Version",
			textVersionNote:       "Note",
			textVersionGroup:      "Releases",
			textVersionInstalled:  "installed",
			textVersionPrerelease: "pre-release",
			textVersionOlderNote:  "older",
			textVersionRunning:    "qfiles %s is the version you run. Nothing changes.",
			textVersionAsk:        "Change qfiles from %s to %s?",
			textVersionOlder:      "%s is older than %s.",
			textVersionPre:        "%s is a pre-release and may be less stable.",
			textVersionUnreadable: "%s cannot read this: %s. It stays on the disk, and %s runs without it.",
			textVersionYes:        "change",
			textVersionRefused:    "qfiles cannot change to %s.",
			textVersionLoses:      "%s would lose what it cannot read: %s. Nothing was changed.",
			textVersionStay:       "You stay on %s. Choose a version that reads it.",
			textVersionDev:        "A development build cannot change its version. Install a release first.",
			textVersionOffline:    "The release server cannot be reached.",
			textVersionFailed:     "The versions could not be looked up.",
			textVersionNext:       "The installation is unchanged unless the reason says otherwise. Fix the cause, then run 'change version' again.",
		},
		i18n.German: {
			textVersionKey:        "Version wechseln",
			textVersionExplain:    "Listet die Versionen von qfiles, auch ältere und Vorabversionen, und installiert die gewählte.",
			textVersionsTitle:     "Version wechseln",
			textVersionsLooking:   "Suche nach Versionen von qfiles.",
			textVersionLooksAt:    "Prüfe qfiles %s.",
			textVersionColumn:     "Version",
			textVersionNote:       "Hinweis",
			textVersionGroup:      "Releases",
			textVersionInstalled:  "installiert",
			textVersionPrerelease: "Vorabversion",
			textVersionOlderNote:  "älter",
			textVersionRunning:    "qfiles %s ist die Version, die du gerade nutzt. Es ändert sich nichts.",
			textVersionAsk:        "qfiles von %s auf %s wechseln?",
			textVersionOlder:      "%s ist älter als %s.",
			textVersionPre:        "%s ist eine Vorabversion und kann weniger stabil sein.",
			textVersionUnreadable: "%s kann Folgendes nicht lesen: %s. Es bleibt auf der Platte liegen, und %s läuft ohne.",
			textVersionYes:        "Wechseln",
			textVersionRefused:    "qfiles kann nicht auf %s wechseln.",
			textVersionLoses:      "%s würde verlieren, was es nicht lesen kann: %s. Es wurde nichts geändert.",
			textVersionStay:       "Du bleibst auf %s. Wähle eine Version, die sie liest.",
			textVersionDev:        "Ein Entwicklungsbuild kann seine Version nicht wechseln. Installiere zuerst ein Release.",
			textVersionOffline:    "Der Release-Server ist nicht erreichbar.",
			textVersionFailed:     "Die Versionen konnten nicht abgefragt werden.",
			textVersionNext:       "Die Installation ist unverändert, wenn der Grund nichts anderes sagt. Behebe die Ursache und rufe dann erneut 'change version' auf.",
		},
	}
}
