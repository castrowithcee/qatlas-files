package sudo

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	textTitle       kit.TextID = "sudo.title"
	textAskPassword kit.TextID = "sudo.ask.password"
	textAskUse      kit.TextID = "sudo.ask.use"
	textUse         kit.TextID = "sudo.use"
	textDenied      kit.TextID = "sudo.denied"
	textWrong       kit.TextID = "sudo.wrong"
	textNotKept     kit.TextID = "sudo.notkept"
	textForOne      kit.TextID = "sudo.for.one"
	textForMinutes  kit.TextID = "sudo.for.minutes"
	textUntilQuit   kit.TextID = "sudo.for.quit"

	textMarkLeft   kit.TextID = "sudo.mark.left"
	textMarkOpen   kit.TextID = "sudo.mark.open"
	textMarkEnding kit.TextID = "sudo.mark.ending"

	textEnd           kit.TextID = "sudo.key.end"
	textEndAll        kit.TextID = "sudo.key.all"
	textExplainEnd    kit.TextID = "sudo.explain.end"
	textExplainEndAll kit.TextID = "sudo.explain.all"
	textNotHere       kit.TextID = "sudo.refuse.here"
	textNowhere       kit.TextID = "sudo.refuse.nowhere"
	textEnded         kit.TextID = "sudo.ended"

	textTitleWindow kit.TextID = "sudo.window.title"
	textAskWindow   kit.TextID = "sudo.window.ask"
	textWindowThen  kit.TextID = "sudo.window.then"
	textGoOn        kit.TextID = "sudo.window.yes"
	textMarkWindow  kit.TextID = "sudo.window.mark"
)

func texts() i18n.Catalogs[kit.TextID] {
	all := i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textTitle:       "sudo",
			textAskPassword: "Your password for sudo on %s",
			textAskUse:      "Go on with sudo on %s? It asks for no password there.",
			textUse:         "use sudo",
			textDenied:      "You have no permission for this:",
			textWrong:       "The last password was wrong.",
			textNotKept:     "Only sudo gets the password. qfiles does not keep it.",
			textForOne:      "sudo then holds for this operation only.",
			textForMinutes:  "sudo then stays open on this host for %d min.",
			textUntilQuit:   "sudo then stays open on this host until qfiles ends.",

			textMarkLeft:   "sudo: %d min",
			textMarkOpen:   "sudo is open",
			textMarkEnding: "sudo ends soon",

			textEnd:           "end sudo",
			textEndAll:        "end sudo everywhere",
			textExplainEnd:    "Ends the additional rights on the host of this tab. A running operation still finishes.",
			textExplainEndAll: "Ends the additional rights on all hosts. Running operations still finish.",
			textNotHere:       "sudo is not open on this host.",
			textNowhere:       "sudo is not open on any host.",
			textEnded:         "sudo has ended.",
		},
		i18n.German: {
			textTitle:       "sudo",
			textAskPassword: "Dein Passwort für sudo, Host: %s",
			textAskUse:      "Mit sudo weitermachen? Host: %s. sudo will dort kein Passwort.",
			textUse:         "sudo nutzen",
			textDenied:      "Dir fehlt das Recht hierfür:",
			textWrong:       "Das letzte Passwort war falsch.",
			textNotKept:     "Nur sudo bekommt das Passwort. qfiles speichert es nicht.",
			textForOne:      "sudo gilt dann nur für diese Operation.",
			textForMinutes:  "sudo bleibt dann auf diesem Host %d min offen.",
			textUntilQuit:   "sudo bleibt dann auf diesem Host offen, bis qfiles endet.",

			textMarkLeft:   "sudo: %d min",
			textMarkOpen:   "sudo ist offen",
			textMarkEnding: "sudo endet gleich",

			textEnd:           "sudo beenden",
			textEndAll:        "sudo überall beenden",
			textExplainEnd:    "Beendet die zusätzlichen Rechte auf dem Host dieses Tabs. Eine laufende Operation kommt noch zum Ende.",
			textExplainEndAll: "Beendet die zusätzlichen Rechte auf allen Hosts. Laufende Operationen kommen noch zum Ende.",
			textNotHere:       "Auf diesem Host ist sudo nicht offen.",
			textNowhere:       "sudo ist auf keinem Host offen.",
			textEnded:         "sudo ist beendet.",
		},
	}
	for lang, texts := range windowsTexts() {
		maps.Copy(all[lang], texts)
	}
	return all
}

// windowsTexts are about the rights of an administrator, which Windows gives after a window of its own.
func windowsTexts() i18n.Catalogs[kit.TextID] {
	const on = tui.WindowsEnding
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textTitleWindow:     "Administrator rights",
			textAskWindow:       "Go on with administrator rights on %s?",
			textWindowThen:      "Windows then opens a window of its own and asks once more, or for an administrator account. Agree there if the program is qfiles.",
			textGoOn:            "go on",
			textForOne + on:     "The rights then hold for this operation only.",
			textForMinutes + on: "The rights then stay open for %d min.",
			textUntilQuit + on:  "The rights then stay open until qfiles ends.",

			textMarkWindow:      "answer the window of Windows",
			textMarkLeft + on:   "administrator rights: %d min",
			textMarkOpen + on:   "administrator rights are open",
			textMarkEnding + on: "administrator rights end soon",

			textEnd + on:     "end administrator rights",
			textEndAll + on:  "end administrator rights everywhere",
			textNotHere + on: "Administrator rights are not open on this host.",
			textNowhere + on: "Administrator rights are not open on any host.",
			textEnded + on:   "The administrator rights have ended.",
		},
		i18n.German: {
			textTitleWindow:     "Administratorrechte",
			textAskWindow:       "Mit Administratorrechten weitermachen? Host: %s.",
			textWindowThen:      "Danach öffnet Windows ein eigenes Fenster und fragt noch einmal oder nach einem Administratorkonto. Stimme dort zu, wenn das Programm qfiles ist.",
			textGoOn:            "Weiter",
			textForOne + on:     "Die Rechte gelten dann nur für diese Operation.",
			textForMinutes + on: "Die Rechte bleiben dann %d min offen.",
			textUntilQuit + on:  "Die Rechte bleiben dann offen, bis qfiles endet.",

			textMarkWindow:      "Antworte im Fenster von Windows",
			textMarkLeft + on:   "Administratorrechte: %d min",
			textMarkOpen + on:   "Administratorrechte sind offen",
			textMarkEnding + on: "Administratorrechte enden gleich",

			textEnd + on:     "Administratorrechte beenden",
			textEndAll + on:  "Administratorrechte überall beenden",
			textNotHere + on: "Auf diesem Host sind keine Administratorrechte offen.",
			textNowhere + on: "Auf keinem Host sind Administratorrechte offen.",
			textEnded + on:   "Die Administratorrechte sind beendet.",
		},
	}
}
