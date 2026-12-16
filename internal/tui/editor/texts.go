package editor

import (
	"maps"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	textOpening kit.TextID = "editor.opening"
	textFailed  kit.TextID = "editor.failed"
	textNewFile kit.TextID = "editor.newfile"
	textSaving  kit.TextID = "editor.saving"
	textWork    kit.TextID = "editor.work"
	textBusy    kit.TextID = "editor.busy"
	textNothing kit.TextID = "editor.nothing"
	textFull    kit.TextID = "editor.full"

	textTooLarge kit.TextID = "editor.refused.large"
	textBinary   kit.TextID = "editor.refused.binary"
	textEncoding kit.TextID = "editor.refused.encoding"
	textSpecial  kit.TextID = "editor.refused.special"

	textSaved      kit.TextID = "editor.saved"
	textNotSaved   kit.TextID = "editor.notsaved"
	textSaveFailed kit.TextID = "editor.savefailed"
	textIncomplete kit.TextID = "editor.incomplete"
	textNoFolder   kit.TextID = "editor.nofolder"

	textReloadAsk  kit.TextID = "editor.reload.ask"
	textReloadThen kit.TextID = "editor.reload.then"
	textNotLoaded  kit.TextID = "editor.notloaded"
	textTyped      kit.TextID = "editor.typed"

	textChanged     kit.TextID = "editor.changed"
	textMixed       kit.TextID = "editor.mixed"
	textChangedThen kit.TextID = "editor.changed.then"
	textTaken       kit.TextID = "editor.taken"
	textTakenThen   kit.TextID = "editor.taken.then"
	textGone        kit.TextID = "editor.gone"
	textGoneThen    kit.TextID = "editor.gone.then"
	textBlocked     kit.TextID = "editor.blocked"
	textBlockedThen kit.TextID = "editor.blocked.then"
	textNoText      kit.TextID = "editor.notext"
	textSigns       kit.TextID = "editor.signs"
	textOpenLine    kit.TextID = "editor.openline"
	textMore        kit.TextID = "editor.more"
	textOver        kit.TextID = "editor.over"
	textExplainOver kit.TextID = "editor.over.explain"
	textExplainLoad kit.TextID = "editor.load.explain"
	textAgain       kit.TextID = "editor.again"
	textLoad        kit.TextID = "editor.load"

	textSaveAs        kit.TextID = "editor.saveas"
	textNew           kit.TextID = "editor.new"
	textStart         kit.TextID = "editor.start"
	textPath          kit.TextID = "editor.path"
	textNeedsName     kit.TextID = "editor.needsname"
	textOpenElsewhere kit.TextID = "editor.openelsewhere"

	textExplainSave   kit.TextID = "editor.explain.save"
	textExplainSaveAs kit.TextID = "editor.explain.saveas"
	textExplainNew    kit.TextID = "editor.explain.new"
	textExplainReload kit.TextID = "editor.explain.reload"
	textExplainEdit   kit.TextID = "editor.explain.edit"
)

func texts() i18n.Catalogs[kit.TextID] {
	out := fileinfo.Texts()
	maps.Copy(out[i18n.English], english())
	maps.Copy(out[i18n.German], german())
	maps.Copy(out[i18n.English], unsavedEnglish())
	maps.Copy(out[i18n.German], unsavedGerman())
	maps.Copy(out[i18n.English], externalEnglish())
	maps.Copy(out[i18n.German], externalGerman())
	return out
}

func english() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpening: "Opening %s…",
		textFailed:  "Could not open this file: %s {reload} tries again.",
		textNewFile: "new file: {save} creates it",
		textSaving:  "saving…",
		textWork:    "saving %s",
		textBusy:    "Wait until the file is read or saved.",
		textNothing: "No file is open here.",
		textFull:    "The text would get larger than 8 MiB. Nothing changed.",

		textTooLarge: "%s is larger than 8 MiB, so it only shows here.",
		textBinary:   "%s is no text, so it shows as bytes.",
		textEncoding: "%s is not UTF-8, so it shows as bytes.",
		textSpecial:  "%s is no file that can be edited.",

		textSaved:      "Saved: %s",
		textNotSaved:   "Not saved.",
		textSaveFailed: "Not saved: %s",
		textIncomplete: "The file may now hold a mix of old and new content. Your whole text is still here. Save it again.",
		textNoFolder:   "The folder %s does not exist.",

		textReloadAsk:  "%s has unsaved changes. Reload the file?",
		textReloadThen: "Your changes are lost.",
		textNotLoaded:  "Not reloaded: %s",
		textTyped:      "Not reloaded, because you have typed meanwhile.",

		textChanged:     "%s has changed since it was read.",
		textMixed:       "%s holds neither the old text nor yours. A save broke off, or something else changed it.",
		textChangedThen: "Overwriting loses what is only in the file. Reloading loses your changes.",
		textTaken:       "%s exists already.",
		textTakenThen:   "Overwriting loses what is only in the file.",
		textGone:        "%s is gone.",
		textGoneThen:    "Saving makes it again, with you as the owner.",
		textBlocked:     "%s is too large by now or no regular file.",
		textBlockedThen: "qfiles cannot compare it and does not overwrite it.",
		textNoText:      "The file holds no UTF-8 text any more.",
		textSigns:       "- only in the file, + only in your text",
		textOpenLine:    "(no line break)",
		textMore:        "… and more",
		textOver:        "overwrite",
		textExplainOver: "Replaces the file with the text of this tab.",
		textExplainLoad: "Takes the file as it is now. The changes of this tab are lost.",
		textAgain:       "make it again",
		textLoad:        "reload, lose mine",

		textSaveAs:        "save as",
		textNew:           "write new file",
		textStart:         "start",
		textPath:          "Path",
		textNeedsName:     "Name a file, not a folder.",
		textOpenElsewhere: "Another tab edits this file. Close it first.",

		textExplainSave:   "Writes the text to its file.",
		textExplainSaveAs: "Writes the text to another file on the same host and goes on with that one.",
		textExplainNew:    "Asks for a path and opens an empty text. Saving creates the file.",
		textExplainReload: "Reads the file again and asks first when changes are unsaved.",
		textExplainEdit:   "Opens this file in the editor.",
	}
}

func german() map[kit.TextID]string {
	return map[kit.TextID]string{
		textOpening: "Öffnet %s…",
		textFailed:  "Die Datei ließ sich nicht öffnen: %s {reload} versucht es noch einmal.",
		textNewFile: "neue Datei: {save} legt sie an",
		textSaving:  "speichert…",
		textWork:    "speichert %s",
		textBusy:    "Warte, bis die Datei gelesen oder gespeichert ist.",
		textNothing: "Hier ist keine Datei offen.",
		textFull:    "Der Text würde größer als 8 MiB. Nichts geändert.",

		textTooLarge: "%s ist größer als 8 MiB und lässt sich nur ansehen.",
		textBinary:   "%s ist kein Text und erscheint als Bytes.",
		textEncoding: "%s ist nicht in UTF-8 und erscheint als Bytes.",
		textSpecial:  "%s ist keine Datei, die sich bearbeiten lässt.",

		textSaved:      "Gespeichert: %s",
		textNotSaved:   "Nicht gespeichert.",
		textSaveFailed: "Nicht gespeichert: %s",
		textIncomplete: "Die Datei kann jetzt alten und neuen Inhalt gemischt enthalten. Dein ganzer Text ist noch hier. Speichere ihn erneut.",
		textNoFolder:   "Den Ordner %s gibt es nicht.",

		textReloadAsk:  "%s hat ungespeicherte Änderungen. Datei neu laden?",
		textReloadThen: "Deine Änderungen gehen verloren.",
		textNotLoaded:  "Nicht neu geladen: %s",
		textTyped:      "Nicht neu geladen, weil du inzwischen getippt hast.",

		textChanged:     "%s wurde seit dem Laden geändert.",
		textMixed:       "%s enthält weder den alten Text noch deinen. Ein Speichern brach ab, oder etwas anderes hat die Datei geändert.",
		textChangedThen: "Überschreiben verwirft, was nur in der Datei steht. Neu laden verwirft deine Änderungen.",
		textTaken:       "%s gibt es schon.",
		textTakenThen:   "Überschreiben verwirft, was nur in der Datei steht.",
		textGone:        "%s gibt es nicht mehr.",
		textGoneThen:    "Speichern legt die Datei neu an, mit dir als Besitzer.",
		textBlocked:     "%s ist inzwischen zu groß oder keine normale Datei mehr.",
		textBlockedThen: "qfiles kann sie nicht vergleichen und überschreibt sie nicht.",
		textNoText:      "Die Datei enthält keinen UTF-8-Text mehr.",
		textSigns:       "- nur in der Datei, + nur in deinem Text",
		textOpenLine:    "(ohne Zeilenumbruch)",
		textMore:        "… und mehr",
		textOver:        "Überschreiben",
		textExplainOver: "Ersetzt die Datei durch den Text dieses Tabs.",
		textExplainLoad: "Nimmt die Datei, wie sie jetzt ist. Die Änderungen dieses Tabs gehen verloren.",
		textAgain:       "Neu anlegen",
		textLoad:        "Neu laden, meine verwerfen",

		textSaveAs:        "Speichern unter",
		textNew:           "Neue Datei schreiben",
		textStart:         "Beginnen",
		textPath:          "Pfad",
		textNeedsName:     "Nenne eine Datei, keinen Ordner.",
		textOpenElsewhere: "Ein anderer Tab bearbeitet diese Datei. Schließe ihn zuerst.",

		textExplainSave:   "Schreibt den Text in seine Datei.",
		textExplainSaveAs: "Schreibt den Text in eine andere Datei auf demselben Host und arbeitet mit ihr weiter.",
		textExplainNew:    "Fragt nach einem Pfad und öffnet einen leeren Text. Speichern legt die Datei an.",
		textExplainReload: "Liest die Datei neu und fragt vorher bei ungespeicherten Änderungen.",
		textExplainEdit:   "Öffnet diese Datei im Editor.",
	}
}
