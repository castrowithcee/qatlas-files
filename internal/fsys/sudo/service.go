package sudo

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
)

// Service reaches the files of a host with the rights of root as long as it runs.
type Service interface {
	fsys.FS
	// Close ends it and does not wait for that.
	Close() error
	// Done closes once it has ended, whoever ended it.
	Done() <-chan struct{}
}

// Opener is a Starter on a host that has another way to these rights than sudo. The person has agreed to a Question
// without a password before it opens anything.
type Opener interface {
	Starter
	// Available returns nil where Open may succeed, ErrRoot where the user has these rights already, and otherwise an
	// *Error. It does not wait.
	Available() error
	// Open starts the service, which ends after limit by itself unless that is 0. It fails with an *Error or ErrDeclined.
	Open(ctx context.Context, limit time.Duration) (Service, error)
}

// serve starts the service of the host once the person agrees, see launch for ask.
func (d *door) serve(ctx context.Context, ask func(ctx context.Context, password, again bool) ([]byte, error), length time.Duration) (Service, error) {
	if o, ok := d.start.(Opener); ok {
		if _, err := ask(ctx, false, false); err != nil {
			return nil, ErrDeclined
		}
		d.window(1)
		defer d.window(-1)
		return o.Open(ctx, max(length, 0))
	}
	l := launch{starter: d.start, ask: ask}
	stream, err := l.run(ctx)
	if err != nil {
		return nil, err
	}
	s := &served{stream: stream, done: make(chan struct{})}
	s.end = sync.OnceFunc(func() { close(s.done) })
	s.FS = sftp.New(&once{Runner: d.plain, stream: &watched{ReadWriteCloser: stream, lost: s.end}})
	return s, nil
}

// window counts by how many windows more are open.
func (d *door) window(more int) {
	d.keeper.mu.Lock()
	d.windows += more
	d.keeper.mu.Unlock()
	d.keeper.changed()
}

// served is the SFTP service of OpenSSH.
type served struct {
	*sftp.FS
	stream io.Closer
	end    func()
	done   chan struct{}
}

func (s *served) Close() error          { defer s.end(); return s.stream.Close() }
func (s *served) Done() <-chan struct{} { return s.done }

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
