package settings

import (
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/uiprefs"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	fieldSudo     kit.FieldID = "sudo"
	fieldMinutes  kit.FieldID = "minutes"
	fieldStandard kit.FieldID = "standard"
	fieldEditor   kit.FieldID = "editor"
	fieldClone    kit.FieldID = "clone"
	fieldSuggest  kit.FieldID = "suggest"
	fieldVault    kit.FieldID = "vault"
	fieldFile     kit.FieldID = "file"
	fieldChannel  kit.FieldID = "channel"

	channelStable     kit.ChoiceID = store.ChannelStable
	channelCandidates kit.ChoiceID = store.ChannelReleaseCandidate

	everyOperation kit.ChoiceID = "every"
	someMinutes    kit.ChoiceID = "minutes"
	untilQuit      kit.ChoiceID = "quit"

	suggestYes kit.ChoiceID = "yes"
	suggestNo  kit.ChoiceID = "no"

	general kit.SectionID = "general"
	device  kit.SectionID = "device"
)

// editorHint names what stands in for an empty external editor on this device.
func editorHint() kit.TextID {
	if runtime.GOOS == "windows" {
		return textEditorHintWindows
	}
	return textEditorHint
}

func (p *page) spec() (kit.FormSpec, error) {
	c := p.shown.config
	mode, minutes := someMinutes, c.Sudo.InMinutes()
	switch c.Sudo {
	case store.EveryOperation:
		mode, minutes = everyOperation, 5
	case store.UntilQuit:
		mode, minutes = untilQuit, 5
	}
	suggest := suggestNo
	if c.SuggestProjects {
		suggest = suggestYes
	}
	fields := []kit.FormField{
		{ID: fieldSudo, Section: general, Kind: kit.FieldChoice, Label: tui.RightsText(p.windows, textSudo), Hint: tui.RightsText(p.windows, textSudoHint), Value: kit.FormValue{Choice: mode},
			Choices: []kit.Choice{{ID: everyOperation, Label: textSudoEvery}, {ID: someMinutes, Label: textSudoMinutes}, {ID: untilQuit, Label: textSudoQuit}}},
		{ID: fieldMinutes, Section: general, Kind: kit.FieldText, Label: textMinutes, Hint: textMinutesHint, Value: kit.FormValue{Text: strconv.Itoa(minutes)}},
		{ID: fieldStandard, Section: general, Kind: kit.FieldChoice, Label: textStandard, Hint: textStandardHint, Value: kit.FormValue{Choice: kit.ChoiceID(c.Standard)},
			Choices: []kit.Choice{{ID: kit.ChoiceID(store.BuiltIn), Label: textStandardOwn}, {ID: kit.ChoiceID(store.External), Label: textEditor}}},
		{ID: fieldEditor, Section: general, Kind: kit.FieldText, Label: textEditor, Hint: editorHint(), Value: kit.FormValue{Text: c.Editor}},
		{ID: fieldClone, Section: general, Kind: kit.FieldText, Label: textClone, Hint: textCloneHint, Value: kit.FormValue{Text: fsys.Native("", c.CloneDir)}},
		{ID: fieldVault, Section: general, Kind: kit.FieldText, Label: textVault, Hint: textVaultHint, Value: kit.FormValue{Text: strconv.Itoa(c.VaultMinutes)}},
		{ID: fieldSuggest, Section: general, Kind: kit.FieldChoice, Label: textSuggest, Hint: textSuggestHint, Value: kit.FormValue{Choice: suggest},
			Choices: []kit.Choice{{ID: suggestYes, Label: textSuggestYes}, {ID: suggestNo, Label: textSuggestNo}}},
		{ID: fieldFile, Section: general, Kind: kit.FieldReadOnly, Label: textFile, Value: kit.FormValue{Text: short(p.files.Config.Path())}},
	}
	look, err := p.shell.PreferenceFields(device).Fields(p.shown.look)
	if err != nil {
		return kit.FormSpec{}, err
	}
	// qfiles always starts with the files.
	p.look = slices.DeleteFunc(look, func(f kit.FormField) bool { return f.ID == uiprefs.FieldStart })
	channel := channelStable
	if p.shown.updates.ReleaseCandidates() {
		channel = channelCandidates
	}
	fields = append(append(fields, p.look...), kit.FormField{ID: fieldChannel, Section: device, Kind: kit.FieldChoice, Label: textChannel, Hint: textChannelHint,
		Value: kit.FormValue{Choice: channel}, Choices: []kit.Choice{{ID: channelStable, Label: textChannelStable}, {ID: channelCandidates, Label: textChannelCandidates}}})
	return kit.FormSpec{
		Sections: []kit.FormSection{{ID: general, Title: textGeneral}, {ID: device, Title: textDevice}},
		Fields:   fields,
		Keys: kit.FormKeys{Up: tui.ActUp, Down: tui.ActDown, Next: tui.ActNext, Prev: tui.ActPrevious, PageUp: tui.ActPageUp, PageDown: tui.ActPageDown,
			Left: tui.ActLeft, Right: tui.ActRight, First: tui.ActFirst, Last: tui.ActLast, Enter: tui.ActEnter, Toggle: tui.ActToggle,
			Save: kit.ActionSave, Back: kit.ActionBack},
	}, nil
}

// short writes the home of the user as "~".
func short(path string) string {
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(path, home); ok && rest != "" && strings.Contains(fsys.Separators(), rest[:1]) {
			return "~" + rest
		}
	}
	return path
}

// entered is what the form holds. It shows what is wrong under its field and reports false then.
func (p *page) entered() (state, bool) {
	values := p.form.Values()
	next := p.shown
	var problems []kit.FormProblem
	wrong := func(id kit.FieldID, cause, step kit.TextID) {
		problems = append(problems, kit.FormProblem{Field: id, Cause: p.shell.Text().Lookup(cause), NextStep: p.shell.Text().Lookup(step)})
	}
	switch values[fieldSudo].Choice {
	case everyOperation:
		next.config.Sudo = store.EveryOperation
	case untilQuit:
		next.config.Sudo = store.UntilQuit
	default:
		n, err := strconv.Atoi(strings.TrimSpace(values[fieldMinutes].Text))
		if err != nil || n < 1 || n > store.MaxSudoMinutes {
			wrong(fieldMinutes, textMinutesWrong, textMinutesHint)
			break
		}
		next.config.Sudo = store.Minutes(n)
	}
	next.config.Standard = store.StandardEditor(values[fieldStandard].Choice)
	next.config.Editor = strings.TrimSpace(values[fieldEditor].Text)
	if store.CheckEditor(next.config.Editor) != nil {
		wrong(fieldEditor, textEditorWrong, editorHint())
	}
	next.config.CloneDir = fsys.Typed("", strings.TrimSpace(values[fieldClone].Text))
	if store.CheckCloneDir(next.config.CloneDir) != nil {
		wrong(fieldClone, textCloneWrong, textCloneHint)
	}
	next.config.SuggestProjects = values[fieldSuggest].Choice == suggestYes
	minutes, err := strconv.Atoi(strings.TrimSpace(values[fieldVault].Text))
	if err != nil || store.CheckVaultMinutes(minutes) != nil {
		wrong(fieldVault, textMinutesWrong, textVaultHint)
	}
	next.config.VaultMinutes = minutes
	// An unknown value already reads as stable, so only another choice rewrites it.
	if choice := values[fieldChannel].Choice; (choice == channelCandidates) != p.shown.updates.ReleaseCandidates() {
		next.updates.Channel = string(choice)
	}
	// Something else may have changed the look meanwhile, so only what was chosen here counts.
	for _, f := range p.look {
		if values[f.ID].Choice == f.Value.Choice {
			delete(values, f.ID)
		}
	}
	look, refused := p.shell.PreferenceFields(device).Take(p.shell.Preferences(), values, p.shell.Text())
	next.look, problems = look, append(problems, refused...)
	p.form.SetProblems(problems)
	return next, len(problems) == 0
}

func (p *page) problem(field kit.FieldID, cause string, step kit.TextID) {
	if p.form != nil {
		p.form.SetProblems([]kit.FormProblem{{Field: field, Cause: cause, NextStep: p.shell.Text().Lookup(step)}})
	}
}

const (
	textName              kit.TextID = "settings.name"
	textExplainOpen       kit.TextID = "settings.explain.open"
	textExplainSave       kit.TextID = "settings.explain.save"
	textNothing           kit.TextID = "settings.nothing"
	textSaved             kit.TextID = "settings.saved"
	textBroken            kit.TextID = "settings.broken"
	textFixFile           kit.TextID = "settings.fix"
	textConflictTitle     kit.TextID = "settings.conflict.title"
	textConflict          kit.TextID = "settings.conflict"
	textConflictThen      kit.TextID = "settings.conflict.then"
	textReload            kit.TextID = "settings.conflict.reload"
	textGeneral           kit.TextID = "settings.general"
	textDevice            kit.TextID = "settings.device"
	textSudo              kit.TextID = "settings.sudo"
	textSudoHint          kit.TextID = "settings.sudo.hint"
	textSudoEvery         kit.TextID = "settings.sudo.every"
	textSudoMinutes       kit.TextID = "settings.sudo.minutes"
	textSudoQuit          kit.TextID = "settings.sudo.quit"
	textMinutes           kit.TextID = "settings.minutes"
	textMinutesHint       kit.TextID = "settings.minutes.hint"
	textMinutesWrong      kit.TextID = "settings.minutes.wrong"
	textStandard          kit.TextID = "settings.standard"
	textStandardHint      kit.TextID = "settings.standard.hint"
	textStandardOwn       kit.TextID = "settings.standard.own"
	textEditor            kit.TextID = "settings.editor"
	textEditorHint        kit.TextID = "settings.editor.hint"
	textEditorHintWindows kit.TextID = "settings.editor.hint.windows"
	textEditorWrong       kit.TextID = "settings.editor.wrong"
	textClone             kit.TextID = "settings.clone"
	textCloneHint         kit.TextID = "settings.clone.hint"
	textCloneWrong        kit.TextID = "settings.clone.wrong"
	textSuggest           kit.TextID = "settings.suggest"
	textSuggestHint       kit.TextID = "settings.suggest.hint"
	textSuggestYes        kit.TextID = "settings.suggest.yes"
	textSuggestNo         kit.TextID = "settings.suggest.no"
	textVault             kit.TextID = "settings.vault"
	textVaultHint         kit.TextID = "settings.vault.hint"
	textFile              kit.TextID = "settings.file"

	textChannel           kit.TextID = "settings.channel"
	textChannelHint       kit.TextID = "settings.channel.hint"
	textChannelStable     kit.TextID = "settings.channel.stable"
	textChannelCandidates kit.TextID = "settings.channel.candidates"
)

func texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textName: "Settings", textExplainOpen: "Opens the settings of qfiles.", textExplainSave: "Saves the settings.",
			textNothing: "Nothing has changed here.", textSaved: "Settings saved.",
			textBroken:  "qfiles uses the defaults and leaves the file alone: %s",
			textFixFile: "Correct the file. qfiles does not write it until then.",

			textConflictTitle: "File changed", textConflict: "%s changed since you opened the settings. Read it again?",
			textConflictThen: "What you entered here is dropped.", textReload: "read again",

			textGeneral: "General", textDevice: "Only this device",
			textSudo: "Keep sudo open", textSudoHint: "How long sudo stays open on a host after the password.",
			textSudo + tui.WindowsEnding: "Administrator rights, sudo", textSudoHint + tui.WindowsEnding: "How long they stay open after you have agreed.",
			textSudoEvery: "ask for every operation", textSudoMinutes: "for some minutes", textSudoQuit: "until qfiles ends",
			textMinutes: "Minutes", textMinutesHint: "1 to 1440; counts only for some minutes.", textMinutesWrong: "This is no number of minutes.",
			textStandard: "Standard editor", textStandardHint: "What a file opens in.", textStandardOwn: "editor of qfiles",
			textEditor: "External editor", textEditorHint: "A command such as nano; empty is VISUAL, EDITOR, micro, nano or vi.", textEditorWrong: "The command holds a control character.",
			textEditorHintWindows: `A program such as notepad, a path with spaces in "quotes"; empty is VISUAL, EDITOR or Notepad.`,
			textClone:             "Folder for clones", textCloneHint: "Begins with / or ~/.", textCloneWrong: "This is no full path.",
			textSuggest: "Found projects", textSuggestHint: "Whether qfiles offers once to pin a project it finds.",
			textSuggestYes: "offer to pin", textSuggestNo: "say nothing",
			textVault: "Vault (minutes)", textVaultHint: "Locks after 0 to 1440 minutes without use; 0 keeps it open until qfiles ends.",
			textFile:    "File",
			textChannel: "Update channel", textChannelStable: "stable", textChannelCandidates: "release candidates",
			textChannelHint: "This device only. Release candidates may have bugs. Stable keeps your version until a newer stable one.",
		},
		i18n.German: {
			textName: "Einstellungen", textExplainOpen: "Öffnet die Einstellungen von qfiles.", textExplainSave: "Speichert die Einstellungen.",
			textNothing: "Hier ist nichts geändert.", textSaved: "Einstellungen gespeichert.",
			textBroken:  "qfiles nutzt die Voreinstellungen und lässt die Datei unverändert: %s",
			textFixFile: "Korrigiere die Datei. Bis dahin schreibt qfiles sie nicht.",

			textConflictTitle: "Datei geändert", textConflict: "%s hat sich geändert, seit du die Einstellungen geöffnet hast. Neu lesen?",
			textConflictThen: "Deine Eingaben hier gehen verloren.", textReload: "Neu lesen",

			textGeneral: "Allgemein", textDevice: "Nur dieses Gerät",
			textSudo: "sudo offen halten", textSudoHint: "Wie lange sudo auf einem Host nach dem Passwort offen bleibt.",
			textSudo + tui.WindowsEnding: "Administratorrechte, sudo", textSudoHint + tui.WindowsEnding: "Wie lange sie offen bleiben, nachdem du zugestimmt hast.",
			textSudoEvery: "bei jeder Operation fragen", textSudoMinutes: "für einige Minuten", textSudoQuit: "bis qfiles endet",
			textMinutes: "Minuten", textMinutesHint: "1 bis 1440, zählt nur bei „für einige Minuten“.", textMinutesWrong: "Das ist keine Zahl von Minuten.",
			textStandard: "Standardeditor", textStandardHint: "Worin sich eine Datei öffnet.", textStandardOwn: "Editor von qfiles",
			textEditor: "Externer Editor", textEditorHint: "Ein Befehl wie nano, leer ist VISUAL, EDITOR, micro, nano oder vi.", textEditorWrong: "Der Befehl enthält ein Steuerzeichen.",
			textEditorHintWindows: `Ein Programm wie notepad, ein Pfad mit Leerzeichen in "Anführungszeichen", leer ist VISUAL, EDITOR oder Notepad.`,
			textClone:             "Ordner für Klone", textCloneHint: "Beginnt mit / oder ~/.", textCloneWrong: "Das ist kein vollständiger Pfad.",
			textSuggest: "Gefundene Projekte", textSuggestHint: "Ob qfiles einmal anbietet, ein gefundenes Projekt anzuheften.",
			textSuggestYes: "Anheften anbieten", textSuggestNo: "nichts sagen",
			textVault: "Tresor (Minuten)", textVaultHint: "Sperrt nach 0 bis 1440 Minuten ohne Nutzung, 0 lässt ihn offen, bis qfiles endet.",
			textFile:    "Datei",
			textChannel: "Update-Kanal", textChannelStable: "stabil", textChannelCandidates: "Vorabversionen",
			textChannelHint: "Nur für dieses Gerät. Vorabversionen können Fehler enthalten. Bei stabil bleibt deine Version bis zu einer neueren stabilen.",
		},
	}
}
