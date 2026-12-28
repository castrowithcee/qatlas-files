package ssh

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Pool holds the connections to all hosts. It is safe for concurrent use.
type Pool struct {
	// program is the ssh to run, looked up in the PATH where it has no slash, and helper what ssh runs to ask.
	program, helper string
	// config is the configuration of ssh, empty for that of the person.
	config string
	// ownLogins makes every session log in itself instead of sharing a connection.
	ownLogins bool
	ask       Asker
	changed   func(host string)
	// keys offers more keys, nil for none.
	keys Keys

	mu     sync.Mutex
	dir    string
	logins int
	hosts  map[string]*host
	// refusals are the logins not to try again, and asking the hosts that want an answer for each; see remember.
	refusals map[refusal]error
	asking   map[string]bool
	closed   bool
	running  sync.WaitGroup
}

type host struct {
	state State
	// err is why the connection failed or ended last.
	err   error
	login *login
	// link is nil without a connection.
	link connection
}

// connection is what holds the connection to a host.
type connection interface {
	// stop ends it and waits for that.
	stop()
	// alive turns false before gone closes, as soon as the connection takes nothing more.
	alive() bool
	// gone closes with the end of everything that belongs to it, and loss says then why it ended.
	gone() <-chan struct{}
	loss() error
}

// login is one attempt to connect that everyone who needs the host shares.
type login struct {
	cancel context.CancelCauseFunc
	done   chan struct{}
	err    error
	// waiting counts those who need the connection. Nobody joins a login that all of them left.
	waiting int
}

// NewPool returns a Pool without any connection.
func NewPool() (*Pool, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return &Pool{program: "ssh", helper: self, ownLogins: ownLogins, hosts: map[string]*host{}, refusals: map[refusal]error{}, asking: map[string]bool{}, changed: func(string) {},
		ask: func(context.Context, Question) ([]byte, error) { return nil, ErrDeclined }}, nil
}

// Attach names who answers the questions of ssh and who hears that the state of a host changed. Both run outside of
// the event loop. Without it every question is declined. It comes before the first Connect.
func (p *Pool) Attach(ask Asker, changed func(host string)) { p.ask, p.changed = ask, changed }

// State returns the state of host and why its connection failed or ended last.
func (p *Pool) State(name string) (State, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if h := p.hosts[name]; h != nil {
		return h.state, h.err
	}
	return Disconnected, nil
}

// Session is a value of its own for each connection to host, nil without one.
func (p *Pool) Session(host string) any {
	if c := p.link(host); c != nil {
		return c
	}
	return nil
}

// Connect returns once host is connected, at once where it already is. Callers that come during a login wait for the
// same one, so the person is asked once. The login ends when the last of them gives up. Where every session logs in
// itself, a call of fsys.Quiet asks nothing, and who may be asked then tries again.
func (p *Pool) Connect(ctx context.Context, name string) error {
	if err := CheckHost(name); err != nil {
		return err
	}
	for {
		l, joined, err := p.join(ctx, name)
		if l == nil {
			return err
		}
		select {
		case <-l.done:
			if joined && (fsys.IsQuiet(ctx) || !errors.Is(l.err, fsys.ErrUnasked)) {
				if l.err != nil {
					p.remember(ctx, name, false, l.err)
				}
				return l.err
			}
		case <-ctx.Done():
			if joined {
				p.leave(l, context.Cause(ctx))
			}
			return context.Cause(ctx)
		}
	}
}

// join returns the login to wait for, a new one where none runs, or nil where there is nothing to wait for. joined is
// false for a login that is being given up.
func (p *Pool) join(ctx context.Context, name string) (l *login, joined bool, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, false, &Error{Host: name, Kind: ErrClosed}
	}
	h := p.hosts[name]
	if h == nil {
		h = &host{}
		p.hosts[name] = h
	}
	switch {
	case h.state == Connected && h.link.alive():
		return nil, false, nil
	case h.login == nil:
		if h.link != nil {
			// What is left of it must not outlast the pool, which waits for its end.
			go h.link.stop()
		}
		if err := p.hopeless(ctx, name); err != nil {
			return nil, false, err
		}
		run := context.Background()
		if p.ownLogins {
			// The login outlives the call, but its questions belong to the same operation.
			run = context.WithoutCancel(ctx)
		}
		run, cancel := context.WithCancelCause(run)
		h.login = &login{cancel: cancel, done: make(chan struct{})}
		h.link, h.state, h.err = nil, Connecting, nil
		p.running.Go(func() { p.keep(run, name, h) })
	case h.login.waiting == 0:
		return h.login, false, nil
	}
	h.login.waiting++
	return h.login, true, nil
}

func (p *Pool) leave(l *login, cause error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if l.waiting--; l.waiting == 0 {
		l.cancel(cause)
	}
}

// keep logs in to a host and stays until the connection ends.
func (p *Pool) keep(ctx context.Context, name string, h *host) {
	p.changed(name)
	c, err := p.logIn(ctx, name, h.login.cancel)
	p.mu.Lock()
	l := h.login
	h.login, h.link, h.state, h.err = nil, c, Disconnected, err
	if c != nil {
		h.state = Connected
	}
	l.err = err
	closed := p.closed
	p.mu.Unlock()
	l.cancel(nil)
	close(l.done)
	p.changed(name)
	if c == nil {
		return
	}
	if closed {
		c.stop()
	}
	<-c.gone()
	p.mu.Lock()
	// Someone may have connected again in the meantime.
	last := h.link == c
	if last {
		h.link, h.state, h.err = nil, Disconnected, c.loss()
	}
	p.mu.Unlock()
	if last {
		p.changed(name)
	}
}

// logIn returns the connection once the host has accepted the login. decline ends ctx.
func (p *Pool) logIn(ctx context.Context, name string, decline func(error)) (connection, error) {
	program, err := p.lookUp(name)
	if err != nil {
		return nil, err
	}
	set, err := settings(ctx, program, name, p.configured()...)
	if err != nil {
		return nil, err
	}
	if p.ownLogins {
		d, err := p.startDirect(ctx, program, name, set)
		if err != nil {
			return nil, err
		}
		return d, nil
	}
	g, err := p.equip(ctx, program, name, set, p.ask, decline)
	if err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	defer g.close()
	m, err := startMaster(program, name, g, p.configured()...)
	if err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	if err := m.wait(ctx); err != nil {
		return nil, err
	}
	return m, nil
}

// configured names the configuration for ssh, nothing for that of the person.
func (p *Pool) configured() []string {
	if p.config == "" {
		return nil
	}
	return []string{"-F", p.config}
}

// gear is what one ssh gets for its login.
type gear struct {
	// base is a name of its own in the private folder.
	base         string
	options, env []string
	// agent says that the host may use the ssh-agent of this device.
	agent bool
	asks  *questions
	keys  *agentSocket
}

// equip prepares a login, also its questions and keys. ask is nil for an ssh that asks at its terminal. close comes once
// ssh has logged in or ended.
func (p *Pool) equip(ctx context.Context, program, name string, set Settings, ask Asker, decline func(error)) (*gear, error) {
	base, err := p.nextPath()
	if err != nil {
		return nil, err
	}
	g := &gear{base: base, env: environment("", nil)}
	if ask != nil {
		if g.asks, err = newQuestions(base, name, ask, decline); err != nil {
			return nil, err
		}
		g.env = environment(p.helper, g.asks.env)
	}
	keys, err := p.serveKeys(ctx, program, name, base, &set)
	if err != nil {
		g.close()
		return nil, err
	}
	g.options, g.agent, g.keys = set.options(), set.agent, keys
	if keys != nil {
		g.options, g.env = append(g.options, keys.options...), withAgent(g.env, keys.env)
	}
	return g, nil
}

func (g *gear) close() {
	g.keys.close()
	g.asks.close()
}

// Available returns ErrNoProgram where this device has no ssh, and ErrOldProgram where it is too old.
func (p *Pool) Available() error {
	_, err := locate(p.program)
	return err
}

// link returns the connection to a host, nil without one.
func (p *Pool) link(name string) connection {
	p.mu.Lock()
	defer p.mu.Unlock()
	if h := p.hosts[name]; h != nil {
		return h.link
	}
	return nil
}

func (p *Pool) lookUp(host string) (string, error) {
	if err := CheckHost(host); err != nil {
		return "", err
	}
	program, err := locate(p.program)
	if err != nil {
		return "", &Error{Host: host, Kind: err}
	}
	return program, nil
}

// socketRoom is what a path in the folder of the Pool needs beyond it: "/ask/<n>.sock", or "/<n>" with the ending of
// 17 characters under which ssh first makes its socket. maxSocket is the limit of macOS, the lower one.
const (
	socketRoom = 24
	maxSocket  = 103
)

// nextPath returns a new name in the private folder for sockets, made with the first one. It lies in the folder for
// temporary files and not in the runtime folder of the login, which goes away under a qfiles that stays in tmux.
func (p *Pool) nextPath() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.dir == "" {
		dir, err := os.MkdirTemp("", "qf")
		// Windows has pipes in place of sockets, whose names do not depend on the folder.
		if err == nil && len(dir)+socketRoom > maxSocket && runtime.GOOS != "windows" {
			_ = os.Remove(dir)
			dir, err = os.MkdirTemp("/tmp", "qf")
		}
		if err != nil {
			return "", err
		}
		p.dir = dir
	}
	p.logins++
	return filepath.Join(p.dir, strconv.Itoa(p.logins)), nil
}

// Close ends every connection and login and waits for them. Nothing connects afterwards.
func (p *Pool) Close() {
	p.mu.Lock()
	p.closed = true
	var links []connection
	for name, h := range p.hosts {
		if h.login != nil {
			h.login.cancel(&Error{Host: name, Kind: ErrClosed})
		}
		if h.link != nil {
			links = append(links, h.link)
		}
	}
	p.mu.Unlock()
	for _, c := range links {
		go c.stop()
	}
	p.running.Wait()
	if p.dir != "" {
		_ = os.RemoveAll(p.dir)
	}
}
