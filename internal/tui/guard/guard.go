// Package guard warns the person before qfiles changes something in a folder of the operating system.
package guard

import (
	"context"
	"embed"
	"errors"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/guard"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

//go:embed help
var helpFiles embed.FS

const ansAlways kit.ActionID = "system.always"

// Area returns the area that answers for k.
func Area(k *guard.Keeper) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		k.Attach(func(ctx context.Context, q guard.Question) (guard.Answer, error) { return ask(ctx, s, q) })
		return tui.Area{
			Keys:  []kit.Action{{ID: ansAlways, Level: kit.LevelConfirm, DefaultKeys: []string{"w"}, Help: textAlways, Explain: textExplainAlways}},
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
		}
	}
}

func ask(ctx context.Context, s *tui.Shell, q guard.Question) (guard.Answer, error) {
	text := s.Text()
	question := text.Lookup(textAsk, fsys.Native(q.Host, q.Root))
	if q.Root == "/" {
		question = text.Lookup(textAskTop)
	}
	choice, _, err := s.AskChoice(ctx, tui.Prompt{Screen: "system", Title: textTitle, Question: question, Consequence: text.Lookup(textThen, s.HostName(q.Host)),
		Details: []string{fsys.Location{Host: q.Host, Path: q.Path}.String()}, Single: true,
		Choices: []tui.Choice{{Action: tui.ActConfirm, Label: textGoOn, Danger: true}, {Action: ansAlways, Label: textAlways}}})
	switch {
	case errors.Is(err, tui.ErrDeclined):
		return guard.No, nil
	case err != nil:
		return guard.No, err
	case choice == ansAlways:
		return guard.Always, nil
	}
	return guard.Once, nil
}

const (
	textTitle         kit.TextID = "system.title"
	textAsk           kit.TextID = "system.ask"
	textAskTop        kit.TextID = "system.ask.top"
	textThen          kit.TextID = "system.then"
	textGoOn          kit.TextID = "system.goon"
	textAlways        kit.TextID = "system.always"
	textExplainAlways kit.TextID = "system.always.explain"
)

func texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textTitle:         "System folder",
			textAsk:           "This changes something in %s, which belongs to the operating system.",
			textAskTop:        "This changes something at the top of the file system.",
			textThen:          "A mistake here can keep %s from starting or working.",
			textGoOn:          "go on",
			textAlways:        "do not warn here again",
			textExplainAlways: "Allows every change in this system folder until qfiles ends.",
		},
		i18n.German: {
			textTitle:         "Systemordner",
			textAsk:           "Das ändert etwas in %s, einem Ordner des Betriebssystems.",
			textAskTop:        "Das ändert etwas ganz oben im Dateisystem.",
			textThen:          "Ein Fehler hier kann verhindern, dass %s startet oder funktioniert.",
			textGoOn:          "Weiter",
			textAlways:        "Hier nicht mehr warnen",
			textExplainAlways: "Erlaubt jede Änderung in diesem Systemordner, bis qfiles endet.",
		},
	}
}
