package folder

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textName          kit.TextID = "folder.name"
	textOpening       kit.TextID = "folder.opening"
	textFailed        kit.TextID = "folder.failed"
	textStopped       kit.TextID = "folder.stopped"
	textDenied        kit.TextID = "folder.denied"
	textMissing       kit.TextID = "folder.missing"
	textDisconnected  kit.TextID = "folder.disconnected"
	textNoSearch      kit.TextID = "folder.nosearch"
	textNoViewer      kit.TextID = "folder.noviewer"
	textNoBack        kit.TextID = "folder.noback"
	textNoForward     kit.TextID = "folder.noforward"
	textNoParent      kit.TextID = "folder.noparent"
	textPreviewNarrow kit.TextID = "folder.previewnarrow"
	textPicked        kit.TextID = "folder.picked"
	textPickedFolders kit.TextID = "folder.pickedfolders"
	textDestination   kit.TextID = "folder.destination"
	textReadOnly      kit.TextID = "folder.readonly"

	textKind        kit.TextID = "folder.kind"
	textKindFolder  kit.TextID = "folder.kind.folder"
	textKindLink    kit.TextID = "folder.kind.link"
	textKindFile    kit.TextID = "folder.kind.file"
	textKindSpecial kit.TextID = "folder.kind.special"
	textTarget      kit.TextID = "folder.target"

	textGoTitle  kit.TextID = "folder.go.title"
	textGoYes    kit.TextID = "folder.go.yes"
	textPath     kit.TextID = "folder.path"
	textPathHint kit.TextID = "folder.path.hint"

	textParent  kit.TextID = "folder.parent"
	textBack    kit.TextID = "folder.back"
	textForward kit.TextID = "folder.forward"
	textGo      kit.TextID = "folder.go"
	textSplit   kit.TextID = "folder.split"
	textPreview kit.TextID = "folder.preview"
	textStop    kit.TextID = "folder.stop"
	textOther   kit.TextID = "folder.other"

	textExplainParent    kit.TextID = "folder.explain.parent"
	textExplainBack      kit.TextID = "folder.explain.back"
	textExplainForward   kit.TextID = "folder.explain.forward"
	textExplainGo        kit.TextID = "folder.explain.go"
	textExplainSplit     kit.TextID = "folder.explain.split"
	textExplainPreview   kit.TextID = "folder.explain.preview"
	textExplainRange     kit.TextID = "folder.explain.range"
	textExplainUnselect  kit.TextID = "folder.explain.unselect"
	textExplainSort      kit.TextID = "folder.explain.sort"
	textExplainReverse   kit.TextID = "folder.explain.reverse"
	textExplainDirsFirst kit.TextID = "folder.explain.dirsfirst"
	textExplainHidden    kit.TextID = "folder.explain.hidden"
	textExplainColumns   kit.TextID = "folder.explain.columns"
)

func texts() i18n.Catalogs[kit.TextID] {
	en, de := english(), german()
	maps.Copy(en, projectEnglish())
	maps.Copy(de, projectGerman())
	maps.Copy(en, changeEnglish())
	maps.Copy(de, changeGerman())
	return i18n.Catalogs[kit.TextID]{i18n.English: en, i18n.German: de}
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:          "folder",
		textOpening:       "Opening %s…",
		textFailed:        "Could not open this place: %s {reload} tries again.",
		textStopped:       "Stopped.",
		textDenied:        "You have no permission for this.",
		textMissing:       "It does not exist.",
		textDisconnected:  "The connection to the host is lost.",
		textNoSearch:      "qfiles cannot search below a folder yet.",
		textNoViewer:      "qfiles cannot show the content of files yet.",
		textNoBack:        "There is no folder to go back to.",
		textNoForward:     "There is no folder to go forward to.",
		textNoParent:      "There is no folder above this one.",
		textPreviewNarrow: "The preview shows as soon as the terminal is wide enough.",
		textPicked:        "%d selected, %s",
		textPickedFolders: "without the content of folders (%d)",
		textDestination:   "Copies and moves go here",
		textReadOnly:      "read-only",

		textKind:        "Kind",
		textKindFolder:  "folder",
		textKindLink:    "link",
		textKindFile:    "file",
		textKindSpecial: "device, pipe or socket",
		textTarget:      "Leads to",

		textGoTitle:  "Go to path",
		textGoYes:    "open",
		textPath:     "Path",
		textPathHint: "host:/path for another host",

		textParent:  "up",
		textBack:    "back",
		textForward: "forward",
		textGo:      "path",
		textSplit:   "split",
		textPreview: "preview",
		textStop:    "stop",
		textOther:   "other folder",

		textExplainParent:    "Goes to the folder above and marks the one you came from.",
		textExplainBack:      "Goes back to the folder before.",
		textExplainForward:   "Goes forward again after a step back.",
		textExplainGo:        "Asks for a path, also on another host, and opens it.",
		textExplainSplit:     "Shows two folders side by side, or one again.",
		textExplainPreview:   "Shows or hides the preview beside the list.",
		textExplainRange:     "Starts a range at the marked entry and ends it at the next one.",
		textExplainUnselect:  "Clears the selection in every folder.",
		textExplainSort:      "Sorts by name, size, date or type in turn.",
		textExplainReverse:   "Turns the order around.",
		textExplainDirsFirst: "Lists folders before everything else, or among it.",
		textExplainHidden:    "Shows or hides entries whose name begins with a dot.",
		textExplainColumns:   "Chooses the columns of the list.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textName:          "Ordner",
		textOpening:       "Öffnet %s…",
		textFailed:        "Der Ort ließ sich nicht öffnen: %s {reload} versucht es noch einmal.",
		textStopped:       "Abgebrochen.",
		textDenied:        "Dir fehlt dafür das Recht.",
		textMissing:       "Das gibt es nicht.",
		textDisconnected:  "Die Verbindung zum Host ist unterbrochen.",
		textNoSearch:      "qfiles kann noch nicht unter einem Ordner suchen.",
		textNoViewer:      "qfiles kann den Inhalt von Dateien noch nicht zeigen.",
		textNoBack:        "Es gibt keinen Ordner, zu dem es zurück geht.",
		textNoForward:     "Es gibt keinen Ordner, zu dem es vorwärts geht.",
		textNoParent:      "Über diesem Ordner liegt keiner.",
		textPreviewNarrow: "Die Vorschau erscheint, sobald das Terminal breit genug ist.",
		textPicked:        "%d ausgewählt, %s",
		textPickedFolders: "ohne den Inhalt von Ordnern (%d)",
		textDestination:   "Ziel für Kopieren und Verschieben",
		textReadOnly:      "schreibgeschützt",

		textKind:        "Art",
		textKindFolder:  "Ordner",
		textKindLink:    "Link",
		textKindFile:    "Datei",
		textKindSpecial: "Gerät, Pipe oder Socket",
		textTarget:      "Führt zu",

		textGoTitle:  "Pfad öffnen",
		textGoYes:    "Öffnen",
		textPath:     "Pfad",
		textPathHint: "host:/pfad für einen anderen Host",

		textParent:  "Hoch",
		textBack:    "Zurück",
		textForward: "Vorwärts",
		textGo:      "Pfad",
		textSplit:   "Teilen",
		textPreview: "Vorschau",
		textStop:    "Abbrechen",
		textOther:   "Anderer Ordner",

		textExplainParent:    "Geht in den Ordner darüber und markiert den bisherigen.",
		textExplainBack:      "Geht zum vorigen Ordner zurück.",
		textExplainForward:   "Geht nach einem Schritt zurück wieder vor.",
		textExplainGo:        "Fragt nach einem Pfad, auch auf einem anderen Host, und öffnet ihn.",
		textExplainSplit:     "Zeigt zwei Ordner nebeneinander oder wieder einen.",
		textExplainPreview:   "Blendet die Vorschau neben der Liste ein oder aus.",
		textExplainRange:     "Beginnt einen Bereich beim markierten Eintrag und beendet ihn beim nächsten.",
		textExplainUnselect:  "Hebt die Auswahl in allen Ordnern auf.",
		textExplainSort:      "Sortiert der Reihe nach nach Name, Größe, Datum oder Typ.",
		textExplainReverse:   "Kehrt die Reihenfolge um.",
		textExplainDirsFirst: "Stellt Ordner an den Anfang oder sortiert sie ein.",
		textExplainHidden:    "Zeigt oder verbirgt Einträge, deren Name mit einem Punkt beginnt.",
		textExplainColumns:   "Wählt die Spalten der Liste.",
	}
}
