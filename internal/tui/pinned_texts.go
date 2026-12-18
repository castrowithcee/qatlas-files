package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textKeyPin        kit.TextID = "files.key.tab.pin"
	textKeyUnpin      kit.TextID = "files.key.tab.unpin"
	textExplainPin    kit.TextID = "files.explain.tab.pin"
	textNoPin         kit.TextID = "files.refuse.pin"
	textPinnedAlready kit.TextID = "files.refuse.pinned"
	textPinnedFirst   kit.TextID = "files.pin.first"
	textPinned        kit.TextID = "files.pin.done"
	textUnpinned      kit.TextID = "files.pin.undone"
)

func pinTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textKeyPin:        "pin tab",
			textKeyUnpin:      "unpin tab",
			textExplainPin:    "Opens this tab with every start of qfiles, or no longer.",
			textNoPin:         "Only folders, files, projects and their history can be pinned.",
			textPinnedAlready: "Another tab is pinned for this place already.",
			textPinnedFirst:   "Pinned tabs stay left of the others.",
			textPinned:        "Pinned: %s. It opens with every start.",
			textUnpinned:      "No longer pinned: %s",
		},
		i18n.German: {
			textKeyPin:        "Tab anheften",
			textKeyUnpin:      "Tab lösen",
			textExplainPin:    "Öffnet diesen Tab bei jedem Start von qfiles, oder nicht mehr.",
			textNoPin:         "Nur Ordner, Dateien, Projekte und ihr Verlauf lassen sich anheften.",
			textPinnedAlready: "Für diesen Ort ist schon ein anderer Tab angeheftet.",
			textPinnedFirst:   "Angeheftete Tabs bleiben links von den anderen.",
			textPinned:        "Angeheftet: %s. Der Tab öffnet sich bei jedem Start.",
			textUnpinned:      "Nicht mehr angeheftet: %s",
		},
	}
}
