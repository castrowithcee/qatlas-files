package commands

import (
	"io"
	"runtime"

	"github.com/castrowithcee/qatlas-kit/i18n"
	"github.com/castrowithcee/qatlas-kit/snippets"
	"github.com/castrowithcee/qatlas-kit/snippets/snippetpick"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Pick shows the snippets under the input line of the shell, without the interface, and returns the line as the person
// confirmed it. It takes the standard keys and colors and the language of the system, not the settings of qfiles, so
// that qsn behaves the same whichever tool of the series brings it.
func Pick(in io.Reader, out io.Writer, environ []string, all []snippets.Snippet, loadErr error, filter string) (string, bool, error) {
	// The line runs on this device.
	shell := shellOf(tui.Workplace{Windows: runtime.GOOS == "windows"})
	return pick(in, out, environ, all, loadErr, filter, shell)
}

// pick is Pick with the snippets of shell.
func pick(in io.Reader, out io.Writer, environ []string, all []snippets.Snippet, loadErr error, filter, shell string) (string, bool, error) {
	charset := kit.DetectCharsetMode(environ)
	keys, err := kit.NewKeymap(pickKeys(), charset)
	if err != nil {
		return "", false, err
	}
	text, err := kit.NewTranslator(i18n.Detect(), snippetpick.Catalog(), keys)
	if err != nil {
		return "", false, err
	}
	themes, err := kit.NewThemeSet(nil)
	if err != nil {
		return "", false, err
	}
	styles, _ := themes.Resolve(kit.ThemeTerminal, kit.DetectColorProfile(out, environ), charset, nil)
	list := tui.ListKeys()
	list.Search = ""
	return snippetpick.Shell(in, out, environ, snippetpick.ShellSpec{Styles: styles, Spec: snippetpick.Spec{
		Keys:     snippetpick.Keys{List: list, Confirm: tui.ActConfirm, Cancel: actCancel},
		Snippets: all, Err: loadErr, Filter: filter, Shell: shell,
	}}, keys, text)
}

// pickKeys are the keys of the list and of the line.
func pickKeys() []kit.Action {
	key := func(id kit.ActionID, level kit.KeyLevel, name string, help kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: level, DefaultKeys: []string{name}, Help: help}
	}
	move := func(id kit.ActionID, name string, help kit.TextID) kit.Action {
		return key(id, kit.LevelMove, name, help)
	}
	return []kit.Action{
		tui.Standard(kit.ActionBack), tui.Standard(kit.ActionForceQuit),
		move(tui.ActUp, "up", kit.TextKeyUp), move(tui.ActDown, "down", kit.TextKeyDown),
		move(tui.ActLeft, "left", kit.TextKeyLeft), move(tui.ActRight, "right", kit.TextKeyRight),
		move(tui.ActPageUp, "pgup", kit.TextKeyPageUp), move(tui.ActPageDown, "pgdown", kit.TextKeyPageDown),
		move(tui.ActFirst, "home", kit.TextKeyFirst), move(tui.ActLast, "end", kit.TextKeyLast),
		move(tui.ActEnter, "enter", kit.TextKeyEnter),
		// The picker asks for them, though no snippet asks here.
		key(tui.ActConfirm, kit.LevelConfirm, "y", kit.TextKeyYes), key(actCancel, kit.LevelConfirm, "n", kit.TextKeyNo),
	}
}
