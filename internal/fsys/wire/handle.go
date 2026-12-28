package wire

import (
	"context"
	"io"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// remote is an open file or directory of the server.
type remote struct {
	client *Client
	path   string
	number uint64
	close  func() error
}

// openRemote runs the call that opens path. The client counts what is open as the server does.
func (c *Client) openRemote(ctx context.Context, op fsys.Op, call call, path string) (remote, error) {
	c.mu.Lock()
	full := c.open >= maxOpen
	if !full {
		c.open++
	}
	c.mu.Unlock()
	if full {
		return remote{}, &fsys.Error{Op: op, Path: path, Err: errTooMany}
	}
	release := func() { c.mu.Lock(); c.open--; c.mu.Unlock() }
	r, err := c.do(ctx, op, request{Call: call, Path: path})
	if err != nil {
		release()
		return remote{}, err
	}
	h := remote{client: c, path: path, number: r.Handle}
	h.close = sync.OnceValue(func() error {
		defer release()
		_, err := c.do(context.Background(), op, request{Call: callClose, Path: path, Handle: h.number})
		return err
	})
	return h, nil
}

func (c *Client) List(ctx context.Context, path string) (fsys.Listing, error) {
	h, err := c.openRemote(ctx, fsys.OpList, callList, path)
	if err != nil {
		return nil, err
	}
	return &listing{h}, nil
}

type listing struct{ remote }

func (l *listing) Next(ctx context.Context) ([]fsys.Info, error) {
	r, err := l.client.do(ctx, fsys.OpList, request{Call: callNext, Path: l.path, Handle: l.number})
	switch {
	case err != nil:
		return nil, err
	case len(r.Infos) == 0:
		return nil, io.EOF
	}
	return r.Infos, nil
}

func (l *listing) Close() error { return l.close() }

func (c *Client) Open(ctx context.Context, path string) (fsys.File, error) {
	h, err := c.openRemote(ctx, fsys.OpOpen, callOpen, path)
	if err != nil {
		return nil, err
	}
	return &file{h}, nil
}

type file struct{ remote }

func (f *file) ReadAt(ctx context.Context, p []byte, off int64) (int, error) {
	for n := 0; ; {
		size := min(len(p)-n, blockSize)
		if size == 0 {
			return n, nil
		}
		r, err := f.client.do(ctx, fsys.OpRead, request{Call: callRead, Path: f.path, Handle: f.number, Offset: off + int64(n), Size: int64(size)})
		n += copy(p[n:n+size], r.Data)
		switch {
		case err != nil:
			return n, err
		case r.End:
			return n, io.EOF
		case len(r.Data) == 0:
			return n, &fsys.Error{Op: fsys.OpRead, Path: f.path, Err: io.ErrNoProgress}
		}
	}
}

func (f *file) Stat(ctx context.Context) (fsys.Info, error) {
	r, err := f.client.do(ctx, fsys.OpStat, request{Call: callFileStat, Path: f.path, Handle: f.number})
	return r.Info, err
}

func (f *file) Close() error { return f.close() }
