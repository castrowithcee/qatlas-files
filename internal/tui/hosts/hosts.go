// Package hosts lists the hosts of the SSH configuration, connects to them and puts the questions of ssh to the
// person.
package hosts

import (
	"context"
	"embed"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the kind of the tab with the list of hosts.
const Kind tui.Kind = "hosts"

// ActOpen opens the list of hosts.
const ActOpen kit.ActionID = "hosts"

//go:embed help
var helpFiles embed.FS

// Connections are the SSH connections; *ssh.Pool is one.
type Connections interface {
	Attach(ask ssh.Asker, changed func(host string))
	// Hosts may return names beside an error.
	Hosts() ([]string, error)
	Available() error
	Settings(ctx context.Context, host string) (ssh.Settings, error)
	State(host string) (ssh.State, error)
}

// Area returns the area for conns.
func Area(conns Connections) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		l := &link{shell: s, conns: conns}
		conns.Attach(l.ask, func(string) { s.Post(func() tea.Cmd { return nil }) })
		other := tui.Standard(kit.ActionNew, Kind)
		other.Help, other.Explain = textKeyOther, textExplainOther
		reload := tui.Standard(kit.ActionReload, Kind)
		reload.Explain = textExplainReload
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Server, Single: true, Open: l.open}},
			Actions: []tui.Action{
				{Action: kit.Action{ID: ActOpen, Level: kit.LevelLetter, DefaultKeys: []string{"H"}, Help: textName, Explain: textExplainOpen},
					Command: "hosts", Aliases: []string{"ssh"}, Does: kit.CommandGo, Priority: 3,
					Run: func(tui.Tab) tea.Cmd { return s.Open(tui.Target{Kind: Kind}, tui.InNewTab) }},
				{Action: other, Command: "other host", Does: kit.CommandDo, Button: 7, Run: func(tui.Tab) tea.Cmd { return l.askHost() }},
				{Action: reload, Command: "reload hosts", Does: kit.CommandDo, Run: func(t tui.Tab) tea.Cmd { return s.For(t, t.(*page).load()) }},
			},
			Hosts: l,
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
		}
	}
}

// link is the tui.Hosts of the frame.
type link struct {
	shell *tui.Shell
	conns Connections
}

func (l *link) Mark(host string) kit.StatusMark {
	text := l.shell.Text().Lookup
	switch state, _ := l.conns.State(host); state {
	case ssh.Connected:
		return kit.StatusMark{Kind: kit.StatusOK, Text: text(textConnected)}
	case ssh.Connecting:
		return kit.StatusMark{Kind: kit.StatusBusy, Text: text(textConnecting)}
	}
	return kit.StatusMark{Kind: kit.StatusWarn, Text: text(textDisconnected)}
}

// Explain says why there is no connection and what helps, then what ssh said.
func (l *link) Explain(err error) string {
	var e *ssh.Error
	if !errors.As(err, &e) {
		return ""
	}
	id := textFailed
	for _, c := range []struct {
		kind error
		id   kit.TextID
	}{
		{ssh.ErrNoProgram, textNoProgram}, {ssh.ErrKeyChanged, textKeyChanged}, {ssh.ErrDeclined, textDeclined},
		{ssh.ErrLogin, textLogin}, {fsys.ErrDisconnected, textLost},
	} {
		if errors.Is(err, c.kind) {
			id = c.id
			break
		}
	}
	out := l.shell.Text().Lookup(id, e.Host)
	if e.Detail != "" {
		out += "\n" + e.Detail + "\n"
	}
	return out
}

// askHost opens a host by what ssh takes, also one the configuration does not name.
func (l *link) askHost() tea.Cmd {
	text := l.shell.Text()
	return l.shell.AskText(tui.Prompt{Title: textOtherTitle, Question: text.Lookup(textOtherAsk), Input: true}, func(host string) tea.Cmd {
		host = strings.TrimSpace(host)
		if ssh.CheckHost(host) != nil {
			l.shell.Notify(kit.MessageError, text.Lookup(textBadHost, host))
			return nil
		}
		return l.shell.Open(tui.Target{Host: host}, tui.InNewTab)
	})
}
