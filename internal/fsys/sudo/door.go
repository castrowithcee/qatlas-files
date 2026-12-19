package sudo

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
)

// door gives the rights on one host. The lock of the Keeper covers it.
type door struct {
	keeper *Keeper
	host   string
	start  Starter
	plain  fsys.Runner

	// open takes new calls, nil where the next one has to ask.
	open *session
	// live are all running services. One that is not open ends with its last use.
	live map[*session]bool
	// starting is the question everyone waits for who needs the rights now. With OneOperation the others ask after it.
	starting *start
	// operations are those that have asked, nil for those that got nothing.
	operations map[*fsys.Operation]*session
	// root says that the user is root.
	root bool
}

// session is one running service.
type session struct {
	files  *sftp.FS
	stream io.Closer
	// until is when it ends, zero for the end of the Keeper.
	until time.Time
	timer *time.Timer
	// uses counts calls, open files and operations.
	uses   int
	ending bool
}

type start struct {
	// op is the operation that asks, nil for a single call.
	op     *fsys.Operation
	length time.Duration
	cancel context.CancelFunc
	done   chan struct{}
	// waiting counts who needs the answer. Each of them has a use of session once done closes.
	waiting int
	session *session
	err     error
}

// serves reports whether the answer also counts for op.
func (a *start) serves(op *fsys.Operation) bool {
	return a.length != OneOperation || op != nil && op == a.op
}

// enter returns a service with one use, which the caller gives back with leave. It may ask the person first.
func (d *door) enter(ctx context.Context, name string) (*session, error) {
	op := fsys.OperationOf(ctx)
	d.keeper.mu.Lock()
	if s, asked := d.operations[op]; asked && op != nil {
		switch {
		case s == nil:
			d.keeper.mu.Unlock()
			return nil, ErrDeclined
		case d.live[s]:
			s.uses++
			d.keeper.mu.Unlock()
			return s, nil
		}
	}
	if s := d.current(); s != nil {
		s.uses++
		d.remember(op, s)
		d.keeper.mu.Unlock()
		return s, nil
	}
	if err := d.refusal(ctx); err != nil {
		d.keeper.mu.Unlock()
		return nil, err
	}
	a := d.starting
	if a != nil && !a.serves(op) {
		d.keeper.mu.Unlock()
		select {
		case <-a.done:
			return d.enter(ctx, name)
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		}
	}
	if a == nil {
		a = &start{op: op, length: d.keeper.length(), done: make(chan struct{})}
		var run context.Context
		run, a.cancel = context.WithCancel(context.Background())
		d.starting = a
		go d.begin(run, a, name)
	}
	a.waiting++
	d.keeper.mu.Unlock()

	select {
	case <-a.done:
	case <-ctx.Done():
		d.giveUp(a)
		return nil, context.Cause(ctx)
	}
	d.keeper.mu.Lock()
	defer d.keeper.mu.Unlock()
	d.remember(op, a.session)
	return a.session, a.err
}

func (d *door) isRoot() bool {
	d.keeper.mu.Lock()
	defer d.keeper.mu.Unlock()
	return d.root
}

func (d *door) refusal(ctx context.Context) error {
	switch {
	case d.keeper.closed:
		return ErrDeclined
	case d.root:
		return errRoot
	case fsys.IsQuiet(ctx):
		return errQuiet
	}
	return nil
}

// giveUp is for a caller whose context ended while it waited.
func (d *door) giveUp(a *start) {
	d.keeper.mu.Lock()
	defer d.keeper.mu.Unlock()
	select {
	case <-a.done:
		if a.session != nil {
			d.release(a.session)
		}
		return
	default:
	}
	if a.waiting--; a.waiting == 0 {
		a.cancel()
		// Who comes now gets a question of its own.
		if d.starting == a {
			d.starting = nil
		}
	}
}

// remember keeps the answer for the rest of op, where s is nil for none.
func (d *door) remember(op *fsys.Operation, s *session) {
	if op == nil {
		return
	}
	old, known := d.operations[op]
	if known && old == s {
		return
	}
	d.operations[op] = s
	if s != nil {
		s.uses++
	}
	if known {
		return // the service of before has ended
	}
	op.After(func() {
		d.keeper.mu.Lock()
		s := d.operations[op]
		delete(d.operations, op)
		if s != nil {
			d.release(s)
		}
		d.keeper.mu.Unlock()
		d.keeper.changed()
	})
}

// begin asks, starts the service and tells everyone who waits.
func (d *door) begin(ctx context.Context, a *start, name string) {
	defer a.cancel()
	length := a.length
	l := launch{starter: d.start, ask: func(ctx context.Context, password, again bool) ([]byte, error) {
		return d.keeper.ask(ctx, Question{Host: d.host, Path: name, Password: password, Again: again, Length: length})
	}}
	stream, err := l.run(ctx)
	d.keeper.mu.Lock()
	if err == nil && (d.keeper.closed || a.waiting == 0) {
		_ = stream.Close()
		err = ErrDeclined
	}
	if err == nil {
		a.session = d.add(stream, length)
		a.session.uses = a.waiting
	}
	a.err, d.root = err, d.root || errors.Is(err, errRoot)
	if d.starting == a {
		d.starting = nil
	}
	close(a.done)
	d.keeper.mu.Unlock()
	d.keeper.changed()
}

// add takes a service that has just started.
func (d *door) add(stream io.ReadWriteCloser, length time.Duration) *session {
	s := &session{stream: stream}
	s.files = sftp.New(&once{Runner: d.plain, stream: &watched{ReadWriteCloser: stream, lost: func() {
		d.keeper.mu.Lock()
		d.drop(s)
		d.keeper.mu.Unlock()
		d.keeper.changed()
	}}})
	d.live[s] = true
	switch {
	case length == OneOperation:
		s.ending = true
		return s
	case length > 0:
		// Without the monotonic clock, time in which the device sleeps counts as well.
		s.until = time.Now().Add(length).Round(0)
		s.timer = time.AfterFunc(length, func() {
			d.keeper.mu.Lock()
			d.expire(s)
			d.keeper.mu.Unlock()
			d.keeper.changed()
		})
	}
	d.open = s
	return s
}

// current is the open service, unless its time is over.
func (d *door) current() *session {
	if s := d.open; s != nil && !s.until.IsZero() && !time.Now().Before(s.until) {
		d.expire(s)
	}
	return d.open
}

// expire lets nobody else use s, which may be nil.
func (d *door) expire(s *session) {
	if s == nil {
		return
	}
	if d.open == s {
		d.open = nil
	}
	if s.ending = true; s.uses == 0 {
		d.drop(s)
	}
}

func (d *door) release(s *session) {
	if s.uses--; s.uses == 0 && s.ending {
		d.drop(s)
	}
}

// leave gives back one use.
func (d *door) leave(s *session) {
	d.keeper.mu.Lock()
	d.release(s)
	d.keeper.mu.Unlock()
	d.keeper.changed()
}

// leaving returns a leave that counts once.
func (d *door) leaving(s *session) func() { return sync.OnceFunc(func() { d.leave(s) }) }

// drop ends s now.
func (d *door) drop(s *session) {
	if !d.live[s] {
		return
	}
	delete(d.live, s)
	if d.open == s {
		d.open = nil
	}
	if s.timer != nil {
		s.timer.Stop()
	}
	_ = s.stream.Close()
}

// once hands the running service to sftp.FS, which cannot start another one.
type once struct {
	fsys.Runner
	stream io.ReadWriteCloser
}

func (o *once) Serve(context.Context) (io.ReadWriteCloser, error) {
	s := o.stream
	if o.stream = nil; s == nil {
		return nil, io.EOF
	}
	return s, nil
}

// watched tells when the service has ended by itself.
type watched struct {
	io.ReadWriteCloser
	lost func()
}

func (w *watched) Read(p []byte) (int, error) {
	n, err := w.ReadWriteCloser.Read(p)
	if err != nil {
		w.lost()
	}
	return n, err
}
