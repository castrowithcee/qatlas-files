package hosts

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textInstall        kit.TextID = "hosts.key.install"
	textExplainInstall kit.TextID = "hosts.explain.install"
	textStart          kit.TextID = "hosts.key.start"
	textExplainStart   kit.TextID = "hosts.explain.start"
	textRemove         kit.TextID = "hosts.key.remove"
	textExplainRemove  kit.TextID = "hosts.explain.remove"

	textNone  kit.TextID = "hosts.program.none"
	textOther kit.TextID = "hosts.program.other"
	textIsOut kit.TextID = "hosts.program.out"

	textNoMarked     kit.TextID = "hosts.install.nohost"
	textBusy         kit.TextID = "hosts.install.busy"
	textDevelopment  kit.TextID = "hosts.install.dev"
	textLooks        kit.TextID = "hosts.install.looks"
	textUpToDate     kit.TextID = "hosts.install.none"
	textForeign      kit.TextID = "hosts.install.foreign"
	textPackaged     kit.TextID = "hosts.install.packaged"
	textSystem       kit.TextID = "hosts.install.system"
	textNoRelease    kit.TextID = "hosts.install.norelease"
	textInstallTitle kit.TextID = "hosts.install.title"
	textInstallAsk   kit.TextID = "hosts.install.ask"
	textUpdateAsk    kit.TextID = "hosts.install.update"
	textInstallThen  kit.TextID = "hosts.install.then"
	textPlace        kit.TextID = "hosts.install.place"
	textVersions     kit.TextID = "hosts.install.versions"
	textUpdate       kit.TextID = "hosts.install.updateyes"
	textInstallJob   kit.TextID = "hosts.install.job"
	textPath         kit.TextID = "hosts.install.path"
	textPathThen     kit.TextID = "hosts.install.paththen"

	textNotInstalled kit.TextID = "hosts.start.none"
	textStarts       kit.TextID = "hosts.start.runs"

	textRemoveTitle kit.TextID = "hosts.remove.title"
	textRemoveAsk   kit.TextID = "hosts.remove.ask"
	textRemoveThen  kit.TextID = "hosts.remove.then"
	textRemoveYes   kit.TextID = "hosts.remove.yes"
	textRemoved     kit.TextID = "hosts.remove.done"
)

func installTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{i18n.English: installEnglish(), i18n.German: installGerman()}
}

func installEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textInstall:        "install",
		textExplainInstall: "Installs qfiles on the marked host, or brings it up to date there.",
		textStart:          "start",
		textExplainStart:   "Starts the qfiles of the marked host in this terminal. Its end leads back here.",
		textRemove:         "remove",
		textExplainRemove:  "Removes qfiles from the marked host. Its settings and data stay.",

		textNone:  "not installed",
		textOther: "another program",
		textIsOut: "%s (%s is out)",

		textNoMarked:     "No host is marked.",
		textBusy:         "qfiles is already at work on this host.",
		textDevelopment:  "This qfiles is a development build and has no release to install. Install a release here first.",
		textLooks:        "Looking for qfiles on %s.",
		textUpToDate:     "qfiles %s on %s is up to date.",
		textForeign:      "%s on %s is not qfiles, so it stays as it is.",
		textPackaged:     "%s on %s belongs to a package. Use the package manager of the host.",
		textSystem:       "There is no qfiles for %s, the system of %s.",
		textNoRelease:    "No release of qfiles is published for the system of this host.",
		textInstallTitle: "qfiles on a host",
		textInstallAsk:   "Install qfiles %s on %s?",
		textUpdateAsk:    "Update qfiles on %s from %s to %s?",
		textInstallThen:  "This device loads and verifies the release, then copies it to the host.",
		textPlace:        "Place: %s",
		textVersions:     "Installed: %s, new: %s",
		textUpdate:       "update",
		textInstallJob:   "Install qfiles %s on %s",
		textPath:         "The shell does not find %s on %s yet.",
		textPathThen:     "Add this line to the start file of your shell there. {hosts.start} starts qfiles without it.",

		textNotInstalled: "qfiles is not installed on %s. {hosts.install} installs it.",
		textStarts:       "Starting qfiles on %s.",

		textRemoveTitle: "Remove qfiles",
		textRemoveAsk:   "Remove qfiles %s from %s?",
		textRemoveThen:  "The program, its short commands and its manpage go. Settings and data in %s stay.",
		textRemoveYes:   "remove",
		textRemoved:     "qfiles is gone from %s. Its settings and data are still in %s.",
	}
}

func installGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textInstall:        "Installieren",
		textExplainInstall: "Installiert qfiles auf dem markierten Host oder aktualisiert es dort.",
		textStart:          "Starten",
		textExplainStart:   "Startet das qfiles des markierten Hosts in diesem Terminal. Sein Ende führt hierher zurück.",
		textRemove:         "Entfernen",
		textExplainRemove:  "Entfernt qfiles vom markierten Host. Einstellungen und Daten bleiben.",

		textNone:  "nicht installiert",
		textOther: "anderes Programm",
		textIsOut: "%s (%s ist da)",

		textNoMarked:     "Kein Host ist markiert.",
		textBusy:         "qfiles arbeitet schon auf diesem Host.",
		textDevelopment:  "Dieses qfiles ist ein Entwicklungsbuild und hat kein Release zum Installieren. Installiere hier zuerst ein Release.",
		textLooks:        "Suche nach qfiles auf %s.",
		textUpToDate:     "qfiles %s auf %s ist aktuell.",
		textForeign:      "%s auf %s ist nicht qfiles und bleibt deshalb, wie es ist.",
		textPackaged:     "%s auf %s gehört zu einem Paket. Nimm die Paketverwaltung des Hosts.",
		textSystem:       "Für %s, das System von %s, gibt es kein qfiles.",
		textNoRelease:    "Für das System dieses Hosts ist kein Release von qfiles veröffentlicht.",
		textInstallTitle: "qfiles auf einem Host",
		textInstallAsk:   "qfiles %s auf %s installieren?",
		textUpdateAsk:    "qfiles auf %s von %s auf %s aktualisieren?",
		textInstallThen:  "Dieses Gerät lädt und prüft das Release und kopiert es dann auf den Host.",
		textPlace:        "Ort: %s",
		textVersions:     "Installiert: %s, neu: %s",
		textUpdate:       "Aktualisieren",
		textInstallJob:   "qfiles %s auf %s installieren",
		textPath:         "Die Shell findet %s auf %s noch nicht.",
		textPathThen:     "Trage diese Zeile dort in die Startdatei deiner Shell ein. {hosts.start} startet qfiles auch ohne sie.",

		textNotInstalled: "qfiles ist auf %s nicht installiert. {hosts.install} installiert es.",
		textStarts:       "qfiles auf %s startet.",

		textRemoveTitle: "qfiles entfernen",
		textRemoveAsk:   "qfiles %s von %s entfernen?",
		textRemoveThen:  "Programm, Kurzbefehle und Manpage werden entfernt. Einstellungen und Daten in %s bleiben.",
		textRemoveYes:   "Entfernen",
		textRemoved:     "qfiles ist von %s entfernt. Einstellungen und Daten liegen noch in %s.",
	}
}
