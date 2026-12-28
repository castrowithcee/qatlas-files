package wire

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Client is the way to the files of the server at the other end. It is safe for concurrent use. Once the connection has
// ended, every call is ErrDisconnected.
type Client struct {
	link
	can  uint64
	done chan struct{}

	mu sync.Mutex
	// calls have a channel for the messages of each running call. It is nil after the end.
	calls map[uint64]chan message
	last  uint64
	open  int
}

var _ fsys.FS = (*Client)(nil)

// New greets the server on conn, which closes with the Client or where that fails. The server ends by itself after limit,
// unless that is 0, but lets calls finish that run then. ctx is for the greeting alone.
func New(ctx context.Context, conn io.ReadWriteCloser, limit time.Duration) (*Client, error) {
	c := &Client{link: link{conn: conn}, done: make(chan struct{}), calls: map[uint64]chan message{}}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	err := c.greet(limit)
	if !stop() {
		err = context.Cause(ctx)
	}
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	go c.read()
	return c, nil
}

func (c *Client) greet(limit time.Duration) error {
	if err := c.send(kindBegin, 0, begin{Limit: limit}); err != nil {
		return err
	}
	m, err := c.receive()
	if err != nil {
		return err
	}
	var r ready
	if err := read(m.body, &r); err != nil || m.kind != kindReady {
		return fmt.Errorf("%w: no greeting", ErrMessage)
	}
	c.can = r.Can
	return nil
}

// Close ends the connection, which ends the server as well. Calls that run fail at once.
func (c *Client) Close() error { return c.conn.Close() }

// Done closes once the connection has ended, whoever ended it.
func (c *Client) Done() <-chan struct{} { return c.done }

// read hands every message to its call. It never waits for one.
func (c *Client) read() {
	for {
		m, err := c.receive()
		if err != nil || !c.deliver(m) {
			break
		}
	}
	_ = c.conn.Close()
	close(c.done) // before any call fails, so that who sees one fail finds it closed
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, in := range c.calls {
		close(in)
	}
	c.calls = nil
}

func (c *Client) deliver(m message) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	in := c.calls[m.id]
	if in == nil || m.kind != kindWant && m.kind != kindReply {
		return false
	}
	if m.kind == kindReply {
		delete(c.calls, m.id) // It is the last message.
	}
	select {
	case in <- m:
		return true
	default:
		return false
	}
}

var (
	errLost     = errors.New("no connection")
	errTooBusy  = errors.New("too many calls at once")
	errProtocol = errors.New("the answer makes no sense")
)

func (c *Client) enter() (uint64, chan message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.calls == nil:
		return 0, nil, errLost
	case len(c.calls) >= maxCalls:
		return 0, nil, errTooBusy
	}
	c.last++
	// The server asks for one block at a time, and its reply may follow a question that a cancelled call leaves open.
	in := make(chan message, 2)
	c.calls[c.last] = in
	return c.last, in, nil
}

func (c *Client) leave(id uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.calls, id)
}

// do runs a call without content.
func (c *Client) do(ctx context.Context, op fsys.Op, r request) (reply, error) {
	return c.give(ctx, op, r, nil)
}

// give runs a call. content returns what the server wants of the content, an error of which is the one for the caller.
func (c *Client) give(ctx context.Context, op fsys.Op, r request, content func(want) (block, error)) (reply, error) {
	if err := ctx.Err(); err != nil {
		return reply{}, &fsys.Error{Op: op, Path: r.Path, Err: err}
	}
	id, in, err := c.enter()
	if err == nil {
		defer c.leave(id)
		err = c.send(kindCall, id, r)
	}
	switch {
	case errors.Is(err, errTooLong):
		return reply{}, &fsys.Error{Op: op, Path: r.Path, Kind: fsys.ErrInvalid, Err: err}
	case errors.Is(err, errTooBusy):
		return reply{}, &fsys.Error{Op: op, Path: r.Path, Err: err}
	case err != nil:
		return reply{}, &fsys.Error{Op: op, Path: r.Path, Kind: fsys.ErrDisconnected}
	}
	w := &waiting{Client: c, id: id, content: content}
	out, err := w.reply(ctx, in)
	if err != nil {
		if !errors.Is(err, errLost) {
			_ = c.conn.Close() // Nothing the server says counts any more.
		}
		// Only Replace asks for content while a file may hold a part of it.
		return reply{}, &fsys.Error{Op: op, Path: r.Path, Kind: fsys.ErrDisconnected, Incomplete: r.Call == callReplace && w.given}
	}
	return out, out.Failure.err(ctx, w.failed)
}

// waiting is a call that waits for its reply.
type waiting struct {
	*Client
	id      uint64
	content func(want) (block, error)
	// given says that the server has got content, and failed why it did not get more.
	given  bool
	failed error
	// cancelled says that the server knows about the end of the context.
	cancelled bool
}

// reply is the answer of the server, also where ctx ends: what the call has changed is sure only then.
func (w *waiting) reply(ctx context.Context, in <-chan message) (reply, error) {
	done := ctx.Done()
	for {
		select {
		case <-done:
			done = nil
			w.cancel()
		case m, ok := <-in:
			if !ok {
				return reply{}, errLost
			}
			if m.kind == kindReply {
				var r reply
				return r, read(m.body, &r)
			}
			if err := w.answer(ctx, m); err != nil {
				return reply{}, err
			}
		}
	}
}

// cancel and answer leave it to the next message to say that the connection is lost.
func (w *waiting) cancel() {
	if !w.cancelled {
		w.cancelled = true
		_ = w.send(kindCancel, w.id, nothing{})
	}
}

func (w *waiting) answer(ctx context.Context, m message) error {
	var q want
	if err := read(m.body, &q); err != nil {
		return err
	}
	if w.content == nil || w.failed != nil || q.Size <= 0 || q.Size > blockSize || q.Offset < 0 {
		return errProtocol
	}
	var b block
	var err error
	if !w.cancelled {
		b, err = w.content(q)
	}
	if ctx.Err() != nil {
		// What the content said meanwhile does not count, least of all that it has ended.
		w.cancel()
		return nil
	}
	if err != nil {
		w.failed, b = err, block{Failed: true}
	}
	w.given = true
	_ = w.send(kindBlock, w.id, b)
	return nil
}

func (c *Client) Can(k fsys.Capability) bool { return k > 0 && k < 64 && c.can&(1<<k) != 0 }

func (c *Client) Home(ctx context.Context) (string, error) {
	r, err := c.do(ctx, fsys.OpHome, request{Call: callHome})
	return r.Text, err
}

// Run is never available, see the package.
func (c *Client) Run(ctx context.Context, cmd fsys.Command) (int, error) {
	e := &fsys.Error{Op: fsys.OpRun}
	if len(cmd.Args) > 0 {
		e.Path = cmd.Args[0]
	}
	if e.Err = ctx.Err(); e.Err == nil {
		e.Kind = fsys.ErrUnsupported
	}
	return 0, e
}

func (c *Client) Stat(ctx context.Context, path string) (fsys.Info, error) {
	r, err := c.do(ctx, fsys.OpStat, request{Call: callStat, Path: path})
	return r.Info, err
}

func (c *Client) Lstat(ctx context.Context, path string) (fsys.Info, error) {
	r, err := c.do(ctx, fsys.OpLstat, request{Call: callLstat, Path: path})
	return r.Info, err
}

func (c *Client) ReadLink(ctx context.Context, path string) (string, error) {
	r, err := c.do(ctx, fsys.OpReadLink, request{Call: callReadLink, Path: path})
	return r.Text, err
}

func (c *Client) Space(ctx context.Context, path string) (fsys.Space, error) {
	r, err := c.do(ctx, fsys.OpSpace, request{Call: callSpace, Path: path})
	return r.Space, err
}

func (c *Client) Security(ctx context.Context, path string) (fsys.Security, error) {
	r, err := c.do(ctx, fsys.OpSecurity, request{Call: callSecurity, Path: path})
	return r.Security, err
}

func (c *Client) Identity(ctx context.Context) (fsys.Identity, error) {
	r, err := c.do(ctx, fsys.OpIdentity, request{Call: callIdentity})
	return r.Identity, err
}

func (c *Client) Accounts(ctx context.Context, asked []string) ([]fsys.Account, error) {
	r, err := c.do(ctx, fsys.OpAccounts, request{Call: callAccounts, Asked: asked})
	return r.Accounts, err
}

func (c *Client) Create(ctx context.Context, path string, perm fs.FileMode, content io.Reader) error {
	var failed error
	buf := make([]byte, blockSize)
	_, err := c.give(ctx, fsys.OpCreate, request{Call: callCreate, Path: path, Mode: perm}, func(q want) (block, error) {
		n, err := content.Read(buf[:q.Size])
		if err == io.EOF {
			return block{Data: buf[:n], End: true}, nil
		}
		failed = err
		return block{Data: buf[:n]}, err
	})
	if failed != nil && errors.Is(err, failed) {
		return failed
	}
	return err
}

func (c *Client) Replace(ctx context.Context, path string, content fsys.Content, expected fsys.Version) (fsys.Info, error) {
	buf := make([]byte, blockSize)
	r, err := c.give(ctx, fsys.OpReplace, request{Call: callReplace, Path: path, Size: content.Size(), Version: expected}, func(q want) (block, error) {
		n, err := content.ReadAt(buf[:q.Size], q.Offset)
		if err == io.EOF {
			return block{Data: buf[:n], End: true}, nil
		}
		return block{Data: buf[:n]}, err
	})
	return r.Info, err
}

func (c *Client) Rename(ctx context.Context, from, to string) error {
	_, err := c.do(ctx, fsys.OpRename, request{Call: callRename, Path: from, To: to})
	return err
}

func (c *Client) RenameOver(ctx context.Context, from, to string) error {
	_, err := c.do(ctx, fsys.OpRename, request{Call: callRenameOver, Path: from, To: to})
	return err
}

func (c *Client) Remove(ctx context.Context, path string) error {
	_, err := c.do(ctx, fsys.OpRemove, request{Call: callRemove, Path: path})
	return err
}

func (c *Client) Mkdir(ctx context.Context, path string, perm fs.FileMode) error {
	_, err := c.do(ctx, fsys.OpMkdir, request{Call: callMkdir, Path: path, Mode: perm})
	return err
}

func (c *Client) Symlink(ctx context.Context, target, path string) error {
	_, err := c.do(ctx, fsys.OpSymlink, request{Call: callSymlink, Path: path, To: target})
	return err
}

func (c *Client) Chmod(ctx context.Context, path string, mode fs.FileMode) error {
	_, err := c.do(ctx, fsys.OpChmod, request{Call: callChmod, Path: path, Mode: mode})
	return err
}

func (c *Client) Chown(ctx context.Context, path string, uid, gid int) error {
	_, err := c.do(ctx, fsys.OpChown, request{Call: callChown, Path: path, UID: uid, GID: gid})
	return err
}

func (c *Client) SetModTime(ctx context.Context, path string, t time.Time) error {
	_, err := c.do(ctx, fsys.OpSetModTime, request{Call: callSetModTime, Path: path, Time: t})
	return err
}

func (c *Client) SetSecurity(ctx context.Context, path string, was, now fsys.Security) error {
	_, err := c.do(ctx, fsys.OpSetSecurity, request{Call: callSetSecurity, Path: path, Was: was, Now: now})
	return err
}
