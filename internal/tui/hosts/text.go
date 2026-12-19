package hosts

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textName          kit.TextID = "hosts.name"
	textColumnHost    kit.TextID = "hosts.column.host"
	textColumnState   kit.TextID = "hosts.column.state"
	textColumnProgram kit.TextID = "hosts.column.program"
	textEmpty         kit.TextID = "hosts.empty"
	textUnreadable    kit.TextID = "hosts.unreadable"
	textVia           kit.TextID = "hosts.via"

	textConnected    kit.TextID = "hosts.connected"
	textConnecting   kit.TextID = "hosts.connecting"
	textDisconnected kit.TextID = "hosts.disconnected"

	textNoProgram  kit.TextID = "hosts.why.noprogram"
	textOldProgram kit.TextID = "hosts.why.oldprogram"
	textKeyChanged kit.TextID = "hosts.why.keychanged"
	textDeclined   kit.TextID = "hosts.why.declined"
	textLogin      kit.TextID = "hosts.why.login"
	textLost       kit.TextID = "hosts.why.lost"
	textFailed     kit.TextID = "hosts.why.failed"

	textOtherTitle kit.TextID = "hosts.other.title"
	textOtherAsk   kit.TextID = "hosts.other.ask"
	textBadHost    kit.TextID = "hosts.other.bad"

	textAskTitle   kit.TextID = "hosts.ask.title"
	textAbout      kit.TextID = "hosts.ask.about"
	textKept       kit.TextID = "hosts.ask.kept"
	textWrong      kit.TextID = "hosts.ask.wrong"
	textNotice     kit.TextID = "hosts.ask.notice"
	textTrustTitle kit.TextID = "hosts.trust.title"
	textTrustAsk   kit.TextID = "hosts.trust.ask"
	textTrustThen  kit.TextID = "hosts.trust.then"
	textTrustYes   kit.TextID = "hosts.trust.yes"

	textKeyOther      kit.TextID = "hosts.key.other"
	textExplainOpen   kit.TextID = "hosts.explain.open"
	textExplainOther  kit.TextID = "hosts.explain.other"
	textExplainReload kit.TextID = "hosts.explain.reload"
)

func texts() i18n.Catalogs[kit.TextID] {
	out := i18n.Catalogs[kit.TextID]{i18n.English: english(), i18n.German: german()}
	for lang, more := range installTexts() {
		maps.Copy(out[lang], more)
	}
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:          "Hosts",
		textColumnHost:    "Host",
		textColumnState:   "Connection",
		textColumnProgram: "qfiles",
		textEmpty:         "Your SSH configuration names no host. {new} opens one by name.",
		textUnreadable:    "Part of the SSH configuration cannot be read: %s",
		textVia:           "%s via %s",

		textConnected:    "connected",
		textConnecting:   "connecting",
		textDisconnected: "not connected",

		textNoProgram:  "This device has no ssh. Install the OpenSSH client to reach other hosts. This device works without it.",
		textOldProgram: "The ssh of this device is too old. Install OpenSSH 8.4 or later to reach other hosts. This device works without it.",
		textKeyChanged: "%s shows another key than the one ssh knows, so qfiles does not connect. The host was set up again, or someone else answers in its place. " +
			"Compare the new fingerprint below with whoever runs the host. Only if it is right, remove the known key from the file named below.",
		textDeclined: "You cancelled the login to %s.",
		textLogin:    "%s refused the login.",
		textLost:     "The connection to %s is lost.",
		textFailed:   "qfiles cannot connect to %s.",

		textOtherTitle: "Other host",
		textOtherAsk:   "A name from the SSH configuration, or user@host:port",
		textBadHost:    "%q is no host.",

		textAskTitle:   "SSH login",
		textAbout:      "For the connection to %s.",
		textKept:       "Only ssh gets what you type. qfiles does not keep it.",
		textWrong:      "The last answer was wrong.",
		textNotice:     "ssh waits for you",
		textTrustTitle: "New host",
		textTrustAsk:   "Trust this new host key?",
		textTrustThen:  "ssh then remembers the key and connects. First compare the fingerprint with whoever runs the host.",
		textTrustYes:   "trust",

		textKeyOther:      "other host",
		textExplainOpen:   "Lists the hosts of your SSH configuration.",
		textExplainOther:  "Opens a host that is not in the list, such as user@host:port.",
		textExplainReload: "Reads the SSH configuration again.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:          "Hosts",
		textColumnHost:    "Host",
		textColumnState:   "Verbindung",
		textColumnProgram: "qfiles",
		textEmpty:         "Deine SSH-Konfiguration nennt keinen Host. {new} öffnet einen über seinen Namen.",
		textUnreadable:    "Ein Teil der SSH-Konfiguration ist nicht lesbar: %s",
		textVia:           "%s über %s",

		textConnected:    "verbunden",
		textConnecting:   "verbindet",
		textDisconnected: "getrennt",

		textNoProgram:  "Auf diesem Gerät fehlt ssh. Installiere den OpenSSH-Client, um andere Hosts zu erreichen. Dieses Gerät geht auch ohne.",
		textOldProgram: "Das ssh dieses Geräts ist zu alt. Installiere OpenSSH 8.4 oder neuer, um andere Hosts zu erreichen. Dieses Gerät geht auch ohne.",
		textKeyChanged: "%s zeigt einen anderen Schlüssel als den, den ssh kennt. Deshalb verbindet qfiles nicht. Der Host wurde neu eingerichtet, oder jemand anderes antwortet an seiner Stelle. " +
			"Vergleiche den neuen Fingerprint unten mit dem Betreiber des Hosts. Nur wenn er stimmt, entferne den bekannten Schlüssel aus der unten genannten Datei.",
		textDeclined: "Du hast die Anmeldung an %s abgebrochen.",
		textLogin:    "%s hat die Anmeldung abgelehnt.",
		textLost:     "Die Verbindung zu %s ist abgebrochen.",
		textFailed:   "qfiles kann sich nicht mit %s verbinden.",

		textOtherTitle: "Anderer Host",
		textOtherAsk:   "Ein Name aus der SSH-Konfiguration oder user@host:port",
		textBadHost:    "%q ist kein Host.",

		textAskTitle:   "SSH-Anmeldung",
		textAbout:      "Für die Verbindung zu %s.",
		textKept:       "Nur ssh bekommt deine Eingabe. qfiles speichert sie nicht.",
		textWrong:      "Die letzte Eingabe war falsch.",
		textNotice:     "ssh wartet auf dich",
		textTrustTitle: "Neuer Host",
		textTrustAsk:   "Diesem neuen Host-Schlüssel vertrauen?",
		textTrustThen:  "ssh merkt sich dann den Schlüssel und verbindet. Vergleiche zuerst den Fingerprint mit dem Betreiber des Hosts.",
		textTrustYes:   "Vertrauen",

		textKeyOther:      "Anderer Host",
		textExplainOpen:   "Zeigt die Hosts deiner SSH-Konfiguration.",
		textExplainOther:  "Öffnet einen Host, der nicht in der Liste steht, etwa user@host:port.",
		textExplainReload: "Liest die SSH-Konfiguration neu.",
	}
}
