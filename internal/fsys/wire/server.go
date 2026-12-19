package wire

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Files is a way to files without its commands.
type Files interface {
	Can(c fsys.Capability) bool
	Home(ctx context.Context) (string, error)
	fsys.Reader
	fsys.Writer
}

// ErrOver means that the time the client gave the server is over.
var ErrOver = errors.New("the time is over")

const (
	// helloTime is how long the first message may take.
	helloTime = 30 * time.Second
	// endTime is how long calls may clean up at the end.
	endTime = 10 * time.Second
	// quietTime is how long no call runs before the end after the time of the server is over. Calls of one operation
	// follow each other faster.
	quietTime = 5 * time.Second
	// peerTime is how long a call counts as running after that while it waits for the client alone.
	peerTime = time.Minute
)

// Serve answers the calls on conn until the other end closes it, ctx ends or the time that the client gave is over, and
// returns which of these it was; io.EOF is the first one. What runs then ends as with its context. After its time the
// server still lets calls finish that the client makes, until none has run for quietTime: the client takes no new work
// then, and the server only makes sure that it ends even if the client does not close the connection. A call that waits for
// peerTime for the client does not count, so a client that hangs does not hold it up. With an open file or directory the
// server waits for peerTime in place of quietTime.
//
// Serve returns within endTime after any of these. What the system still holds up then is left behind: calls, files and
// conn. The caller ends the process.
func Serve(ctx context.Context, conn io.ReadWriteCloser, files Files) error {
	ctx, end := context.WithCancelCause(ctx)
	s := &server{link: link{conn: conn}, files: files, ctx: ctx, end: end,
		hello: time.AfterFunc(helloTime, func() { end(fmt.Errorf("%w: the first one is missing", ErrMessage)) }),
		calls: map[uint64]*serving{}, open: map[uint64]*handle{}}
	read := make(chan struct{})
	go func() {
		defer close(read)
		err := s.read()
		_ = conn.Close() // Nobody is there for the replies, which would only hold up the end.
		end(err)
	}()
	<-ctx.Done()
	s.hello.Stop()
	cleaned := make(chan struct{})
	go func() {
		defer close(cleaned)
		s.finish()
		_ = conn.Close()
		<-read
		s.closeAll()
	}()
	select {
	case <-cleaned:
	case <-time.After(endTime):
		go func() { _ = conn.Close() }()
	}
	return context.Cause(ctx)
}

type server struct {
	link
	files Files
	// ctx is that of every call, and end ends it with the reason.
	ctx   context.Context
	end   context.CancelCauseFunc
	hello *time.Timer

	mu    sync.Mutex
	calls map[uint64]*serving
	open  map[uint64]*handle
	last  uint64
	// quiet is when the last call has ended, or the time of the greeting.
	quiet time.Time
	// idle closes once no call runs after the end.
	idle chan struct{}
}

// read takes messages until one cannot be read. It never waits for a call, so that the client can always send.
func (s *server) read() error {
	if err := s.greet(); err != nil {
		return err
	}
	for {
		m, err := s.receive()
		if err != nil {
			return err
		}
		switch m.kind {
		case kindCall:
			err = s.begin(m)
		case kindCancel:
			if err = read(m.body, &nothing{}); err == nil {
				s.cancel(m.id)
			}
		case kindBlock:
			err = s.deliver(m)
		default:
			err = fmt.Errorf("%w: kind %d", ErrMessage, m.kind)
		}
		if err != nil {
			return err
		}
	}
}

func (s *server) greet() error {
	m, err := s.receive()
	if err != nil {
		return err
	}
	var b begin
	if err := read(m.body, &b); err != nil || m.kind != kindBegin || b.Limit < 0 {
		return fmt.Errorf("%w: no beginning", ErrMessage)
	}
	s.hello.Stop()
	if b.Limit > 0 {
		s.quiet = time.Now()
		go s.watch(s.quiet, b.Limit)
	}
	var r ready
	for c := range fsys.Capability(64) {
		// Neither is there a command, nor a way to even more rights.
		if c != fsys.CanRun && c != fsys.CanRoot && s.files.Can(c) {
			r.Can |= 1 << c
		}
	}
	return s.send(kindReady, 0, r)
}

// watch ends the server after limit, once no call has run for quietTime. It also looks at the clock, since the device may
// sleep meanwhile, and at both clocks because somebody may set one of them back.
func (s *server) watch(start time.Time, limit time.Duration) {
	for {
		left := limit - max(time.Since(start), time.Now().Round(0).Sub(start.Round(0)))
		if left <= 0 {
			if left = s.untilQuiet(); left <= 0 {
				s.end(ErrOver)
				return
			}
		}
		select {
		case <-s.ctx.Done():
			return
		case <-time.After(min(left, 10*time.Second)):
		}
	}
}

// untilQuiet is how long no call must begin from now on for quietTime to be over.
func (s *server) untilQuiet() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.calls {
		if c.waits.IsZero() || time.Since(c.waits) < peerTime {
			return quietTime
		}
	}
	quiet := quietTime
	if len(s.open) > 0 {
		quiet = peerTime // Who reads a file may write it somewhere slow.
	}
	return quiet - time.Since(s.quiet)
}

// waitsForPeer notes that c goes on only with the client.
func (c *serving) waitsForPeer() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.waits = time.Now()
}

// begin starts a call, whose number must not belong to one that still runs.
func (s *server) begin(m message) error {
	c := &serving{server: s, id: m.id, blocks: make(chan block, 1)}
	if err := read(m.body, &c.request); err != nil {
		return err
	}
	handler := handlers[c.Call]
	if handler == nil {
		return fmt.Errorf("%w: call %d", ErrMessage, c.Call)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.idle != nil {
		return nil // The end has begun.
	}
	if s.calls[m.id] != nil || len(s.calls) >= maxCalls {
		return fmt.Errorf("%w: call number %d beside %d others", ErrMessage, m.id, len(s.calls))
	}
	c.ctx, c.cancel = context.WithCancel(s.ctx)
	s.calls[m.id] = c
	go s.run(c, handler)
	return nil
}

func (s *server) run(c *serving, handler handler) {
	defer s.done(c)
	err := handler(c)
	if err == io.EOF {
		c.out.End, err = true, nil
	}
	if errors.Is(err, ErrMessage) {
		s.end(err)
		_ = s.conn.Close()
		return
	}
	c.out.Failure = failureOf(handlerOps[c.Call], c.Path, err)
	c.waitsForPeer()
	if err := s.send(kindReply, c.id, c.out); errors.Is(err, errTooLong) {
		_ = s.send(kindReply, c.id, reply{Failure: failureOf(handlerOps[c.Call], c.Path, err)})
	}
}

func (s *server) done(c *serving) {
	c.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.calls, c.id)
	s.quiet = time.Now()
	if s.idle != nil && len(s.calls) == 0 {
		close(s.idle)
	}
}

// cancel takes no notice of a call that has ended meanwhile.
func (s *server) cancel(id uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c := s.calls[id]; c != nil {
		c.cancel()
	}
}

// deliver hands a block to the call that has asked for it, unless that has ended meanwhile.
func (s *server) deliver(m message) error {
	var b block
	if err := read(m.body, &b); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.calls[m.id]
	if c == nil {
		return nil
	}
	if !c.asked || len(b.Data) > blockSize {
		return fmt.Errorf("%w: content nobody asked for", ErrMessage)
	}
	c.asked, c.waits = false, time.Time{}
	c.blocks <- b // has room, because there is one block for each question
	return nil
}

// finish waits for the calls, which have lost their context, and lets no new one begin.
func (s *server) finish() {
	s.mu.Lock()
	s.idle = make(chan struct{})
	if len(s.calls) == 0 {
		close(s.idle)
	}
	s.mu.Unlock()
	<-s.idle
}

func (s *server) closeAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, h := range s.open {
		_ = h.close()
		delete(s.open, id)
	}
}
