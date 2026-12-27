package archive

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	kit "github.com/castrowithcee/qatlas-kit/archive"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// cache keeps the latest archives, and in shared what is expensive to read again from them.
type cache struct {
	mu sync.Mutex
	// catalogs are the latest archives, the last used one last.
	catalogs []catalog
	// loading has a channel for each archive that is being read, closed at the end.
	loading map[string]chan struct{}
	shared  *kit.Cache
}

// catalog is the directory of one state of an archive.
type catalog struct {
	path    string
	version fsys.Version
	ar      *kit.Archive
	entries int
}

const maxCatalogs = 8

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

// archive returns the archive at name, which file has open.
func (c *cache) archive(ctx context.Context, name string, file fsys.File) (*kit.Archive, error) {
	info, err := file.Stat(ctx)
	if err != nil {
		return nil, err
	}
	for {
		c.mu.Lock()
		for i, cat := range c.catalogs {
			if cat.path == name && cat.version.Same(info.Version()) {
				c.catalogs = append(slices.Delete(c.catalogs, i, i+1), cat)
				c.mu.Unlock()
				ar, err := cat.ar.Over(ctx, File(file))
				if err != nil {
					return nil, Translate(fsys.OpList, name, err)
				}
				return ar, nil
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
			return nil, &fsys.Error{Op: fsys.OpOpen, Path: name, Err: ctx.Err()}
		}
	}
	done := make(chan struct{})
	c.loading[name] = done
	c.mu.Unlock()

	cat, err := c.load(ctx, name, file)

	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.loading, name)
	close(done)
	if err != nil {
		return nil, err
	}
	cat.version = info.Version()
	c.catalogs = append(slices.DeleteFunc(c.catalogs, func(old catalog) bool { return old.path == name }), cat)
	for total := c.entries(); len(c.catalogs) > 1 && (len(c.catalogs) > maxCatalogs || total > MaxEntries); total = c.entries() {
		c.catalogs = slices.Delete(c.catalogs, 0, 1)
	}
	return cat.ar, nil
}

// load reads the directory of the archive that file has open, or returns errNone.
func (c *cache) load(ctx context.Context, name string, file fsys.File) (catalog, error) {
	opts := Options()
	opts.Cache = c.shared
	opts.Progress, _ = ctx.Value(progressKey{}).(func(done, total int64))
	in := &counting{File: file}
	ar, err := kit.Read(ctx, File(in), opts)
	switch {
	case errors.Is(err, kit.ErrNoArchive):
		return catalog{}, errNone
	case err != nil:
		return catalog{}, Translate(fsys.OpList, name, err)
	}
	// The kit does not tell how many entries there are, and to ask it for those of a zip archive reads every link.
	if ar.Format() == "zip" {
		return catalog{path: name, ar: ar, entries: int(min(in.read.Load()/zipRecord, MaxEntries))}, nil
	}
	all, err := ar.Entries(ctx)
	if err != nil { // a path that is too long
		return catalog{path: name, ar: ar, entries: MaxEntries}, nil
	}
	return catalog{path: name, ar: ar, entries: len(all)}, nil
}

// zipRecord is the least an entry takes in the directory of a zip archive.
const zipRecord = 46

// counting counts what is read of a file.
type counting struct {
	fsys.File
	read atomic.Int64
}

func (c *counting) ReadAt(ctx context.Context, p []byte, off int64) (int, error) {
	n, err := c.File.ReadAt(ctx, p, off)
	c.read.Add(int64(n))
	return n, err
}

func (c *cache) entries() (n int) {
	for _, cat := range c.catalogs {
		n += cat.entries
	}
	return n
}
