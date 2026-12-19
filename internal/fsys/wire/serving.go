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

// serving is one call at the server.
type serving struct {
	*server
	request
	id     uint64
	ctx    context.Context
	cancel context.CancelFunc
	out    reply
	// blocks takes the block that the call has asked for; the lock of the server covers asked and waits.
	blocks chan block
	asked  bool
	// waits is since when the call waits for the client, zero while it does not.
	waits time.Time
}

type handler func(c *serving) error

// handlers are all calls there are. Runner.Run is none of them, and Files would not even have it.
var handlers = map[call]handler{
	callHome: func(c *serving) (err error) { c.out.Text, err = c.files.Home(c.ctx); return err },
	callList: func(c *serving) error {
		l, err := c.files.List(c.ctx, c.Path)
		if err != nil {
			return err
		}
		return c.keep(&handle{listing: l, close: l.Close})
	},
	callNext:     (*serving).next,
	callStat:     func(c *serving) (err error) { c.out.Info, err = c.files.Stat(c.ctx, c.Path); return err },
	callLstat:    func(c *serving) (err error) { c.out.Info, err = c.files.Lstat(c.ctx, c.Path); return err },
	callReadLink: func(c *serving) (err error) { c.out.Text, err = c.files.ReadLink(c.ctx, c.Path); return err },
	callOpen: func(c *serving) error {
		f, err := c.files.Open(c.ctx, c.Path)
		if err != nil {
			return err
		}
		return c.keep(&handle{file: f, close: f.Close})
	},
	callRead:     (*serving).readFile,
	callFileStat: (*serving).statFile,
	callClose:    (*serving).closeHandle,
	callSpace:    func(c *serving) (err error) { c.out.Space, err = c.files.Space(c.ctx, c.Path); return err },
	callSecurity: func(c *serving) (err error) { c.out.Security, err = c.files.Security(c.ctx, c.Path); return err },
	callIdentity: func(c *serving) (err error) { c.out.Identity, err = c.files.Identity(c.ctx); return err },
	callAccounts: func(c *serving) (err error) { c.out.Accounts, err = c.files.Accounts(c.ctx, c.Asked); return err },
	callCreate:   func(c *serving) error { return c.files.Create(c.ctx, c.Path, c.Mode, &content{c: c}) },
	callReplace: func(c *serving) (err error) {
		if c.Size < 0 {
			return fmt.Errorf("%w: content of %d bytes", ErrMessage, c.Size)
		}
		c.out.Info, err = c.files.Replace(c.ctx, c.Path, &content{c: c, size: c.Size}, c.Version)
		return err
	},
	callRename:      func(c *serving) error { return c.files.Rename(c.ctx, c.Path, c.To) },
	callRenameOver:  func(c *serving) error { return c.files.RenameOver(c.ctx, c.Path, c.To) },
	callRemove:      func(c *serving) error { return c.files.Remove(c.ctx, c.Path) },
	callMkdir:       func(c *serving) error { return c.files.Mkdir(c.ctx, c.Path, c.Mode) },
	callSymlink:     func(c *serving) error { return c.files.Symlink(c.ctx, c.To, c.Path) },
	callChmod:       func(c *serving) error { return c.files.Chmod(c.ctx, c.Path, c.Mode) },
	callChown:       func(c *serving) error { return c.files.Chown(c.ctx, c.Path, c.UID, c.GID) },
	callSetModTime:  func(c *serving) error { return c.files.SetModTime(c.ctx, c.Path, c.Time) },
	callSetSecurity: func(c *serving) error { return c.files.SetSecurity(c.ctx, c.Path, c.Was, c.Now) },
}

// handlerOps name the calls in an error that has no name yet.
var handlerOps = map[call]fsys.Op{
	callHome: fsys.OpHome, callList: fsys.OpList, callNext: fsys.OpList, callStat: fsys.OpStat, callLstat: fsys.OpLstat,
	callReadLink: fsys.OpReadLink, callOpen: fsys.OpOpen, callRead: fsys.OpRead, callFileStat: fsys.OpStat, callClose: fsys.OpRead,
	callSpace: fsys.OpSpace, callSecurity: fsys.OpSecurity, callIdentity: fsys.OpIdentity, callAccounts: fsys.OpAccounts,
	callCreate: fsys.OpCreate, callReplace: fsys.OpReplace, callRename: fsys.OpRename, callRenameOver: fsys.OpRename,
	callRemove: fsys.OpRemove, callMkdir: fsys.OpMkdir, callSymlink: fsys.OpSymlink, callChmod: fsys.OpChmod, callChown: fsys.OpChown,
	callSetModTime: fsys.OpSetModTime, callSetSecurity: fsys.OpSetSecurity,
}

// handle is an open file or directory.
type handle struct {
	file  fsys.File
	close func() error

	// mu is for the listing with the entries read that did not fit into a message yet.
	mu      sync.Mutex
	listing fsys.Listing
	left    []fsys.Info
}

var errTooMany = errors.New("too many open files")

func (c *serving) keep(h *handle) error {
	c.mu.Lock()
	full := len(c.open) >= maxOpen
	if !full {
		c.last++
		c.open[c.last], c.out.Handle = h, c.last
	}
	c.mu.Unlock()
	if full {
		_ = h.close()
		return errTooMany
	}
	return nil
}

// handle returns the open file or directory of the request. A client may still use one while it closes it.
func (c *serving) handle(directory bool) (*handle, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := c.open[c.Handle]
	if h == nil {
		return nil, fs.ErrClosed
	}
	if directory != (h.listing != nil) {
		return nil, fmt.Errorf("%w: file and directory mixed up", ErrMessage)
	}
	return h, nil
}

func (c *serving) next() error {
	h, err := c.handle(true)
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.left) == 0 {
		if h.left, err = h.listing.Next(c.ctx); err != nil {
			h.left = nil
			return err
		}
	}
	n, size := 0, 0
	for n < len(h.left) && (n == 0 || size < maxPart) {
		// The rest of an entry has a fixed number of small fields.
		size += 256 + len(h.left[n].Name) + len(h.left[n].Link) + len(h.left[n].User) + len(h.left[n].Group)
		n++
	}
	c.out.Infos, h.left = h.left[:n], h.left[n:]
	return nil
}

func (c *serving) readFile() error {
	if c.Size <= 0 || c.Size > blockSize {
		return fmt.Errorf("%w: a block of %d bytes", ErrMessage, c.Size)
	}
	h, err := c.handle(false)
	if err != nil {
		return err
	}
	p := make([]byte, c.Size)
	n, err := h.file.ReadAt(c.ctx, p, c.Offset)
	c.out.Data = p[:n]
	return err
}

func (c *serving) statFile() error {
	h, err := c.handle(false)
	if err != nil {
		return err
	}
	c.out.Info, err = h.file.Stat(c.ctx)
	return err
}

func (c *serving) closeHandle() error {
	c.mu.Lock()
	h := c.open[c.Handle]
	delete(c.open, c.Handle)
	c.mu.Unlock()
	if h == nil {
		return fs.ErrClosed
	}
	return h.close()
}

// content is what a call writes. It asks the client for every block.
type content struct {
	c    *serving
	size int64
}

func (r *content) Size() int64 { return r.size }

// Read is for a content without a size.
func (r *content) Read(p []byte) (int, error) { return r.pull(p, 0) }

func (r *content) ReadAt(p []byte, off int64) (int, error) {
	for n := 0; ; {
		m, err := r.pull(p[n:], off+int64(n))
		if n += m; err != nil || n == len(p) {
			return n, err
		}
		if m == 0 {
			return n, io.ErrNoProgress
		}
	}
}

func (r *content) pull(p []byte, off int64) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	p = p[:min(len(p), blockSize)]
	c := r.c
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	c.mu.Lock()
	c.asked, c.waits = true, time.Now()
	c.mu.Unlock()
	if err := c.send(kindWant, c.id, want{Offset: off, Size: int64(len(p))}); err != nil {
		return 0, err
	}
	select {
	case <-c.ctx.Done():
		return 0, c.ctx.Err()
	case b := <-c.blocks:
		switch {
		case b.Failed:
			return 0, errContent
		case len(b.Data) > len(p):
			return 0, fmt.Errorf("%w: a block of %d bytes", ErrMessage, len(b.Data))
		case b.End:
			return copy(p, b.Data), io.EOF
		}
		return copy(p, b.Data), nil
	}
}
