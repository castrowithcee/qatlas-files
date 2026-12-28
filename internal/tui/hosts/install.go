package hosts

import (
	"context"
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/ssh"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	actInstall kit.ActionID = "hosts.install"
	actStart   kit.ActionID = "hosts.start"
	actRemove  kit.ActionID = "hosts.remove"
)

// installed is what a host has. ready is false while that is looked up, and after a failure.
type installed struct {
	found hostinstall.Found
	ready bool
}

func (l *link) installActions() []tui.Action {
	action := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		a := kit.Action{ID: id, Help: help, Explain: explain, Pages: []string{string(Kind)}}
		if key != "" {
			a.Level, a.DefaultKeys = kit.LevelLetter, []string{key}
		}
		return a
	}
	return []tui.Action{
		{Action: action(actInstall, "I", textInstall, textExplainInstall), Command: "install qfiles", Aliases: []string{"update host"}, Does: kit.CommandDo,
			Priority: 3, Ready: l.needsRelease, OnEntry: tui.OneEntry, Run: func(t tui.Tab) tea.Cmd { return l.install(t.(*page).marked()) }},
		{Action: action(actStart, "s", textStart, textExplainStart), Command: "start qfiles", Does: kit.CommandGo,
			Priority: 3, Ready: l.needsHost, OnEntry: tui.OneEntry, Run: func(t tui.Tab) tea.Cmd { return l.start(t.(*page).marked()) }},
		{Action: action(actRemove, "", textRemove, textExplainRemove), Command: "remove qfiles", Aliases: []string{"uninstall"}, Does: kit.CommandDo,
			Ready: l.needsHost, OnEntry: tui.OneEntry, Run: func(t tui.Tab) tea.Cmd { return l.remove(t.(*page).marked()) }},
	}
}

// marked is the host the list is on, or "".
func (p *page) marked() string {
	if p.broken != nil {
		return ""
	}
	id, _ := p.list.Selected()
	return string(id)
}

func (l *link) needsHost(t tui.Tab) kit.TextID {
	switch host := t.(*page).marked(); {
	case host == "":
		return textNoMarked
	case l.busy[host] || l.installing(host):
		return textBusy
	}
	return ""
}

// installing reports whether the job for host still has to end, also one that was started again.
func (l *link) installing(host string) bool {
	return slices.ContainsFunc(l.opts.Jobs.List(), func(j jobs.Status) bool { return j.ID == l.sent[host] && j.Active() })
}

func (l *link) needsRelease(t tui.Tab) kit.TextID {
	if l.opts.Releases.Ready() != nil {
		return textDevelopment
	}
	return l.needsHost(t)
}

func (l *link) text(id kit.TextID, args ...any) string { return l.shell.Text().Lookup(id, args...) }

// version is the cell of the list for host.
func (l *link) version(host string, state ssh.State) string {
	k := l.known[host]
	if state != ssh.Connected || k == nil || !k.ready {
		return ""
	}
	switch newest := l.newest[k.found.System]; {
	case k.found.Program == "":
		return l.text(textNone)
	case !k.found.Installed():
		return l.text(textOther)
	case newest != "" && hostinstall.Newer(k.found.Version, newest):
		return l.text(textIsOut, k.found.Version, newest)
	}
	return k.found.Version
}

// learn looks up what the connected hosts of the list have. It is for the event loop.
func (l *link) learn() tea.Cmd {
	if l.page == nil {
		return nil
	}
	var cmds []tea.Cmd
	for _, host := range l.page.names {
		state, _ := l.conns.State(host)
		switch {
		case state != ssh.Connected:
			delete(l.known, host)
		case l.known[host] == nil:
			cmds = append(cmds, l.look(host))
		}
	}
	return tea.Batch(cmds...)
}

func (l *link) look(host string) tea.Cmd {
	k := &installed{}
	l.known[host] = k
	var err error
	return l.shell.Background(func() {
		var files fsys.FS
		ctx := fsys.Quiet(context.Background())
		if files, err = l.opts.Connect(ctx, host); err == nil {
			k.found, err = hostinstall.Find(ctx, files)
		}
	}, func() tea.Cmd {
		k.ready = err == nil
		if _, asked := l.newest[k.found.System]; !k.ready || asked || !k.found.Installed() || !l.opts.Announce {
			return nil
		}
		return l.lookNewest(k.found.System)
	})
}

// lookNewest asks for the newest release once. Where that fails, the list just does not speak of it.
func (l *link) lookNewest(system hostinstall.Platform) tea.Cmd {
	l.newest[system] = ""
	var latest string
	return l.shell.Background(func() { latest, _ = l.opts.Releases.Latest(context.Background(), system) }, func() tea.Cmd {
		l.newest[system] = latest
		return nil
	})
}

// inspect finds out what host has, connecting where needed, and goes on with then. Until then ends, host is busy.
func (l *link) inspect(host string, more func(hostinstall.Found) error, then func(hostinstall.Found) tea.Cmd) tea.Cmd {
	l.busy[host] = true
	l.shell.Notify(kit.MessageStatus, l.text(textLooks, host))
	var found hostinstall.Found
	var err error
	return l.shell.Background(func() {
		var files fsys.FS
		if files, err = l.opts.Connect(context.Background(), host); err != nil {
			return
		}
		if found, err = hostinstall.Find(context.Background(), files); err == nil && more != nil {
			err = more(found)
		}
	}, func() tea.Cmd {
		delete(l.busy, host)
		if found.Home != "" {
			l.known[host] = &installed{found: found, ready: true}
		}
		if err != nil {
			l.shell.Notify(kit.MessageError, l.reason(host, err))
			return nil
		}
		return then(found)
	})
}

// reason says why nothing happened on host.
func (l *link) reason(host string, err error) string {
	var refused *hostinstall.RefusedError
	if errors.As(err, &refused) {
		id := map[error]kit.TextID{hostinstall.ErrForeign: textForeign, hostinstall.ErrPackaged: textPackaged, hostinstall.ErrSystem: textSystem}[refused.Kind]
		return l.text(id, refused.What, host)
	}
	if errors.Is(err, hostinstall.ErrNoRelease) {
		return l.text(textNoRelease)
	}
	return fileinfo.Reason(l.shell.Text(), l, err)
}

// decide asks p, which comes up after some work and so takes no key meant for something else, and then goes on after a yes.
func (l *link) decide(host string, p tui.Prompt, then func() tea.Cmd) tea.Cmd {
	l.busy[host] = true
	var err error
	return l.shell.Background(func() { _, err = l.shell.Ask(context.Background(), p) }, func() tea.Cmd {
		delete(l.busy, host)
		if err != nil {
			return nil
		}
		return then()
	})
}

func (l *link) install(host string) tea.Cmd {
	var latest string
	newest := func(found hostinstall.Found) (err error) {
		if err = found.Refusal(); err == nil {
			latest, err = l.opts.Releases.Latest(context.Background(), found.System)
		}
		return err
	}
	return l.inspect(host, newest, func(found hostinstall.Found) tea.Cmd {
		l.newest[found.System] = latest
		if found.Installed() && !hostinstall.Newer(found.Version, latest) {
			l.shell.Notify(kit.MessageResult, l.text(textUpToDate, found.Version, host))
			return nil
		}
		p := tui.Prompt{Screen: "hosts/install", Title: textInstallTitle, Question: l.text(textInstallAsk, latest, host), Consequence: l.text(textInstallThen), Yes: textInstall,
			Details: []string{l.text(textPlace, found.Place()), l.text(textVersions, l.text(textNone), latest)}}
		if found.Installed() {
			p.Question, p.Yes = l.text(textUpdateAsk, host, found.Version, latest), textUpdate
			p.Details[1] = l.text(textVersions, found.Version, latest)
		}
		return l.decide(host, p, func() tea.Cmd { l.send(host, found, latest); return nil })
	})
}

// send starts the job that installs version on host.
func (l *link) send(host string, found hostinstall.Found, version string) {
	var line string
	l.sent[host] = l.opts.Jobs.Add(jobs.Spec{
		Title: func() string { return l.text(textInstallJob, version, host) },
		Hosts: []string{host},
		Run: func(ctx context.Context, p *jobs.Progress) error {
			files, err := l.opts.Connect(ctx, host)
			if err == nil {
				err = l.opts.Releases.Install(ctx, files, found, version, p)
			}
			if errors.Is(err, fsys.ErrDeclined) {
				return errors.Join(jobs.ErrStopped, err)
			}
			if err == nil {
				// Without an answer there is nothing to say about the PATH.
				line, _ = hostinstall.PathLine(ctx, files, found.Home, found.Place())
			}
			return err
		},
		Ended: func(end jobs.Status) {
			l.shell.Post(func() tea.Cmd { return l.again(host) })
			if end.State == jobs.Done && line != "" {
				go l.tellPath(host, found.Place(), line)
			}
		},
	})
}

// again looks host up anew.
func (l *link) again(host string) tea.Cmd {
	delete(l.known, host)
	return l.learn()
}

// tellPath shows the line that lets the shell of host find the program. It runs outside the event loop.
func (l *link) tellPath(host, place, line string) {
	_, _ = l.shell.Ask(context.Background(), tui.Prompt{Screen: "hosts/path", Title: textInstallTitle, Question: l.text(textPath, place, host), Notice: true,
		Details: []string{line, l.text(textPathThen)}})
}

// start runs qfiles of host at the terminal. Its end leads back here.
func (l *link) start(host string) tea.Cmd {
	return l.inspect(host, nil, func(found hostinstall.Found) tea.Cmd {
		if !found.Installed() {
			l.shell.Notify(kit.MessageWarning, l.text(textNotInstalled, host))
			return nil
		}
		l.shell.Notify(kit.MessageStatus, l.text(textStarts, host))
		var program tea.ExecCommand
		var err error
		failed := func() bool {
			if err != nil {
				l.shell.Notify(kit.MessageError, l.reason(host, err))
			}
			return err != nil
		}
		return l.shell.Background(func() { program, err = l.opts.Program(context.Background(), host, found.Program) }, func() tea.Cmd {
			if failed() {
				return nil
			}
			return l.opts.Exec(program, func(ended error) tea.Msg {
				err = ended
				return l.shell.Background(func() {}, func() tea.Cmd { failed(); return l.again(host) })()
			})
		})
	})
}

func (l *link) remove(host string) tea.Cmd {
	return l.inspect(host, nil, func(found hostinstall.Found) tea.Cmd {
		if found.Program == "" {
			l.shell.Notify(kit.MessageWarning, l.text(textNotInstalled, host))
			return nil
		}
		if err := found.Foreign(); err != nil {
			l.shell.Notify(kit.MessageError, l.reason(host, err))
			return nil
		}
		p := tui.Prompt{Screen: "hosts/remove", Title: textRemoveTitle, Question: l.text(textRemoveAsk, found.Version, host), Consequence: l.text(textRemoveThen, hostinstall.Kept),
			Details: []string{l.text(textPlace, found.Place())}, Yes: textRemoveYes, Danger: true}
		return l.decide(host, p, func() tea.Cmd { return l.takeAway(host, found) })
	})
}

func (l *link) takeAway(host string, found hostinstall.Found) tea.Cmd {
	l.busy[host] = true
	var err error
	return l.shell.Background(func() {
		var files fsys.FS
		if files, err = l.opts.Connect(context.Background(), host); err == nil {
			err = hostinstall.Remove(context.Background(), files, found)
		}
	}, func() tea.Cmd {
		delete(l.busy, host)
		switch {
		case errors.Is(err, fsys.ErrDeclined):
		case err != nil:
			l.shell.Notify(kit.MessageError, l.reason(host, err))
		default:
			l.shell.Notify(kit.MessageResult, l.text(textRemoved, host, hostinstall.Kept))
		}
		return l.again(host)
	})
}
