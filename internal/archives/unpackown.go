package archives

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// sorted are the entries of an archive in the order they are made.
type sorted struct {
	// Links come last, so that nothing is written through one. again are files that others before them hold already.
	folders, files, again, links []archive.Entry
	all                          []entry
}

// sort also leaves out what does not go into the new folder.
func (r *unpacking) sort(found []archive.Entry) (sorted, error) {
	var s sorted
	for _, e := range found {
		at := path.Join(r.archive, e.Name)
		kind := e.Info.Mode.Type()
		if special(kind) {
			err := e.Err
			if err == nil {
				err = &fsys.Error{Op: fsys.OpOpen, Path: at, Err: fileops.ErrSpecial}
			}
			r.out = append(r.out, jobs.Failure{Path: at, Err: err})
			continue
		}
		if err := r.notThere(e); err != nil {
			r.out = append(r.out, jobs.Failure{Path: at, Err: err})
			continue
		}
		list := &s.files
		switch {
		case e.Err != nil:
			return s, e.Err
		case kind == fs.ModeDir:
			list = &s.folders
		case kind == fs.ModeSymlink:
			list = &s.links
		case e.Same != "" && e.Info.Mode&0o400 != 0: // or nobody can read it there
			list = &s.again
		}
		*list = append(*list, e)
		s.all = append(s.all, entry{at, e.Name, e.Info})
	}
	return s, nil
}

// notThere is why Windows takes no entry with the name of e, or of the one e is another name of.
func (r *unpacking) notThere(e archive.Entry) error {
	if !r.files.Can(fsys.WindowsNames) {
		return nil
	}
	for _, name := range []string{e.Name, e.Same} {
		for one := range strings.SplitSeq(name, "/") {
			if err := fsys.WindowsName(one); err != nil {
				return &fsys.Error{Op: fsys.OpCreate, Path: r.place(e), Kind: fsys.ErrInvalid, Err: err}
			}
		}
	}
	return nil
}

// through unpacks with qfiles itself, over the file access.
func (r *unpacking) through(ctx context.Context) error {
	in := archive.New(r.files)
	found, err := r.entries(ctx, in)
	if err != nil {
		return err
	}
	s, err := r.sort(found)
	if err != nil {
		return err
	}
	r.plan(s.all)
	for _, e := range s.folders {
		perm := fs.FileMode(0o777)
		if !e.Implied {
			perm = e.Info.Mode.Perm() | 0o700
		}
		if err := r.files.Mkdir(ctx, r.place(e), perm); err != nil {
			return err
		}
	}
	err = r.each(ctx, s.files, func(ctx context.Context, e archive.Entry) (func(context.Context) error, error) {
		return r.file(ctx, in, path.Join(r.archive, e.Name), e)
	})
	if err == nil {
		err = r.each(ctx, s.again, func(ctx context.Context, e archive.Entry) (func(context.Context) error, error) {
			return r.file(ctx, r.files, path.Join(r.inner, e.Same), e)
		})
	}
	if err == nil {
		err = r.link(ctx, s.links)
	}
	if err == nil {
		err = r.dress(ctx, s.folders)
	}
	return err
}

func (r *unpacking) link(ctx context.Context, links []archive.Entry) error {
	var mu sync.Mutex
	return r.each(ctx, links, func(_ context.Context, e archive.Entry) (func(context.Context) error, error) {
		return func(ctx context.Context) error {
			err := r.files.Symlink(ctx, e.Info.Link, r.place(e))
			if err != nil && r.files.Can(fsys.WindowsNames) && (errors.Is(err, fsys.ErrPermission) || errors.Is(err, fsys.ErrInvalid)) {
				// Windows lets not everybody make links, and none that begins with "/". The rest is of use without them.
				mu.Lock()
				defer mu.Unlock()
				r.out = append(r.out, jobs.Failure{Path: path.Join(r.archive, e.Name), Err: err})
				return nil
			}
			if err == nil {
				r.progress.File()
			}
			return err
		}, nil
	})
}

// entries reads the directory of the archive, for which a packed tar has to be read once.
func (r *unpacking) entries(ctx context.Context, in *archive.FS) ([]archive.Entry, error) {
	return in.Entries(archive.WithProgress(ctx, func(done, total int64) {
		r.progress.Step(r.archive, int(100*done/max(total, 1)))
	}), r.archive)
}

func (r *unpacking) place(e archive.Entry) string { return path.Join(r.inner, e.Name) }

// each calls begin for one entry after the other, as the archive is read in order, and what that returns for several at
// once, so that small files do not wait for each answer of a distant host.
func (r *unpacking) each(ctx context.Context, entries []archive.Entry, begin func(context.Context, archive.Entry) (func(context.Context) error, error)) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	var workers sync.WaitGroup
	ends := make(chan func(context.Context) error)
	for range min(parallel, len(entries)) {
		workers.Go(func() {
			for end := range ends {
				if ctx.Err() != nil {
					continue
				}
				if err := end(ctx); err != nil {
					stop(err)
				}
			}
		})
	}
	for _, e := range entries {
		if ctx.Err() != nil {
			break
		}
		r.progress.Work(path.Join(r.archive, e.Name))
		end, err := begin(ctx, e)
		if err != nil {
			stop(err)
			break
		}
		ends <- end
	}
	close(ends)
	workers.Wait()
	return context.Cause(ctx)
}

// file reads the file at of from. A small one is written later, a large one at once.
func (r *unpacking) file(ctx context.Context, from fsys.FS, at string, e archive.Entry) (func(context.Context) error, error) {
	f, err := from.Open(ctx, at)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	size := e.Info.Size
	content := io.Reader(&source{progress: r.progress, left: size, from: io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, size)})
	if size > blockSize {
		if err := r.write(ctx, e, bufio.NewReaderSize(content, blockSize)); err != nil {
			return nil, err
		}
		return func(ctx context.Context) error { return r.finish(ctx, e) }, nil
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(content, data); err != nil {
		return nil, err
	}
	return func(ctx context.Context) error {
		if err := r.write(ctx, e, bytes.NewReader(data)); err != nil {
			return err
		}
		return r.finish(ctx, e)
	}, nil
}

func (r *unpacking) write(ctx context.Context, e archive.Entry, content io.Reader) error {
	return r.files.Create(ctx, r.place(e), e.Info.Mode.Perm(), content)
}

func (r *unpacking) finish(ctx context.Context, e archive.Entry) error {
	err := r.date(ctx, e)
	if err == nil {
		r.progress.File()
	}
	return err
}

// date sets the time of an entry, unless it is one that SFTP has no number for.
func (r *unpacking) date(ctx context.Context, e archive.Entry) error {
	if at := e.Info.ModTime.Unix(); at < 0 || at > math.MaxUint32 {
		return nil
	}
	return r.files.SetModTime(ctx, r.place(e), e.Info.ModTime)
}

// dress gives the folders their times and rights, the deepest first.
func (r *unpacking) dress(ctx context.Context, folders []archive.Entry) error {
	for _, e := range slices.Backward(folders) {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		if e.Implied {
			continue
		}
		if err := r.date(ctx, e); err != nil {
			return err
		}
		if perm := e.Info.Mode.Perm(); perm&0o700 != 0o700 && r.files.Can(fsys.CanRights) {
			if err := r.files.Chmod(ctx, r.place(e), perm); err != nil {
				return err
			}
		}
	}
	return nil
}
