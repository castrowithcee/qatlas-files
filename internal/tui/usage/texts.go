package usage

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	textTitle  kit.TextID = "usage.title"
	textUsage  kit.TextID = "usage.usage"
	textParent kit.TextID = "usage.parent"
	textSudo   kit.TextID = "usage.sudo"
	textStop   kit.TextID = "usage.stop"
	textOpen   kit.TextID = "usage.open"

	textExplainUsage  kit.TextID = "usage.explain.usage"
	textExplainParent kit.TextID = "usage.explain.parent"
	textExplainDelete kit.TextID = "usage.explain.delete"
	textExplainSudo   kit.TextID = "usage.explain.sudo"
	textExplainReload kit.TextID = "usage.explain.reload"

	textColumnUsed  kit.TextID = "usage.column.used"
	textColumnShare kit.TextID = "usage.column.share"
	textColumnName  kit.TextID = "usage.column.name"

	textHere        kit.TextID = "usage.here"
	textFree        kit.TextID = "usage.free"
	textCounting    kit.TextID = "usage.counting"
	textCounted     kit.TextID = "usage.counted"
	textStopped     kit.TextID = "usage.stopped"
	textFailed      kit.TextID = "usage.failed"
	textUnreadable  kit.TextID = "usage.unreadable"
	textOfferSudo   kit.TextID = "usage.offersudo"
	textSizes       kit.TextID = "usage.sizes"
	textInTrash     kit.TextID = "usage.intrash"
	textStale       kit.TextID = "usage.stale"
	textSmaller     kit.TextID = "usage.smaller"
	textNotReadable kit.TextID = "usage.notreadable"
	textEmpty       kit.TextID = "usage.empty"

	textOnlySum kit.TextID = "usage.onlysum"
	textTop     kit.TextID = "usage.top"
	textBusy    kit.TextID = "usage.busy"
	textNoSudo  kit.TextID = "usage.nosudo"
	textNoEntry kit.TextID = "usage.noentry"
)

func catalogs() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{i18n.English: english(), i18n.German: german()}
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textTitle:  "usage: %s",
		textUsage:  "disk usage",
		textParent: "up",
		textSudo:   "try sudo",
		textStop:   "stop",
		textOpen:   "open",

		textExplainUsage:  "Shows what takes the room in the marked folder, or in this one, the largest entries first.",
		textExplainParent: "Goes to the folder above, up to the one that was counted.",
		textExplainDelete: "Puts the selected entries into the trash and takes them out of the sums.",
		textExplainSudo:   "Counts once more and reads with more rights what yours do not reach.",
		textExplainReload: "Counts everything again.",

		textColumnUsed:  "Used",
		textColumnShare: "Share",
		textColumnName:  "Name",

		textHere:        "%s in this folder",
		textFree:        "%s free of %s",
		textCounting:    "Counting… %d entries so far",
		textCounted:     "%d entries are counted.",
		textStopped:     "Stopped, so the sums are only the least. {reload} counts again.",
		textFailed:      "Could not count everything: %s {reload} tries again.",
		textUnreadable:  "Not readable: %d, so a sum with ≥ is only the least.",
		textOfferSudo:   "{usage.sudo} counts again with sudo.",
		textSizes:       "Where the room in use is not known, the size of the files counts.",
		textInTrash:     "What you deleted is in the trash. Its room is free only once you empty the trash.",
		textStale:       "Something has changed since. {reload} counts again.",
		textSmaller:     "%d smaller entries",
		textNotReadable: "not readable",
		textEmpty:       "Nothing takes room here.",

		textOnlySum: "These entries are only added up. Open the folder to see them.",
		textTop:     "This is the folder that was counted.",
		textBusy:    "qfiles is still counting.",
		textNoSudo:  "There is nothing sudo could add here.",
		textNoEntry: "No entry is marked.",

		textSudo + tui.WindowsEnding:      "try administrator rights",
		textOfferSudo + tui.WindowsEnding: "{usage.sudo} counts again with administrator rights.",
		textNoSudo + tui.WindowsEnding:    "Administrator rights add nothing here, or you cannot get them.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textTitle:  "Belegung: %s",
		textUsage:  "Speicherbelegung",
		textParent: "Hoch",
		textSudo:   "Mit sudo zählen",
		textStop:   "Abbrechen",
		textOpen:   "Öffnen",

		textExplainUsage:  "Zeigt, was im markierten Ordner oder in diesem den Platz belegt, das Größte zuerst.",
		textExplainParent: "Geht in den Ordner darüber, bis zu dem, der gezählt wurde.",
		textExplainDelete: "Legt die ausgewählten Einträge in den Papierkorb und nimmt sie aus den Summen.",
		textExplainSudo:   "Zählt noch einmal und liest mit mehr Rechten, wofür deine nicht reichen.",
		textExplainReload: "Zählt alles noch einmal.",

		textColumnUsed:  "Belegt",
		textColumnShare: "Anteil",
		textColumnName:  "Name",

		textHere:        "%s in diesem Ordner",
		textFree:        "%s frei von %s",
		textCounting:    "Zählt… bisher %d Einträge",
		textCounted:     "%d Einträge sind gezählt.",
		textStopped:     "Abgebrochen, die Summen sind also Mindestwerte. {reload} zählt noch einmal.",
		textFailed:      "Nicht alles ließ sich zählen: %s {reload} versucht es noch einmal.",
		textUnreadable:  "Nicht lesbar: %d, eine Summe mit ≥ ist also ein Mindestwert.",
		textOfferSudo:   "{usage.sudo} zählt noch einmal mit sudo.",
		textSizes:       "Wo der belegte Platz nicht bekannt ist, zählt die Größe der Dateien.",
		textInTrash:     "Gelöschtes liegt im Papierkorb. Sein Platz wird erst frei, wenn du den Papierkorb leerst.",
		textStale:       "Seitdem hat sich etwas geändert. {reload} zählt noch einmal.",
		textSmaller:     "%d kleinere Einträge",
		textNotReadable: "nicht lesbar",
		textEmpty:       "Hier belegt nichts Platz.",

		textOnlySum: "Diese Einträge sind nur zusammengezählt. Öffne den Ordner, um sie zu sehen.",
		textTop:     "Das ist der Ordner, der gezählt wurde.",
		textBusy:    "qfiles zählt noch.",
		textNoSudo:  "Mit sudo kommt hier nichts dazu.",
		textNoEntry: "Kein Eintrag ist markiert.",

		textSudo + tui.WindowsEnding:      "Mit Administratorrechten zählen",
		textOfferSudo + tui.WindowsEnding: "{usage.sudo} zählt noch einmal mit Administratorrechten.",
		textNoSudo + tui.WindowsEnding:    "Administratorrechte ändern hier nichts, oder du kannst sie nicht bekommen.",
	}
}
