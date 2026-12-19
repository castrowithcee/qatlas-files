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

// Kind is the page with the list of hosts.
const Kind tui.Kind = "hosts"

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
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Server, Open: l.open, Page: &tui.Page{Key: "h", Command: "hosts", Aliases: []string{"ssh"}, Explain: textExplainOpen}}},
			Actions: []tui.Action{
				{Action: other, Command: "other host", Does: kit.CommandDo, Priority: 4, Run: func(tui.Tab) tea.Cmd { return l.askHost() }},
				{Action: reload, Command: "reload hosts", Does: kit.CommandDo, Priority: 5, Run: func(t tui.Tab) tea.Cmd { return s.For(t, t.(*page).load()) }},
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

// Mark leads to the page that says why there is no connection.
func (l *link) Mark(host string) (kit.StatusMark, bool) {
	if state, _ := l.conns.State(host); host == "" || state != ssh.Disconnected {
		return kit.StatusMark{}, false
	}
	return kit.StatusMark{Kind: kit.StatusWarn, Text: l.shell.Text().Lookup(textDisconnected), Action: kit.ActionID(Kind)}, true
}

func (l *link) Connected(host string) bool {
	state, _ := l.conns.State(host)
	return host == "" || state == ssh.Connected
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
		{fsys.ErrNotOnWindows, textNotOnWindows}, {ssh.ErrNoProgram, textNoProgram}, {ssh.ErrKeyChanged, textKeyChanged}, {ssh.ErrDeclined, textDeclined},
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
	return l.shell.AskText(tui.Prompt{Screen: "hosts/other", Title: textOtherTitle, Question: text.Lookup(textOtherAsk), Input: true}, func(host string) tea.Cmd {
		host = strings.TrimSpace(host)
		if ssh.CheckHost(host) != nil {
			l.shell.Notify(kit.MessageError, text.Lookup(textBadHost, host))
			return nil
		}
		return l.shell.Open(tui.Target{Host: host}, tui.InNewTab)
	})
}
