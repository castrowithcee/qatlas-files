package sudo

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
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
)

func texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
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
			textExplainEnd:    "Ends sudo on the host of this tab. A running operation still finishes.",
			textExplainEndAll: "Ends sudo on all hosts. Running operations still finish.",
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
			textExplainEnd:    "Beendet sudo auf dem Host dieses Tabs. Eine laufende Operation kommt noch zum Ende.",
			textExplainEndAll: "Beendet sudo auf allen Hosts. Laufende Operationen kommen noch zum Ende.",
			textNotHere:       "Auf diesem Host ist sudo nicht offen.",
			textNowhere:       "sudo ist auf keinem Host offen.",
			textEnded:         "sudo ist beendet.",
		},
	}
}
