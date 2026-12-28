// Package commands opens a shell in the shown folder and runs a command on the selected entries.
package commands

import (
	"context"
	"embed"
	"errors"
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/snippets"
	"github.com/castrowithcee/qatlas-kit/snippets/snippetpick"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of the tab with the output of a command.
const Kind tui.Kind = "output"

const (
	// ActShell opens a shell in the folder of the tab.
	ActShell kit.ActionID = "shell"
	actRun   kit.ActionID = "command.run"
	actAgain kit.ActionID = "command.again"
)

// maxNamed is how many of the selected entries the prompt names.
const maxNamed = 8

//go:embed help
var helpFiles embed.FS

// Options are what the area needs from the program.
type Options struct {
	// Connect returns the access to a host. Its commands run with the rights of the user who is logged in, never with
	// those of sudo. It runs outside the event loop and may wait.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Shell returns a shell in dir on host. It runs outside the event loop and may wait for a connection.
	Shell func(ctx context.Context, host, dir string) (tea.ExecCommand, error)
	// Snippets is the collection of stored commands, nil for none. It is read each time it is shown.
	Snippets func() (*snippets.File, error)
	// Draft and Forget hold what the form of a snippet saves, see store.Store.SnippetDraft.
	Draft  func() (*snippets.File, func(), error)
	Forget func(*snippets.File) error
	// Exec hands the terminal to a program; nil is tea.Exec.
	Exec func(tea.ExecCommand, tea.ExecCallback) tea.Cmd
}

type area struct {
	Options
	shell *tui.Shell
	// next is the command the tab shows that opens next.
	next job
	// keys are the keys of the snippets that act, and keyOf has them by the name of the snippet.
	keys  []tui.Shortcut
	keyOf map[string]string
}

// job is a command with everything needed to run it again.
type job struct {
	host, dir, line string
	// title names the tab in place of the first word of the line.
	title string
	// call is what runs, made by the package command.
	call []string
}

// Area returns the area for o.
func Area(o Options) func(*tui.Shell) tui.Area {
	if o.Exec == nil {
		o.Exec = tea.Exec
	}
	return func(s *tui.Shell) tui.Area {
		a := &area{Options: o, shell: s}
		letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
			return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain}
		}
		again := kit.Action{ID: actAgain, Level: kit.LevelCtrl, DefaultKeys: []string{"ctrl+r"}, Help: textAgain, Explain: textExplainAgain, Pages: []string{string(Kind)}}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Icon: icons.Terminal, Open: a.open}},
			Actions: []tui.Action{
				{Action: letter(ActShell, "$", textShell, textExplainShell), Command: "shell", Aliases: []string{"terminal"}, Does: kit.CommandGo,
					Priority: 9, Writes: true, Ready: needsFolder, Run: a.startShell},
				{Action: letter(actRun, "!", textRun, textExplainRun), Command: "run command", Does: kit.CommandDo,
					Priority: 9, Writes: true, Ready: needsFolder, OnEntry: takesEntries, Run: a.ask},
				{Action: letter(actSnippets, "&", textSnippets, textExplainSnippets), Command: "snippets", Does: kit.CommandGo,
					Writes: true, Ready: needsFolder, OnEntry: takesEntries, Run: a.list},
				{Action: again, Command: "run again", Does: kit.CommandDo, Priority: 1, Ready: needsEnd,
					Run: func(t tui.Tab) tea.Cmd { return t.(*output).start() }},
			},
			Entries:   a.entries,
			Shortcuts: func() []tui.Shortcut { return a.keys },
			Start:     a.startKeys,
			Keys:      append(outputKeys(), cancelKey()),
			Texts:     withPicker(withKeyTexts(texts())),
			Help:      tui.Pages(tui.HelpPages(helpFiles), snippetpick.HelpPages()),
		}
	}
}

func workplace(t tui.Tab) (tui.Workplace, bool) {
	if w, ok := t.(tui.Worker); ok {
		return w.Workplace()
	}
	return tui.Workplace{}, false
}

func needsFolder(t tui.Tab) kit.TextID {
	if _, ok := workplace(t); !ok {
		return textNoFolder
	}
	return ""
}

// takesEntries reports whether a command gets the entries a context menu is about, and not only their folder.
func takesEntries(t tui.Tab, several bool) bool {
	at, _ := workplace(t)
	return len(at.Selected) > 0 && several == (len(at.Selected) > 1)
}

func needsEnd(t tui.Tab) kit.TextID {
	if t.(*output).running() {
		return textStillRuns
	}
	return ""
}

// reason is what err says for a person.
func (a *area) reason(err error) string {
	if errors.Is(err, fsys.ErrNotOnWindows) {
		return a.text(tui.TextNotOnWindows)
	}
	return err.Error()
}

func (a *area) text(id kit.TextID, args ...any) string { return a.shell.Text().Lookup(id, args...) }

// startShell hands the terminal to a shell. After it the folder is read again, since anything may have changed.
func (a *area) startShell(t tui.Tab) tea.Cmd {
	at, _ := workplace(t)
	var shell tea.ExecCommand
	var err error
	return a.shell.Background(func() { shell, err = a.Shell(context.Background(), at.Host, at.Dir) }, func() tea.Cmd {
		if err != nil {
			a.shell.Notify(kit.MessageError, a.text(textNoShell, a.reason(err)))
			return nil
		}
		return a.Exec(shell, func(err error) tea.Msg {
			return a.shell.Background(func() {}, func() tea.Cmd {
				if err != nil {
					a.shell.Notify(kit.MessageError, a.text(textNoShell, a.reason(err)))
				}
				return a.shell.For(t, t.(tui.Worker).Reload())
			})()
		})
	})
}

// ask asks for a command line.
func (a *area) ask(t tui.Tab) tea.Cmd {
	at, _ := workplace(t)
	question, names := a.text(textAskNone, fsys.Native(at.Host, at.Dir)), []string(nil)
	if n := len(at.Selected); n > 0 {
		question = a.text(textAsk, fsys.Native(at.Host, at.Dir), n)
		names = at.Selected[:min(n, maxNamed)]
		if n > maxNamed {
			names = append(append([]string(nil), names...), fmt.Sprintf("… +%d", n-maxNamed))
		}
	}
	return a.shell.AskText(tui.Prompt{Screen: "output/run", Title: textRunTitle, Question: question, Details: names, Input: true, Yes: textRunYes,
		Also:     kit.Answer{Action: kit.ActionSave, Label: textSaveSnippet},
		AlsoThen: func(line string) tea.Cmd { return a.save(line, shellOf(at)) }},
		func(line string) tea.Cmd {
			call, err := command.Typed(at.Windows, line, at.Selected)
			switch {
			case errors.Is(err, command.ErrEmpty):
				return nil
			case errors.Is(err, command.ErrTooMany):
				a.shell.Notify(kit.MessageError, a.text(textTooMany))
				return nil
			case err != nil:
				a.shell.Notify(kit.MessageError, a.text(textQuoted))
				return nil
			}
			a.next = job{host: at.Host, dir: at.Dir, line: line, call: call}
			return a.start(at)
		})
}

// start opens the tab that runs a.next in the folder at.
func (a *area) start(at tui.Workplace) tea.Cmd {
	return a.shell.Open(tui.Target{Kind: Kind, Host: at.Host, Path: at.Dir}, tui.InNewTab)
}
