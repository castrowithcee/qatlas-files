// Package archive shows what an archive holds as folders and files below its path, over any way to the files of a host.
//
// "/srv/a.zip/docs/x" is the entry docs/x of the archive /srv/a.zip; List of the archive itself gives its top folder.
// Every other path goes to the way below unchanged, also the archive itself as a file. It reads zip, and tar as it is
// or packed with gzip or zstd, and tells them by their content.
//
// An archive is not trusted. An entry whose name is absolute or holds "..", or that collides with another one, is in the
// top folder under a name that tells where it wanted to go, with fs.ModeIrregular in its mode, and cannot be opened.
package archive

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// What is wrong with an archive or an entry; test for them with errors.Is.
var (
	ErrDamaged = errors.New("the archive is damaged")
	// ErrEncrypted comes with fsys.ErrUnsupported when an entry needs a password.
	ErrEncrypted = errors.New("the entry is protected by a password")
	// ErrTooLarge comes with fsys.ErrUnsupported when the directory of an archive does not fit into the memory set for it.
	ErrTooLarge = errors.New("the archive has too many entries")
	// ErrUnsafe comes with fsys.ErrUnsupported for an entry whose place is not allowed.
	ErrUnsafe = errors.New("the place of the entry is not allowed")
	// ErrReadOnly comes with fsys.ErrUnsupported for a change or a command in an archive.
	ErrReadOnly = errors.New("an archive is open for reading only")

	errNone = errors.New("no archive")
)

type progressKey struct{}

// WithProgress makes calls that have to read through a tar archive report how far they are in the packed file.
func WithProgress(ctx context.Context, report func(done, total int64)) context.Context {
	return context.WithValue(ctx, progressKey{}, report)
}

// FS is a way to the files of a host that also leads into archives.
type FS struct {
	fsys.FS
	cache cache
}

var _ interface {
	fsys.FS
	fsys.Asker
	fsys.Archiver
} = (*FS)(nil)

// New returns files with the content of archives below their paths.
func New(files fsys.FS) *FS {
	return &FS{FS: files, cache: cache{loading: map[string]chan struct{}{}}}
}

// view is an archive that is open for one call, and the path in it.
type view struct {
	cat  *catalog
	src  *source
	op   fsys.Op
	name string
	rest string
}

func (v *view) close() { _ = v.src.file.Close() }

func (v *view) fail(kind, err error) error {
	return &fsys.Error{Op: v.op, Path: v.name, Kind: kind, Err: err}
}

// read runs outer, the call of the way below, unless name lies in an archive. Then it runs inner, which closes the view
// unless it returns nil and keeps it.
func (f *FS) read(ctx context.Context, op fsys.Op, name string, outer func() error, inner func(*view) error) error {
	if err := fsys.CheckPath(op, name); err != nil {
		return err
	}
	if at := f.cache.known(op, name); at != "" {
		v, err := f.enter(ctx, op, name, at)
		if err == nil {
			return inner(v)
		}
		gone := errors.Is(err, fsys.ErrNotExist) || errors.Is(err, fsys.ErrUnsupported) || errors.Is(err, errNone)
		if !gone {
			return err
		}
	}
	err := outer()
	if !errors.Is(err, fsys.ErrNotExist) {
		return err
	}
	at := f.file(ctx, name, op == fsys.OpList)
	if at == "" {
		return err
	}
	v, failed := f.enter(ctx, op, name, at)
	if errors.Is(failed, errNone) {
		return err
	}
	if failed != nil {
		return failed
	}
	return inner(v)
}

// file returns the regular file that name leads through, or with itself also name, or "".
func (f *FS) file(ctx context.Context, name string, itself bool) string {
	at := name
	if !itself {
		at = parent(name)
	}
	for ; at != ""; at = parent(at) {
		info, err := f.FS.Stat(ctx, at)
		if err == nil && info.Mode.IsRegular() {
			return at
		}
		if !errors.Is(err, fsys.ErrNotExist) {
			return ""
		}
	}
	return ""
}

// parent is name without its last element and "" at the top. It does not clean, as ".." is for the host to follow.
func parent(name string) string {
	return strings.TrimRight(name[:strings.LastIndexByte(name, '/')], "/")
}

func (f *FS) enter(ctx context.Context, op fsys.Op, name, at string) (*view, error) {
	file, err := f.FS.Open(ctx, at)
	if err != nil {
		return nil, err
	}
	cat, src, err := f.cache.catalog(ctx, at, file)
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return &view{cat: cat, src: src, op: op, name: name, rest: name[len(at):]}, nil
}

func (f *FS) List(ctx context.Context, name string) (out fsys.Listing, err error) {
	err = f.read(ctx, fsys.OpList, name, func() (err error) {
		out, err = f.FS.List(ctx, name)
		return err
	}, func(v *view) error {
		n, err := v.find(true)
		if err == nil && !n.info.Mode.IsDir() {
			err = v.fail(fsys.ErrNotExist, nil)
		}
		if err != nil {
			v.close()
			return err
		}
		out = &listing{view: v, dir: n, names: n.names()}
		return nil
	})
	return out, err
}

const partSize = 512

type listing struct {
	view  *view
	dir   *node
	names []string
}

func (l *listing) Next(ctx context.Context) ([]fsys.Info, error) {
	if err := ctx.Err(); err != nil {
		return nil, l.view.fail(nil, err)
	}
	if len(l.names) == 0 {
		return nil, io.EOF
	}
	l.view.src.ctx = ctx
	if src := l.view.src; src.err != nil {
		l.view.src = newSource(ctx, src.file, src.size)
	}
	part := make([]fsys.Info, 0, min(partSize, len(l.names)))
	for _, name := range l.names[:cap(part)] {
		info, err := l.view.info(l.dir.children[name])
		if err != nil {
			return nil, err
		}
		part = append(part, info)
	}
	l.names = l.names[len(part):]
	return part, nil
}

func (l *listing) Close() error { return l.view.src.file.Close() }

func (f *FS) Stat(ctx context.Context, name string) (fsys.Info, error) {
	return f.describe(ctx, fsys.OpStat, name, f.FS.Stat, true)
}

func (f *FS) Lstat(ctx context.Context, name string) (fsys.Info, error) {
	return f.describe(ctx, fsys.OpLstat, name, f.FS.Lstat, false)
}

func (f *FS) describe(ctx context.Context, op fsys.Op, name string, below func(context.Context, string) (fsys.Info, error),
	follow bool) (info fsys.Info, err error) {
	err = f.read(ctx, op, name, func() (err error) {
		info, err = below(ctx, name)
		return err
	}, func(v *view) error {
		defer v.close()
		n, err := v.find(follow)
		if err != nil {
			return err
		}
		if info, err = v.info(n); err == nil {
			info.Name = path.Base(name)
		}
		return err
	})
	return info, err
}

func (f *FS) ReadLink(ctx context.Context, name string) (target string, err error) {
	err = f.read(ctx, fsys.OpReadLink, name, func() (err error) {
		target, err = f.FS.ReadLink(ctx, name)
		return err
	}, func(v *view) error {
		defer v.close()
		n, err := v.find(false)
		if err != nil {
			return err
		}
		info, err := v.info(n)
		if err == nil && info.Mode.Type() != fs.ModeSymlink {
			err = v.fail(fsys.ErrInvalid, nil)
		}
		if err == nil && info.Link == "" {
			err = v.fail(nil, ErrDamaged)
		}
		target = info.Link
		return err
	})
	return target, err
}

func (f *FS) Open(ctx context.Context, name string) (out fsys.File, err error) {
	err = f.read(ctx, fsys.OpOpen, name, func() (err error) {
		out, err = f.FS.Open(ctx, name)
		return err
	}, func(v *view) error {
		n, err := v.find(true)
		if err == nil {
			err = v.mayOpen(n)
		}
		if err == nil {
			out, err = f.cache.open(v, n)
		}
		if err != nil {
			v.close()
		}
		return err
	})
	return out, err
}

func (v *view) mayOpen(n *node) error {
	switch {
	case n.unsafe:
		return v.fail(fsys.ErrUnsupported, ErrUnsafe)
	case !n.info.Mode.IsRegular():
		return v.fail(fsys.ErrUnsupported, nil)
	}
	return nil
}

func (f *FS) Space(ctx context.Context, name string) (space fsys.Space, err error) {
	space, err = f.FS.Space(ctx, name)
	return space, f.refuse(ctx, fsys.OpSpace, err, name)
}

// Allow implements fsys.Asker.
func (f *FS) Allow(ctx context.Context, name string) error { return fsys.Allow(ctx, f.FS, name) }

// refuse turns the error of a call that failed because one of names lies in an archive into fsys.ErrUnsupported.
func (f *FS) refuse(ctx context.Context, op fsys.Op, err error, names ...string) error {
	if !errors.Is(err, fsys.ErrNotExist) {
		return err
	}
	for _, name := range names {
		if !strings.HasPrefix(name, "/") {
			continue
		}
		at := f.file(ctx, name, false)
		if at == "" {
			continue
		}
		if v, failed := f.enter(ctx, op, name, at); failed == nil {
			v.close()
			return v.fail(fsys.ErrUnsupported, ErrReadOnly)
		}
	}
	return err
}

func (f *FS) Create(ctx context.Context, name string, perm fs.FileMode, content io.Reader) error {
	return f.refuse(ctx, fsys.OpCreate, f.FS.Create(ctx, name, perm, content), name)
}

func (f *FS) Replace(ctx context.Context, name string, content fsys.Content, expected fsys.Version) (fsys.Info, error) {
	info, err := f.FS.Replace(ctx, name, content, expected)
	return info, f.refuse(ctx, fsys.OpReplace, err, name)
}

func (f *FS) Rename(ctx context.Context, from, to string) error {
	return f.refuse(ctx, fsys.OpRename, f.FS.Rename(ctx, from, to), from, to)
}

func (f *FS) RenameOver(ctx context.Context, from, to string) error {
	return f.refuse(ctx, fsys.OpRename, f.FS.RenameOver(ctx, from, to), from, to)
}

func (f *FS) Remove(ctx context.Context, name string) error {
	return f.refuse(ctx, fsys.OpRemove, f.FS.Remove(ctx, name), name)
}

func (f *FS) Mkdir(ctx context.Context, name string, perm fs.FileMode) error {
	return f.refuse(ctx, fsys.OpMkdir, f.FS.Mkdir(ctx, name, perm), name)
}

func (f *FS) Symlink(ctx context.Context, target, name string) error {
	return f.refuse(ctx, fsys.OpSymlink, f.FS.Symlink(ctx, target, name), name)
}

func (f *FS) Chmod(ctx context.Context, name string, mode fs.FileMode) error {
	return f.refuse(ctx, fsys.OpChmod, f.FS.Chmod(ctx, name, mode), name)
}

func (f *FS) Chown(ctx context.Context, name string, uid, gid int) error {
	return f.refuse(ctx, fsys.OpChown, f.FS.Chown(ctx, name, uid, gid), name)
}

func (f *FS) SetModTime(ctx context.Context, name string, t time.Time) error {
	return f.refuse(ctx, fsys.OpSetModTime, f.FS.SetModTime(ctx, name, t), name)
}

// Run refuses a working directory in an archive, the archive itself included.
func (f *FS) Run(ctx context.Context, cmd fsys.Command) (int, error) {
	code, err := f.FS.Run(ctx, cmd)
	if cmd.Dir == "" {
		return code, err
	}
	return code, f.refuse(ctx, fsys.OpRun, err, cmd.Dir+"/.")
}

// cache keeps what is expensive to read again, each with a fixed limit.
type cache struct {
	mu sync.Mutex
	// catalogs are the latest archives, the last used one last.
	catalogs []*catalog
	// loading has a channel for each archive that is being read, closed at the end.
	loading map[string]chan struct{}
	// contents are the latest entries that had to be unpacked, the last used one last.
	contents []kept
	// parked is a tar stream between two entries, for who reads one after the other.
	parked *tarStream
}

type kept struct {
	node *node
	data []byte
}

const (
	maxCatalogs = 8
	// keepOne is how large an entry may be to be kept, keepAll how much is kept.
	keepOne = 16 << 20
	keepAll = 64 << 20
)

// known returns the path of an archive already read that name leads into, or "".
func (c *cache) known(op fsys.Op, name string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, cat := range c.catalogs {
		if strings.HasPrefix(name, cat.path+"/") || op == fsys.OpList && name == cat.path {
			return cat.path
		}
	}
	return ""
}

// catalog returns the directory of the archive at name, which file has open, and a source to read on from.
func (c *cache) catalog(ctx context.Context, name string, file fsys.File) (*catalog, *source, error) {
	info, err := file.Stat(ctx)
	if err != nil {
		return nil, nil, err
	}
	for {
		c.mu.Lock()
		for i, cat := range c.catalogs {
			if cat.path == name && cat.archive.Version().Same(info.Version()) {
				c.catalogs = append(slices.Delete(c.catalogs, i, i+1), cat)
				c.mu.Unlock()
				return cat, newSource(ctx, file, info.Size), nil
			}
		}
		other := c.loading[name]
		if other == nil {
			break
		}
		c.mu.Unlock()
		select {
		case <-other:
		case <-ctx.Done():
			return nil, nil, &fsys.Error{Op: fsys.OpOpen, Path: name, Err: ctx.Err()}
		}
	}
	done := make(chan struct{})
	c.loading[name] = done
	c.mu.Unlock()

	cat, err := load(ctx, name, file, info)

	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.loading, name)
	close(done)
	if err != nil {
		return nil, nil, err
	}
	c.catalogs = append(slices.DeleteFunc(c.catalogs, func(old *catalog) bool { return old.path == name }), cat)
	for total := c.entries(); len(c.catalogs) > 1 && (len(c.catalogs) > maxCatalogs || total > maxEntries); total = c.entries() {
		c.catalogs = slices.Delete(c.catalogs, 0, 1)
	}
	return cat, newSource(ctx, file, info.Size), nil
}

func (c *cache) entries() (n int) {
	for _, cat := range c.catalogs {
		n += cat.entries
	}
	return n
}

func (c *cache) content(n *node) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, k := range c.contents {
		if k.node == n {
			c.contents = append(slices.Delete(c.contents, i, i+1), k)
			return k.data
		}
	}
	return nil
}

func (c *cache) keep(n *node, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.contents = append(slices.DeleteFunc(c.contents, func(k kept) bool { return k.node == n }), kept{n, data})
	total := 0
	for i, k := range slices.Backward(c.contents) {
		if total += cap(k.data); total > keepAll {
			c.contents = slices.Delete(c.contents, 0, i+1)
			break
		}
	}
}

// park keeps t for a later entry, without the open file.
func (c *cache) park(t *tarStream) {
	t.src.file, t.src.ctx = nil, nil
	c.mu.Lock()
	defer c.mu.Unlock()
	c.parked = t
}

// resume returns a stream of cat that has not passed n, or nil.
func (c *cache) resume(cat *catalog, n *node, src *source) *tarStream {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.parked
	if t == nil || t.cat != cat || t.next > n.index {
		return nil
	}
	c.parked = nil
	t.src.file, t.src.ctx = src.file, src.ctx
	return t
}
