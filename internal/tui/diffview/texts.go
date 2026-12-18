package diffview

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textModes   kit.TextID = "diffview.modes"
	textCut     kit.TextID = "diffview.cut"
	textNoBreak kit.TextID = "diffview.nobreak"
)

// Texts are the texts of this package, for every area that shows a comparison.
func Texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textModes:   "Mode %s became %s",
			textCut:     "The comparison is too long and ends here.",
			textNoBreak: "(no line break at the end)",
		},
		i18n.German: {
			textModes:   "Modus %s wurde %s",
			textCut:     "Der Vergleich ist zu lang und endet hier.",
			textNoBreak: "(kein Zeilenumbruch am Ende)",
		},
	}
}
