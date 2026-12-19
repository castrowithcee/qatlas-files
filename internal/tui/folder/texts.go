package folder

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	textOpening       kit.TextID = "folder.opening"
	textFailed        kit.TextID = "folder.failed"
	textStopped       kit.TextID = "folder.stopped"
	textNoSearch      kit.TextID = "folder.nosearch"
	textNoBack        kit.TextID = "folder.noback"
	textNoForward     kit.TextID = "folder.noforward"
	textNoParent      kit.TextID = "folder.noparent"
	textPreviewNarrow kit.TextID = "folder.previewnarrow"
	textPicked        kit.TextID = "folder.picked"
	textPickedFolders kit.TextID = "folder.pickedfolders"
	textDestination   kit.TextID = "folder.destination"

	textGoTitle  kit.TextID = "folder.go.title"
	textGoYes    kit.TextID = "folder.go.yes"
	textPath     kit.TextID = "folder.path"
	textPathHint kit.TextID = "folder.path.hint"

	textParent  kit.TextID = "folder.parent"
	textBack    kit.TextID = "folder.back"
	textForward kit.TextID = "folder.forward"
	textGo      kit.TextID = "folder.go"
	textSplit   kit.TextID = "folder.split"
	textView    kit.TextID = "folder.view"
	textNoFile  kit.TextID = "folder.nofile"
	textGone    kit.TextID = "folder.gone"
	textStop    kit.TextID = "folder.stop"
	textOther   kit.TextID = "folder.other"

	textExplainParent    kit.TextID = "folder.explain.parent"
	textExplainBack      kit.TextID = "folder.explain.back"
	textExplainForward   kit.TextID = "folder.explain.forward"
	textExplainGo        kit.TextID = "folder.explain.go"
	textExplainSplit     kit.TextID = "folder.explain.split"
	textExplainInfo      kit.TextID = "folder.explain.info"
	textExplainView      kit.TextID = "folder.explain.view"
	textExplainEdit      kit.TextID = "folder.explain.edit"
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
	about := viewer.Texts()
	maps.Copy(en, about[i18n.English])
	maps.Copy(de, about[i18n.German])
	maps.Copy(en, optionTexts()[i18n.English])
	maps.Copy(de, optionTexts()[i18n.German])
	maps.Copy(en, projectEnglish())
	maps.Copy(de, projectGerman())
	maps.Copy(en, changeEnglish())
	maps.Copy(en, transferEnglish())
	maps.Copy(de, transferGerman())
	maps.Copy(de, changeGerman())
	maps.Copy(en, cloneEnglish())
	maps.Copy(de, cloneGerman())
	maps.Copy(en, deleteEnglish())
	maps.Copy(de, deleteGerman())
	maps.Copy(en, archiveEnglish())
	maps.Copy(de, archiveGerman())
	maps.Copy(en, attributesEnglish())
	maps.Copy(en, securityEnglish())
	maps.Copy(en, checksumEnglish())
	maps.Copy(de, attributesGerman())
	maps.Copy(de, securityGerman())
	maps.Copy(de, checksumGerman())
	maps.Copy(en, compareEnglish())
	maps.Copy(de, compareGerman())
	return i18n.Catalogs[kit.TextID]{i18n.English: en, i18n.German: de}
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpening:       "Opening %s…",
		textFailed:        "Could not open this place: %s {reload} tries again.",
		textStopped:       "Stopped.",
		textNoSearch:      "This only filters the folder. The action \"search files\" searches below it.",
		textNoBack:        "There is no folder to go back to.",
		textNoForward:     "There is no folder to go forward to.",
		textNoParent:      "There is no folder above this one.",
		textPreviewNarrow: "The preview shows as soon as the terminal is wide enough.",
		textPicked:        "%d selected, %s",
		textPickedFolders: "without the content of folders (%d)",
		textDestination:   "Copies and moves go here",

		textGoTitle:  "Go to path",
		textGoYes:    "open",
		textPath:     "Path",
		textPathHint: "host:/path for another host",

		textParent:  "up",
		textBack:    "back",
		textForward: "forward",
		textGo:      "go to path",
		textSplit:   "dual",
		textView:    "view",
		textNoFile:  "No file is marked.",
		textGone:    "The marked entry is not in the list. Mark another one.",
		textStop:    "stop",
		textOther:   "other folder",

		textExplainParent:    "Goes to the folder above and marks the one you came from.",
		textExplainBack:      "Goes back to the folder before.",
		textExplainForward:   "Goes forward again after a step back.",
		textExplainGo:        "Asks for a path, also on another host, and opens it.",
		textExplainSplit:     "Shows two folders side by side, or one again.",
		textExplainInfo:      "Shows or hides the details and the preview of the marked entry.",
		textExplainEdit:      "Opens the marked file in the editor.",
		textExplainView:      "Shows the marked file without changing it, also one that grows or is very large.",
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
		textOpening:       "Öffnet %s…",
		textFailed:        "Der Ort ließ sich nicht öffnen: %s {reload} versucht es noch einmal.",
		textStopped:       "Abgebrochen.",
		textNoSearch:      "Das filtert nur den Ordner. Die Aktion „search files“ sucht darunter.",
		textNoBack:        "Es gibt keinen Ordner, zu dem es zurück geht.",
		textNoForward:     "Es gibt keinen Ordner, zu dem es vorwärts geht.",
		textNoParent:      "Über diesem Ordner liegt keiner.",
		textPreviewNarrow: "Die Vorschau erscheint, sobald das Terminal breit genug ist.",
		textPicked:        "%d ausgewählt, %s",
		textPickedFolders: "ohne den Inhalt von Ordnern (%d)",
		textDestination:   "Ziel für Kopieren und Verschieben",

		textGoTitle:  "Pfad öffnen",
		textGoYes:    "Öffnen",
		textPath:     "Pfad",
		textPathHint: "host:/pfad für einen anderen Host",

		textParent:  "Hoch",
		textBack:    "Zurück",
		textForward: "Vorwärts",
		textGo:      "Pfad öffnen",
		textSplit:   "Zwei Ordner",
		textView:    "Ansehen",
		textNoFile:  "Keine Datei ist markiert.",
		textGone:    "Der markierte Eintrag steht nicht in der Liste. Markiere einen anderen.",
		textStop:    "Abbrechen",
		textOther:   "Anderer Ordner",

		textExplainParent:    "Geht in den Ordner darüber und markiert den bisherigen.",
		textExplainBack:      "Geht zum vorigen Ordner zurück.",
		textExplainForward:   "Geht nach einem Schritt zurück wieder vor.",
		textExplainGo:        "Fragt nach einem Pfad, auch auf einem anderen Host, und öffnet ihn.",
		textExplainSplit:     "Zeigt zwei Ordner nebeneinander oder wieder einen.",
		textExplainInfo:      "Blendet Einzelheiten und Vorschau des markierten Eintrags ein oder aus.",
		textExplainEdit:      "Öffnet die markierte Datei im Editor.",
		textExplainView:      "Zeigt die markierte Datei, ohne sie zu ändern, auch eine, die wächst oder sehr groß ist.",
		textExplainRange:     "Beginnt einen Bereich beim markierten Eintrag und beendet ihn beim nächsten.",
		textExplainUnselect:  "Hebt die Auswahl in allen Ordnern auf.",
		textExplainSort:      "Sortiert der Reihe nach nach Name, Größe, Datum oder Typ.",
		textExplainReverse:   "Kehrt die Reihenfolge um.",
		textExplainDirsFirst: "Stellt Ordner an den Anfang oder sortiert sie ein.",
		textExplainHidden:    "Zeigt oder verbirgt Einträge, deren Name mit einem Punkt beginnt.",
		textExplainColumns:   "Wählt die Spalten der Liste.",
	}
}
