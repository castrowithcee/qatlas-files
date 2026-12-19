package ssh

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

// Pool holds the connections to all hosts. It is safe for concurrent use.
type Pool struct {
	// program is the ssh to run, looked up in the PATH where it has no slash, and helper what ssh runs to ask.
	program, helper string
	ask             Asker
	changed         func(host string)
	// keys offers more keys, nil for none.
	keys Keys

	mu      sync.Mutex
	dir     string
	logins  int
	hosts   map[string]*host
	closed  bool
	running sync.WaitGroup
}

type host struct {
	state State
	// err is why the connection failed or ended last.
	err    error
	login  *login
	master *master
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
	return &Pool{program: "ssh", helper: self, hosts: map[string]*host{}, changed: func(string) {},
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
	if m := p.master(host); m != nil {
		return m
	}
	return nil
}

// Connect returns once host is connected, at once where it already is. Callers that come during a login wait for the
// same one, so the person is asked once. The login ends when the last of them gives up.
func (p *Pool) Connect(ctx context.Context, name string) error {
	if err := CheckHost(name); err != nil {
		return err
	}
	for {
		l, joined, err := p.join(name)
		if l == nil {
			return err
		}
		select {
		case <-l.done:
			if joined {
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
func (p *Pool) join(name string) (l *login, joined bool, err error) {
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
	case h.state == Connected:
		return nil, false, nil
	case h.login == nil:
		ctx, cancel := context.WithCancelCause(context.Background())
		h.login = &login{cancel: cancel, done: make(chan struct{})}
		h.state, h.err = Connecting, nil
		p.running.Go(func() { p.keep(ctx, name, h) })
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
	m, err := p.logIn(ctx, name, h.login.cancel)
	p.mu.Lock()
	l := h.login
	h.login, h.master, h.state, h.err = nil, m, Disconnected, err
	if m != nil {
		h.state = Connected
	}
	l.err = err
	closed := p.closed
	p.mu.Unlock()
	l.cancel(nil)
	close(l.done)
	p.changed(name)
	if m == nil {
		return
	}
	if closed {
		m.stop()
	}
	<-m.ended
	p.mu.Lock()
	h.master, h.state, h.err = nil, Disconnected, m.loss()
	p.mu.Unlock()
	p.changed(name)
}

// logIn returns the running ssh once the host has accepted the login. decline ends ctx.
func (p *Pool) logIn(ctx context.Context, name string, decline func(error)) (*master, error) {
	program, err := p.lookUp(name)
	if err != nil {
		return nil, err
	}
	set, err := settings(ctx, program, name)
	if err != nil {
		return nil, err
	}
	base, err := p.nextPath()
	if err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	asks, err := newQuestions(base, name, p.ask, decline)
	if err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	defer asks.close()
	keys, err := p.serveKeys(ctx, program, name, base, &set)
	if err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	defer keys.close()
	m, err := startMaster(program, name, base, set, keys, environment(p.helper, asks.env))
	if err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	look := time.NewTicker(20 * time.Millisecond)
	defer look.Stop()
	for {
		select {
		case <-ctx.Done():
			m.stop()
			return nil, context.Cause(ctx)
		case <-m.ended:
			return nil, m.failure()
		case <-look.C:
			if m.up() {
				return m, nil
			}
		}
	}
}

// Available returns ErrNoProgram where this device has no ssh, and fsys.ErrNotOnWindows there.
func (p *Pool) Available() error {
	if notYet != nil {
		return notYet
	}
	if _, err := exec.LookPath(p.program); err != nil {
		return ErrNoProgram
	}
	return nil
}

// master returns the ssh that holds the connection to a host, nil without one.
func (p *Pool) master(name string) *master {
	p.mu.Lock()
	defer p.mu.Unlock()
	if h := p.hosts[name]; h != nil {
		return h.master
	}
	return nil
}

func (p *Pool) lookUp(host string) (string, error) {
	if err := CheckHost(host); err != nil {
		return "", err
	}
	if notYet != nil {
		return "", &Error{Host: host, Kind: notYet}
	}
	program, err := exec.LookPath(p.program)
	if err != nil {
		return "", &Error{Host: host, Kind: ErrNoProgram}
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
		if err == nil && len(dir)+socketRoom > maxSocket {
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
	var masters []*master
	for name, h := range p.hosts {
		if h.login != nil {
			h.login.cancel(&Error{Host: name, Kind: ErrClosed})
		}
		if h.master != nil {
			masters = append(masters, h.master)
		}
	}
	p.mu.Unlock()
	for _, m := range masters {
		go m.stop()
	}
	p.running.Wait()
	if p.dir != "" {
		_ = os.RemoveAll(p.dir)
	}
}
