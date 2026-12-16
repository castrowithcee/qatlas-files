package tui

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// The sentences for the keys that parts of the kit read.
const (
	textExplainUp       kit.TextID = "files.explain.up"
	textExplainDown     kit.TextID = "files.explain.down"
	textExplainLeft     kit.TextID = "files.explain.left"
	textExplainRight    kit.TextID = "files.explain.right"
	textExplainPageUp   kit.TextID = "files.explain.page.up"
	textExplainPageDown kit.TextID = "files.explain.page.down"
	textExplainFirst    kit.TextID = "files.explain.first"
	textExplainLast     kit.TextID = "files.explain.last"
	textExplainEnter    kit.TextID = "files.explain.enter"
	textExplainNext     kit.TextID = "files.explain.next"
	textExplainPrevious kit.TextID = "files.explain.previous"
	textExplainToggle   kit.TextID = "files.explain.toggle"
	textExplainConfirm  kit.TextID = "files.explain.confirm"
	textExplainForAll   kit.TextID = "files.explain.forall"
	textExplainOutline  kit.TextID = "files.explain.outline"
	// textExplainTake is for the yes of a form. The table explains the key as one of the areas uses it.
	textExplainTake kit.TextID = "files.explain.take"
)

func keyTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textExplainUp:       "Goes one line up.",
			textExplainDown:     "Goes one line down.",
			textExplainLeft:     "Goes to the left or closes what is open here.",
			textExplainRight:    "Goes to the right or opens what is closed here.",
			textExplainPageUp:   "Goes one page up.",
			textExplainPageDown: "Goes one page down.",
			textExplainFirst:    "Goes to the beginning.",
			textExplainLast:     "Goes to the end.",
			textExplainEnter:    "Opens or takes what is marked.",
			textExplainNext:     "Goes to the next part or field.",
			textExplainPrevious: "Goes to the previous part or field.",
			textExplainToggle:   "Selects what is marked, or takes it out again.",
			textExplainConfirm:  "Answers the question with yes.",
			textExplainForAll:   "Uses the answer for every further question of this kind.",
			textExplainOutline:  "Lists all pages of the help.",
			textExplainTake:     "Takes the values and closes the form.",
		},
		i18n.German: {
			textExplainUp:       "Geht eine Zeile nach oben.",
			textExplainDown:     "Geht eine Zeile nach unten.",
			textExplainLeft:     "Geht nach links oder klappt hier zu, was offen ist.",
			textExplainRight:    "Geht nach rechts oder klappt hier auf, was geschlossen ist.",
			textExplainPageUp:   "Geht eine Seite nach oben.",
			textExplainPageDown: "Geht eine Seite nach unten.",
			textExplainFirst:    "Geht an den Anfang.",
			textExplainLast:     "Geht ans Ende.",
			textExplainEnter:    "Öffnet oder übernimmt, was markiert ist.",
			textExplainNext:     "Geht zum nächsten Teil oder Feld.",
			textExplainPrevious: "Geht zum vorigen Teil oder Feld.",
			textExplainToggle:   "Wählt aus, was markiert ist, oder nimmt es wieder heraus.",
			textExplainConfirm:  "Beantwortet die Frage mit Ja.",
			textExplainForAll:   "Nimmt die Antwort für jede weitere Frage dieser Art.",
			textExplainOutline:  "Zeigt alle Seiten der Hilfe.",
			textExplainTake:     "Übernimmt die Angaben und schließt das Formular.",
		},
	}
}
