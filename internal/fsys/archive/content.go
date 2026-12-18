package archive

import (
	"archive/zip"
	"compress/flate"
	"context"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// content reads one entry from its start and checks it at its end.
type content struct {
	src  *source
	in   io.Reader
	left int64
	// sum is nil for an entry without a checksum.
	sum  hash.Hash32
	want uint32
	// tar is the stream in comes from, if any.
	tar *tarStream
	// bad is what finish has found. Who asks for no more than the entry holds does not see it as the error of a Read.
	bad error
}

func (c *content) Read(p []byte) (int, error) {
	if c.left == 0 {
		return 0, io.EOF
	}
	if err := c.src.check(); err != nil {
		return 0, err
	}
	n, err := c.in.Read(p[:min(int64(len(p)), c.left)])
	c.left -= int64(n)
	if c.sum != nil {
		_, _ = c.sum.Write(p[:n])
	}
	switch {
	case c.left > 0 && err == io.EOF:
		return n, io.ErrUnexpectedEOF
	case c.left == 0 && c.sum != nil:
		c.bad = c.finish()
		return n, c.bad
	case err == io.EOF:
		err = nil
	}
	return n, err
}

func (c *content) finish() error {
	if n, err := io.CopyN(io.Discard, c.in, 1); n != 0 {
		return errors.New("more data than the entry says")
	} else if err != io.EOF {
		return err
	}
	if c.sum.Sum32() != c.want {
		return zip.ErrChecksum
	}
	return nil
}

// zipContent starts reading the entry n of a zip archive.
func (cat *catalog) zipContent(src *source, n *node) (*content, error) {
	if n.zip.Flags&1 != 0 {
		return nil, ErrEncrypted
	}
	if n.zip.Method != zip.Store && n.zip.Method != zip.Deflate {
		return nil, fmt.Errorf("%w: compression method %d", fsys.ErrUnsupported, n.zip.Method)
	}
	off, err := cat.zipOffset(src, n)
	if err != nil {
		return nil, err
	}
	var in io.Reader = io.NewSectionReader(src, off, int64(n.zip.CompressedSize64))
	if n.zip.Method == zip.Deflate {
		in = flate.NewReader(in)
	}
	return &content{src: src, in: in, left: n.info.Size, sum: crc32.NewIEEE(), want: n.zip.CRC32}, nil
}

// zipOffset is where the data of n starts, which the header before it tells.
func (cat *catalog) zipOffset(src *source, n *node) (int64, error) {
	cat.zips.Lock()
	defer cat.zips.Unlock()
	cat.via.src, cat.via.left = src, maxZipDirectory
	defer func() { cat.via.src = nil }()
	return n.zip.DataOffset()
}

func tarContent(t *tarStream, n *node) (*content, error) {
	for t.next <= n.index {
		if _, err := t.header(); err != nil {
			if err == io.EOF {
				err = io.ErrUnexpectedEOF
			}
			return nil, err
		}
	}
	return &content{src: t.src, in: t.tar, left: n.info.Size, tar: t}, nil
}

// failRead is source.fail with the errors that are no damage.
func (v *view) failRead(err error) error {
	switch {
	case v.src.err != nil:
	case errors.Is(err, ErrEncrypted):
		return v.fail(fsys.ErrUnsupported, err)
	case errors.Is(err, fsys.ErrUnsupported):
		return v.fail(fsys.ErrUnsupported, err)
	}
	return v.src.fail(v.op, v.name, err)
}

// maxTarget is longer than the target any system takes.
const maxTarget = 4 << 10

// info describes n. The target of a link in a zip archive is the content of an entry and is read once.
func (v *view) info(n *node) (fsys.Info, error) {
	if n.zip == nil || n.info.Mode.Type() != fs.ModeSymlink {
		return n.info, nil
	}
	v.cat.links.Lock()
	defer v.cat.links.Unlock()
	if n.info.Link != "" || n.noLink {
		return n.info, nil
	}
	target, err := v.target(n)
	if v.src.err != nil {
		return fsys.Info{}, v.failRead(err)
	}
	// Only the link itself is of no use when its target cannot be read.
	n.info.Link, n.noLink = target, err != nil || target == ""
	return n.info, nil
}

func (v *view) target(n *node) (string, error) {
	if n.info.Size > maxTarget {
		return "", errors.New("the target is too long")
	}
	c, err := v.cat.zipContent(v.src, n)
	if err != nil {
		return "", err
	}
	data, err := io.ReadAll(c)
	return string(data), err
}

// file is an entry open for reading.
type file struct {
	view  *view
	cache *cache
	node  *node
	info  fsys.Info

	mu     sync.Mutex
	closed bool
	// data is the whole content once it is kept.
	data []byte
	// direct is where the content starts in the packed file if it is there as it is.
	direct int64
	// in reads on at pos.
	in  *content
	pos int64
}

// open takes over the view unless it fails.
func (c *cache) open(v *view, n *node) (fsys.File, error) {
	info, err := v.info(n)
	if err != nil {
		return nil, err
	}
	f := &file{view: v, cache: c, node: n, info: info, direct: -1}
	if n.zip == nil {
		f.direct = n.data
	}
	if f.data = c.content(n); f.data != nil {
		v.close()
		return f, nil
	}
	if f.direct >= 0 {
		return f, nil
	}
	if f.in, err = f.start(); err != nil {
		return nil, v.failRead(err)
	}
	return f, nil
}

func (f *file) start() (*content, error) {
	v := f.view
	src := newSource(v.src.ctx, v.src.file, v.src.size)
	v.src = src
	f.pos = 0
	if f.node.zip != nil {
		return v.cat.zipContent(src, f.node)
	}
	t := f.cache.resume(v.cat, f.node, src)
	if t == nil {
		t = newTarStream(v.cat, src)
	}
	t.src.reports = true
	v.src = t.src
	return tarContent(t, f.node)
}

func (f *file) ReadAt(ctx context.Context, p []byte, off int64) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fail := func(kind, err error) error {
		return &fsys.Error{Op: fsys.OpRead, Path: f.view.name, Kind: kind, Err: err}
	}
	if err := ctx.Err(); err != nil {
		return 0, fail(nil, err)
	}
	if f.closed {
		return 0, fail(nil, os.ErrClosed)
	}
	if off < 0 {
		return 0, fail(fsys.ErrInvalid, nil)
	}
	if off >= f.info.Size {
		return 0, io.EOF
	}
	want := p[:min(int64(len(p)), f.info.Size-off)]
	f.view.op, f.view.src.ctx = fsys.OpRead, ctx
	n, err := f.readAt(ctx, want, off)
	if err != nil {
		f.in = nil
		return n, f.view.failRead(err)
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// readAt fills p, which does not go beyond the end.
func (f *file) readAt(ctx context.Context, p []byte, off int64) (int, error) {
	if f.data == nil && f.direct >= 0 {
		n, err := f.view.src.file.ReadAt(ctx, p, f.direct+off)
		if n == len(p) {
			return n, nil
		}
		if err == nil || errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return n, err
	}
	if f.data == nil && f.info.Size <= keepOne {
		if err := f.load(); err != nil {
			return 0, err
		}
	}
	if f.data != nil {
		return copy(p, f.data[off:]), nil
	}
	if f.in == nil || off < f.pos {
		var err error
		if f.in, err = f.start(); err != nil {
			return 0, err
		}
	}
	skipped, err := io.CopyN(io.Discard, f.in, off-f.pos)
	f.pos += skipped
	if err != nil {
		return 0, err
	}
	n, err := io.ReadFull(f.in, p)
	f.pos += int64(n)
	if err == nil {
		err = f.in.bad
	}
	return n, err
}

// load keeps the whole content, so that the packed file is no longer needed.
func (f *file) load() error {
	if f.in == nil {
		var err error
		if f.in, err = f.start(); err != nil {
			return err
		}
	}
	data, err := io.ReadAll(f.in)
	if err != nil {
		return err
	}
	f.data = data
	f.cache.keep(f.node, data)
	f.release()
	return nil
}

// release closes the packed file and leaves the stream for the entry after this one.
func (f *file) release() {
	f.view.close()
	if f.in != nil && f.in.tar != nil && f.in.src.err == nil {
		f.cache.park(f.in.tar)
	}
	// The stream may already serve another entry.
	f.in, f.view.src = nil, &source{}
}

func (f *file) Stat(ctx context.Context) (fsys.Info, error) {
	if err := ctx.Err(); err != nil {
		return fsys.Info{}, &fsys.Error{Op: fsys.OpStat, Path: f.view.name, Err: err}
	}
	return f.info, nil
}

func (f *file) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.closed && f.data == nil {
		f.release()
	}
	f.closed = true
	return nil
}
