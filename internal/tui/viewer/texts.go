package viewer

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	textOpening     kit.TextID = "viewer.opening"
	textFailed      kit.TextID = "viewer.failed"
	textSpecial     kit.TextID = "viewer.special"
	textEmpty       kit.TextID = "viewer.empty"
	textLoading     kit.TextID = "viewer.loading"
	textStopped     kit.TextID = "viewer.stopped"
	textEntries     kit.TextID = "viewer.entries"
	textMoreEntries kit.TextID = "viewer.entries.more"

	textPictureLarge  kit.TextID = "viewer.picture.large"
	textPictureBroken kit.TextID = "viewer.picture.broken"
	textPictureOpen   kit.TextID = "viewer.picture.open"
	textPictureAgain  kit.TextID = "viewer.picture.again"

	textBytes       kit.TextID = "viewer.bytes"
	textPlain       kit.TextID = "viewer.plain"
	textPart        kit.TextID = "viewer.part"
	textFollowing   kit.TextID = "viewer.following"
	textPaused      kit.TextID = "viewer.paused"
	textFollowEnded kit.TextID = "viewer.followended"
	textReplaced    kit.TextID = "viewer.replaced"

	textSearching   kit.TextID = "viewer.searching"
	textNoMatch     kit.TextID = "viewer.nomatch"
	textSearchTitle kit.TextID = "viewer.search.title"
	textSearchField kit.TextID = "viewer.search.field"
	textGoTitle     kit.TextID = "viewer.go.title"
	textGoYes       kit.TextID = "viewer.go.yes"
	textGoField     kit.TextID = "viewer.go.field"
	textGoHint      kit.TextID = "viewer.go.hint"
	textGoWrong     kit.TextID = "viewer.go.wrong"

	textGo       kit.TextID = "viewer.go"
	textFollow   kit.TextID = "viewer.follow"
	textHex      kit.TextID = "viewer.hex"
	textStop     kit.TextID = "viewer.stop"
	textNothing  kit.TextID = "viewer.nothing"
	textNoSearch kit.TextID = "viewer.nosearch"

	textExplainGo      kit.TextID = "viewer.explain.go"
	textExplainFollow  kit.TextID = "viewer.explain.follow"
	textExplainHex     kit.TextID = "viewer.explain.hex"
	textExplainWrap    kit.TextID = "viewer.explain.wrap"
	textExplainNumbers kit.TextID = "viewer.explain.numbers"
	textExplainInfo    kit.TextID = "viewer.explain.info"
	textExplainNext    kit.TextID = "viewer.explain.next"
	textExplainPrev    kit.TextID = "viewer.explain.prev"
)

// Texts belong to every area that shows a Preview, with those of package fileinfo.
func Texts() i18n.Catalogs[kit.TextID] {
	out := fileinfo.Texts()
	maps.Copy(out[i18n.English], english())
	maps.Copy(out[i18n.German], german())
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpening:     "Opening %s…",
		textFailed:      "Could not read this file: %s {reload} tries again.",
		textSpecial:     "qfiles shows only the content of files. It never opens devices, pipes and sockets.",
		textEmpty:       "This file is empty.",
		textLoading:     "Loading…",
		textStopped:     "Stopped.",
		textEntries:     "Entries: %d",
		textMoreEntries: "Entries: more than %d",

		textPictureLarge:  "This picture is too large to show.",
		textPictureBroken: "This picture cannot be shown.",
		textPictureOpen:   "Open the file to see the picture.",
		textPictureAgain:  "Reload the file to see the picture.",

		textBytes:       "bytes",
		textPlain:       "text",
		textPart:        "%d %%",
		textFollowing:   "following",
		textPaused:      "following goes on at the end",
		textFollowEnded: "Following has ended: %s",
		textReplaced:    "The file was cut or replaced. This is the new one.",

		textSearching:   "searching %d %%",
		textNoMatch:     "Nothing found for “%s”.",
		textSearchTitle: "Search the file",
		textSearchField: "Text",
		textGoTitle:     "Go to a place in the file",
		textGoYes:       "go",
		textGoField:     "Place",
		textGoHint:      "50%, byte 4096 or address 0x1000",
		textGoWrong:     "Type a share such as 50%, a byte or an address such as 0x1000.",

		textGo:       "go to place",
		textFollow:   "follow",
		textHex:      "hex",
		textStop:     "stop",
		textNothing:  "There is no content to show.",
		textNoSearch: "Search for a text first.",

		textExplainGo:      "Goes to a share of the file, a byte or an address.",
		textExplainFollow:  "Goes to the end and shows what is added to the file.",
		textExplainHex:     "Shows the file as bytes, or as text or picture again.",
		textExplainWrap:    "Wraps long lines, or cuts them at the edge.",
		textExplainNumbers: "Shows or hides the line numbers.",
		textExplainInfo:    "Shows or hides size, time, rights and owner.",
		textExplainNext:    "Goes to the next match, from the end on to the first.",
		textExplainPrev:    "Goes to the match before, from the start on to the last.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpening:     "Öffnet %s…",
		textFailed:      "Die Datei ließ sich nicht lesen: %s {reload} versucht es noch einmal.",
		textSpecial:     "qfiles zeigt nur den Inhalt von Dateien. Geräte, Pipes und Sockets öffnet es nie.",
		textEmpty:       "Diese Datei ist leer.",
		textLoading:     "Lädt…",
		textStopped:     "Abgebrochen.",
		textEntries:     "Einträge: %d",
		textMoreEntries: "Einträge: mehr als %d",

		textPictureLarge:  "Dieses Bild ist zu groß zum Anzeigen.",
		textPictureBroken: "Dieses Bild kann nicht gezeigt werden.",
		textPictureOpen:   "Öffne die Datei, um das Bild zu sehen.",
		textPictureAgain:  "Lade die Datei neu, um das Bild zu sehen.",

		textBytes:       "Bytes",
		textPlain:       "Text",
		textPart:        "%d %%",
		textFollowing:   "läuft mit",
		textPaused:      "läuft am Ende weiter mit",
		textFollowEnded: "Das Mitlaufen ist beendet: %s",
		textReplaced:    "Die Datei wurde gekürzt oder ersetzt. Das ist die neue.",

		textSearching:   "sucht %d %%",
		textNoMatch:     "Nichts gefunden für „%s“.",
		textSearchTitle: "In der Datei suchen",
		textSearchField: "Text",
		textGoTitle:     "Zu einer Stelle der Datei",
		textGoYes:       "Öffnen",
		textGoField:     "Stelle",
		textGoHint:      "50%, Byte 4096 oder Adresse 0x1000",
		textGoWrong:     "Nenne einen Anteil wie 50%, ein Byte oder eine Adresse wie 0x1000.",

		textGo:       "Stelle",
		textFollow:   "Mitlaufen",
		textHex:      "Hex",
		textStop:     "Abbrechen",
		textNothing:  "Es gibt keinen Inhalt zu zeigen.",
		textNoSearch: "Suche zuerst nach einem Text.",

		textExplainGo:      "Geht zu einem Anteil der Datei, einem Byte oder einer Adresse.",
		textExplainFollow:  "Geht ans Ende und zeigt, was zur Datei dazukommt.",
		textExplainHex:     "Zeigt die Datei als Bytes oder wieder als Text oder Bild.",
		textExplainWrap:    "Bricht lange Zeilen um oder schneidet sie am Rand ab.",
		textExplainNumbers: "Blendet die Zeilennummern ein oder aus.",
		textExplainInfo:    "Blendet Größe, Zeit, Rechte und Besitzer ein oder aus.",
		textExplainNext:    "Geht zum nächsten Treffer, vom Ende weiter zum ersten.",
		textExplainPrev:    "Geht zum vorigen Treffer, vom Anfang weiter zum letzten.",
	}
}
