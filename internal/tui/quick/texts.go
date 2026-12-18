package quick

import (
	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

const (
	textQuick           kit.TextID = "quick.title"
	textExplainQuick    kit.TextID = "quick.explain"
	textBookmark        kit.TextID = "quick.bookmark"
	textExplainBookmark kit.TextID = "quick.explain.bookmark"
	textNoPlace         kit.TextID = "quick.noplace"
	textNewTab          kit.TextID = "quick.newtab"
	textEdit            kit.TextID = "quick.edit"
	textRemove          kit.TextID = "quick.remove"
	textExplainNewTab   kit.TextID = "quick.newtab.explain"
	textExplainEdit     kit.TextID = "quick.edit.explain"
	textExplainRemove   kit.TextID = "quick.remove.explain"
	textKeep            kit.TextID = "quick.keep"
	textUnread          kit.TextID = "quick.unread"
	textNothing         kit.TextID = "quick.nothing"
	textColumnName      kit.TextID = "quick.column.name"
	textColumnPlace     kit.TextID = "quick.column.place"
	textColumnTags      kit.TextID = "quick.column.tags"
	textFavorites       kit.TextID = "quick.group.favorites"
	textProjects        kit.TextID = "quick.group.projects"
	textHosts           kit.TextID = "quick.group.hosts"
	textVisited         kit.TextID = "quick.group.visited"
	textIsFile          kit.TextID = "quick.kind.file"
	textIsProject       kit.TextID = "quick.kind.project"
	textOnlyFavorites   kit.TextID = "quick.onlyfavorites"
	textHostStays       kit.TextID = "quick.hoststays"
	textRemoveTitle     kit.TextID = "quick.remove.title"
	textRemoveAsk       kit.TextID = "quick.remove.ask"
	textRemoveThen      kit.TextID = "quick.remove.then"
	textGoneTitle       kit.TextID = "quick.gone.title"
	textGone            kit.TextID = "quick.gone"
	textBookmarkTitle   kit.TextID = "quick.bookmark.title"
	textEditTitle       kit.TextID = "quick.edit.title"
	textSave            kit.TextID = "quick.save"
	textSaved           kit.TextID = "quick.saved"
	textNameHint        kit.TextID = "quick.name.hint"
	textTagsHint        kit.TextID = "quick.tags.hint"
)

func texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textQuick: "quick access", textExplainQuick: "Opens a favorite, project, host or visited place.",
			textBookmark: "favorite", textExplainBookmark: "Makes the marked entry or this folder a favorite, or changes it.",
			textNoPlace:       "There is no place for a favorite here.",
			textExplainNewTab: "Opens the marked place in a new tab.", textExplainEdit: "Changes the name and the tags of the marked favorite.",
			textExplainRemove: "Takes the marked place out of the list. The place itself stays.",
			textNewTab:        "new tab", textEdit: "edit", textRemove: "remove", textKeep: "keep",
			textUnread: "Some entries are missing: %s", textNothing: "Nothing here yet. Favorites, pinned projects and visited places show up in this list.",
			textColumnName: "Name", textColumnPlace: "Place", textColumnTags: "Tags",
			textFavorites: "Favorites", textProjects: "Projects", textHosts: "Hosts", textVisited: "Visited",
			textIsFile: "file", textIsProject: "project",
			textOnlyFavorites: "Only favorites have a name and tags to change here.", textHostStays: "Hosts come from your SSH configuration.",
			textRemoveTitle: "Remove entry", textRemoveAsk: "Remove %s from this list?", textRemoveThen: "Files and folders stay as they are.",
			textGoneTitle: "Not there any more", textGone: "%s does not exist any more. Remove it from the quick access?",
			textBookmarkTitle: "Favorite", textEditTitle: "Change favorite", textSave: "save", textSaved: "Favorite saved: %s",
			textNameHint: "Empty takes the name of the file or folder.", textTagsHint: "Words to find it by, parted by spaces.",
		},
		i18n.German: {
			textQuick: "Schnellzugriff", textExplainQuick: "Öffnet einen Favoriten, ein Projekt, einen Host oder einen besuchten Ort.",
			textBookmark: "Favorit", textExplainBookmark: "Macht den markierten Eintrag oder diesen Ordner zum Favoriten oder ändert ihn.",
			textNoPlace:       "Hier gibt es keinen Ort für einen Favoriten.",
			textExplainNewTab: "Öffnet den markierten Ort in einem neuen Tab.", textExplainEdit: "Ändert Namen und Tags des markierten Favoriten.",
			textExplainRemove: "Nimmt den markierten Ort aus der Liste. Der Ort selbst bleibt.",
			textNewTab:        "Neuer Tab", textEdit: "Ändern", textRemove: "Entfernen", textKeep: "Behalten",
			textUnread: "Einige Einträge fehlen: %s", textNothing: "Noch ist hier nichts. Favoriten, angeheftete Projekte und besuchte Orte erscheinen in dieser Liste.",
			textColumnName: "Name", textColumnPlace: "Ort", textColumnTags: "Tags",
			textFavorites: "Favoriten", textProjects: "Projekte", textHosts: "Hosts", textVisited: "Besucht",
			textIsFile: "Datei", textIsProject: "Projekt",
			textOnlyFavorites: "Nur Favoriten haben hier einen Namen und Tags zum Ändern.", textHostStays: "Hosts kommen aus deiner SSH-Konfiguration.",
			textRemoveTitle: "Eintrag entfernen", textRemoveAsk: "%s aus dieser Liste entfernen?", textRemoveThen: "Dateien und Ordner bleiben, wie sie sind.",
			textGoneTitle: "Nicht mehr da", textGone: "%s gibt es nicht mehr. Aus dem Schnellzugriff entfernen?",
			textBookmarkTitle: "Favorit", textEditTitle: "Favorit ändern", textSave: "Speichern", textSaved: "Favorit gespeichert: %s",
			textNameHint: "Leer gilt der Name der Datei oder des Ordners.", textTagsHint: "Wörter zum Finden, durch Leerzeichen getrennt.",
		},
	}
}
