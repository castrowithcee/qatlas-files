package tui

// holdsGerman words each stored format for a person, as formats.Known does in English. A test fails for a format of
// that table without a line here.
var holdsGerman = map[string]string{
	"config.yaml":          "die Einstellungen",
	"favorites.yaml":       "die Favoriten",
	"projects.yaml":        "die angehefteten Projekte",
	"tabs.yaml":            "die angehefteten Tabs",
	"local/tui.yaml":       "das Aussehen der Oberfläche",
	"local/folders.yaml":   "die Ansicht der Ordner",
	"local/suggested.yaml": "die vorgeschlagenen Projekte",
	"local/keys.yaml":      "die Liste der SSH-Schlüssel",
	"local/accounts.yaml":  "die Git-Konten",
	"local/updates.yaml":   "die für eine ältere Version verlassene Version",
	"snippets.yaml":        "die Snippets",
	"local/history.db":     "der Verlauf besuchter Orte",
	"vault document":       "der Tresor",
	"vault ssh-key":        "die SSH-Schlüssel im Tresor",
	"vault git-token":      "die Token der Git-Konten im Tresor",
	"vault unsaved-change": "ungesicherter Text geschützter Dateien",
	"local/unsaved":        "ungesicherte Änderungen",
}
