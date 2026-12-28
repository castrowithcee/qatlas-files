// Package sudo asks the person before qfiles uses sudo, or the rights of an administrator on Windows, shows how long they
// stay open and ends them.
package sudo

import (
	"context"
	"embed"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

//go:embed help
var helpFiles embed.FS

// The actions of the area.
const (
	ActEnd    kit.ActionID = "sudo.end"
	ActEndAll kit.ActionID = "sudo.end.all"
)

// Keeper holds the rights; *sudo.Keeper is one. Attach's changed may run while End does, so End never runs on the
// event loop.
type Keeper interface {
	Attach(ask sudo.Asker, changed func())
	State(host string) sudo.State
	Open() bool
	End(host string)
	EndAll()
}

// every is how often the header counts down.
const every = 5 * time.Second

// Area returns the area for k.
func Area(k Keeper) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		a := &area{shell: s, keeper: k}
		k.Attach(a.ask, func() { s.Post(a.changed) })
		action := func(id kit.ActionID, key, command string, help, explain kit.TextID, ready func(tui.Tab) kit.TextID, run func(tui.Tab) func()) tui.Action {
			return tui.Action{
				Action:  kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain},
				Label:   func(t tui.Tab) kit.TextID { return tui.RightsText(a.admin(hostOf(t)), help) },
				Command: command, Does: kit.CommandDo, Priority: 8, Ready: ready,
				Run: func(t tui.Tab) tea.Cmd { return s.Background(run(t), func() tea.Cmd { return a.say(hostOf(t)) }) },
			}
		}
		end := "end sudo"
		if a.admin("") {
			end = "end administrator rights"
		}
		return tui.Area{
			Actions: []tui.Action{
				action(ActEnd, "z", end, textEnd, textExplainEnd, a.needsOpen, func(t tui.Tab) func() {
					host := hostOf(t)
					return func() { k.End(host) }
				}),
				action(ActEndAll, "Z", end+" on all hosts", textEndAll, textExplainEndAll, func(t tui.Tab) kit.TextID {
					if !k.Open() {
						return tui.RightsText(a.admin(hostOf(t)), textNowhere)
					}
					return ""
				}, func(tui.Tab) func() { return k.EndAll }),
			},
			Mark:  a.mark,
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
		}
	}
}

type area struct {
	shell  *tui.Shell
	keeper Keeper
	// counting says that the header is drawn again and again.
	counting bool
}

func (a *area) text(id kit.TextID, args ...any) string { return a.shell.Text().Lookup(id, args...) }

// admin reports whether the rights on host are those of an administrator on Windows.
func (a *area) admin(host string) bool { return a.keeper.State(host).Admin }

func hostOf(t tui.Tab) string {
	if t == nil {
		return ""
	}
	return t.Info().Target.Host
}

func (a *area) needsOpen(t tui.Tab) kit.TextID {
	if t == nil || !a.keeper.State(hostOf(t)).Open {
		return tui.RightsText(a.admin(hostOf(t)), textNotHere)
	}
	return ""
}

func (a *area) say(host string) tea.Cmd {
	a.shell.Notify(kit.MessageStatus, a.text(tui.RightsText(a.admin(host), textEnded)))
	return nil
}

// changed draws the header again, and goes on with that while a time runs.
func (a *area) changed() tea.Cmd {
	if a.counting || !a.keeper.Open() {
		return nil
	}
	a.counting = true
	return a.shell.Background(func() { time.Sleep(every) }, func() tea.Cmd {
		a.counting = false
		return a.changed()
	})
}

// mark says for the host of the active tab that qfiles has more rights there. The window of Windows belongs to this device,
// and what waits for it may be in another tab or in none.
func (a *area) mark() (kit.StatusMark, bool) {
	if a.keeper.State("").Waiting {
		return kit.StatusMark{Kind: kit.StatusWarn, Text: a.text(textMarkWindow), Short: []string{"Windows?"}, Rank: kit.MarkAlways}, true
	}
	t := a.shell.Active()
	if t == nil {
		return kit.StatusMark{}, false
	}
	m := kit.StatusMark{Kind: kit.StatusWarn, Short: []string{"sudo"}, Rank: kit.MarkAlways}
	s := a.keeper.State(hostOf(t))
	if s.Admin {
		m.Short = []string{"admin"}
	}
	switch text := func(id kit.TextID, args ...any) string { return a.text(tui.RightsText(s.Admin, id), args...) }; {
	case s.Open && s.Left > 0:
		m.Text, m.Action = text(textMarkLeft, minutes(s.Left)), ActEnd
	case s.Open:
		m.Text, m.Action = text(textMarkOpen), ActEnd
	case s.Ending:
		m.Text = text(textMarkEnding)
	default:
		return m, false
	}
	return m, true
}

// minutes rounds up, so that a running time never shows as 0.
func minutes(d time.Duration) int { return int((d + time.Minute - 1) / time.Minute) }

// ask is the sudo.Asker of the interface.
func (a *area) ask(ctx context.Context, q sudo.Question) ([]byte, error) {
	return a.shell.AskSecret(ctx, a.prompt(q))
}

func (a *area) prompt(q sudo.Question) tui.Prompt {
	host := a.shell.HostName(q.Host)
	length := a.text(tui.RightsText(q.Window, textForMinutes), minutes(q.Length))
	switch q.Length {
	case sudo.OneOperation:
		length = a.text(tui.RightsText(q.Window, textForOne))
	case sudo.UntilClose:
		length = a.text(tui.RightsText(q.Window, textUntilQuit))
	}
	details := []string{a.text(textDenied), q.Path}
	if q.Window {
		details[1] = fsys.Native(q.Host, q.Path)
		return tui.Prompt{Screen: "sudo/windows", Title: textTitleWindow, Question: a.text(textAskWindow, host), Consequence: a.text(textWindowThen), Details: append(details, length), Yes: textGoOn}
	}
	if !q.Password {
		return tui.Prompt{Screen: "sudo", Title: textTitle, Question: a.text(textAskUse, host), Consequence: length, Details: details, Yes: textUse}
	}
	if q.Again {
		details = append(details, a.text(textWrong))
	}
	return tui.Prompt{Screen: "sudo/password", Title: textTitle, Question: a.text(textAskPassword, host), Secret: true,
		Details: append(details, length, a.text(textNotKept))}
}
