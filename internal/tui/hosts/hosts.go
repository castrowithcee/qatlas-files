// Package hosts lists the hosts of the SSH configuration, connects to them and puts the questions of ssh to the
// person.
package hosts

import (
	"context"
	"embed"
	"errors"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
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

// Options are what the area needs from the program.
type Options struct {
	Connections Connections
	// Connect returns the access to a host. It runs outside the event loop and may wait for a login.
	Connect func(ctx context.Context, host string) (fsys.FS, error)
	// Releases are what can be installed on a host, and Announce says whether the list may look for a newer one by itself.
	Releases hostinstall.Source
	Announce bool
	Jobs     *jobs.Queue
	// Program returns the program at path on host for the terminal. It runs outside the event loop.
	Program func(ctx context.Context, host, path string) (tea.ExecCommand, error)
	// Exec hands the terminal to a program; nil is tea.Exec.
	Exec func(tea.ExecCommand, tea.ExecCallback) tea.Cmd
}

// Area returns the area for o.
func Area(o Options) func(*tui.Shell) tui.Area {
	if o.Exec == nil {
		o.Exec = tea.Exec
	}
	conns := o.Connections
	return func(s *tui.Shell) tui.Area {
		l := &link{shell: s, conns: conns, opts: o, known: map[string]*installed{}, busy: map[string]bool{}, sent: map[string]jobs.ID{}, newest: map[hostinstall.Platform]string{}, up: map[string]bool{}}
		conns.Attach(l.ask, func(host string) {
			s.Post(func() tea.Cmd {
				l.watch(host)
				return l.learn()
			})
		})
		other := tui.Standard(kit.ActionNew, Kind)
		other.Help, other.Explain = textKeyOther, textExplainOther
		reload := tui.Standard(kit.ActionReload, Kind)
		reload.Explain = textExplainReload
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.Server, Open: l.open, Page: &tui.Page{Key: "h", Command: "hosts", Aliases: []string{"ssh"}, Explain: textExplainOpen}}},
			Actions: append([]tui.Action{
				{Action: other, Command: "other host", Does: kit.CommandDo, Priority: 4, Run: func(tui.Tab) tea.Cmd { return l.askHost() }},
				{Action: reload, Command: "reload hosts", Does: kit.CommandDo, Priority: 5, Run: func(t tui.Tab) tea.Cmd { return s.For(t, l.reload(t.(*page))) }},
			}, l.installActions()...),
			Hosts: l,
			Texts: texts(),
			Help:  tui.HelpPages(helpFiles),
		}
	}
}

// reload reads the configuration again and looks every connected host up anew.
func (l *link) reload(p *page) tea.Cmd {
	clear(l.known)
	clear(l.newest)
	return p.load()
}

// link is the tui.Hosts of the frame.
type link struct {
	shell *tui.Shell
	conns Connections
	opts  Options
	// page is the open one, else nil.
	page *page
	// known is what each connected host has of qfiles, as far as that was looked up.
	known map[string]*installed
	// up are the hosts that were connected, to tell a lost connection from none.
	up map[string]bool
	// busy are the hosts an action works on until its question is answered.
	busy map[string]bool
	// sent are the last installations by host.
	sent map[string]jobs.ID
	// newest are the releases the list has looked up, "" where that failed.
	newest map[hostinstall.Platform]string
	// often is done once the person has read why a host asks for a password again.
	often sync.Once
}

// watch warns of a connection that ended on an error.
func (l *link) watch(host string) {
	switch state, err := l.conns.State(host); {
	case state == ssh.Connected:
		l.up[host] = true
	case state == ssh.Disconnected && l.up[host]:
		delete(l.up, host)
		if err != nil {
			l.shell.Warn(l.shell.Text().Lookup(textLost, host))
		}
	}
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
		{ssh.ErrNoProgram, textNoProgram}, {ssh.ErrOldProgram, textOldProgram}, {ssh.ErrKeyChanged, textKeyChanged}, {ssh.ErrDeclined, textDeclined},
		{ssh.ErrLogin, textLogin}, {fsys.ErrUnasked, textUnasked}, {fsys.ErrDisconnected, textLost},
	} {
		if errors.Is(err, c.kind) {
			id = c.id
			break
		}
	}
	args := []any{e.Host}
	if id == textNoProgram {
		args = nil // it is about this device
	}
	out := l.shell.Text().Lookup(id, args...)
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
