package archives

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"io/fs"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// blockSize is how much of a file is read at once. A way to a distant host splits it into several requests.
const blockSize = 1 << 20

// through packs with qfiles itself, over the file access.
func (r *packing) through(ctx context.Context) error {
	found, err := r.scan(ctx)
	if err != nil {
		return err
	}
	r.report(found.special)
	if len(found.unread) > 0 {
		r.report(found.unread)
		return ErrIncomplete
	}
	if len(found.entries) == 0 {
		return ErrNothing
	}
	r.plan(found)
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	out, in := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = in.CloseWithError(r.write(ctx, in, found.entries))
	}()
	err = r.files.Create(ctx, r.target, 0o666, out)
	stop()
	_ = out.CloseWithError(io.ErrClosedPipe)
	<-done
	return err
}

// packer writes one format.
type packer interface {
	// add takes the next entry. content holds as many bytes as its size says.
	add(e entry, content io.Reader) error
	Close() error
}

// write writes the archive to out. After something could not be read, it only looks for more of that.
func (r *packing) write(ctx context.Context, out io.Writer, entries []entry) error {
	to, err := newPacker(r.spec.Format, out)
	if err != nil {
		return err
	}
	broken := false
	for _, e := range entries {
		r.progress.Work(e.path)
		err := r.add(ctx, to, e, broken)
		switch {
		case ctx.Err() != nil:
			return context.Cause(ctx)
		case err != nil && (fatal(err) || !errors.As(err, new(unreadable))):
			return err
		case err != nil:
			broken = true
			r.report([]jobs.Failure{{Path: e.path, Err: err}})
		case !e.info.Mode.IsDir():
			r.progress.File()
		}
	}
	if broken {
		return ErrIncomplete
	}
	return to.Close()
}

// unreadable is a failure of an entry and not of the archive.
type unreadable struct{ error }

func (u unreadable) Unwrap() error { return u.error }

// add packs one entry. With look it only tries to open it.
func (r *packing) add(ctx context.Context, to packer, e entry, look bool) error {
	if !e.info.Mode.IsRegular() {
		if e.info.Mode.Type() == fs.ModeSymlink && e.info.Link == "" {
			target, err := r.files.ReadLink(ctx, e.path)
			if err != nil {
				return unreadable{err}
			}
			e.info.Link = target
		}
		if look {
			return nil
		}
		return to.add(e, strings.NewReader(""))
	}
	f, err := r.files.Open(ctx, e.path)
	if err != nil {
		return unreadable{err}
	}
	defer func() { _ = f.Close() }()
	if look {
		return nil
	}
	was, err := f.Stat(ctx)
	if err != nil {
		return unreadable{err}
	}
	e.info.Size, e.info.ModTime = was.Size, was.ModTime
	content := &source{progress: r.progress, left: was.Size,
		from: bufio.NewReaderSize(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, was.Size), int(min(blockSize, was.Size)))}
	err = to.add(e, content)
	if content.err != nil {
		return unreadable{content.err}
	}
	if err != nil {
		return err
	}
	now, err := f.Stat(ctx)
	if err != nil {
		return unreadable{err}
	}
	// A file that only grew, such as a log, is in the archive as it was at the start.
	if now.Size <= was.Size && !now.Version().Same(was.Version()) {
		return unreadable{&fsys.Error{Op: fsys.OpRead, Path: e.path, Kind: fsys.ErrChanged}}
	}
	return nil
}

// source reads a file and keeps its error apart from one of the archive.
type source struct {
	progress *jobs.Progress
	from     io.Reader
	left     int64
	err      error
}

func (s *source) Read(p []byte) (int, error) {
	n, err := s.from.Read(p)
	s.left -= int64(n)
	s.progress.Add(int64(n))
	if err == io.EOF && s.left > 0 {
		err = fsys.ErrChanged // it got shorter
	}
	if err != nil && err != io.EOF {
		s.err = err
	}
	return n, err
}

func newPacker(f Format, out io.Writer) (packer, error) {
	switch f {
	case Zip:
		return zipPacker{zip.NewWriter(out)}, nil
	case TarGz:
		packed := gzip.NewWriter(out)
		return tarPacker{tar.NewWriter(packed), packed}, nil
	case TarZst:
		// One at a time means without goroutines, so an archive that is given up leaves none behind.
		packed, err := zstd.NewWriter(out, zstd.WithEncoderConcurrency(1))
		if err != nil {
			return nil, err
		}
		return tarPacker{tar.NewWriter(packed), packed}, nil
	}
	return nil, &fsys.Error{Op: fsys.OpCreate, Path: string(f), Kind: fsys.ErrUnsupported}
}

type zipPacker struct{ *zip.Writer }

func (z zipPacker) add(e entry, content io.Reader) error {
	h := &zip.FileHeader{Name: e.name, Modified: e.info.ModTime, Method: zip.Deflate}
	h.SetMode(e.info.Mode)
	switch e.info.Mode.Type() {
	case fs.ModeDir:
		h.Name += "/"
		h.Method = zip.Store
	case fs.ModeSymlink:
		h.Method = zip.Store
		content = strings.NewReader(e.info.Link)
	}
	w, err := z.CreateHeader(h)
	if err == nil && !e.info.Mode.IsDir() {
		_, err = io.Copy(w, content)
	}
	return err
}

type tarPacker struct {
	*tar.Writer
	packed io.Closer
}

func (t tarPacker) Close() error {
	if err := t.Writer.Close(); err != nil {
		return err
	}
	return t.packed.Close()
}

func (t tarPacker) add(e entry, content io.Reader) error {
	i := e.info
	h := &tar.Header{Typeflag: tar.TypeReg, Name: e.name, Size: i.Size, Mode: int64(i.Mode.Perm()), ModTime: i.ModTime.Truncate(time.Second),
		Uid: max(i.UID, 0), Gid: max(i.GID, 0), Uname: i.User, Gname: i.Group}
	for _, special := range []struct {
		mode fs.FileMode
		bit  int64
	}{{fs.ModeSetuid, 0o4000}, {fs.ModeSetgid, 0o2000}, {fs.ModeSticky, 0o1000}} {
		if i.Mode&special.mode != 0 {
			h.Mode |= special.bit
		}
	}
	switch i.Mode.Type() {
	case fs.ModeDir:
		h.Typeflag, h.Size = tar.TypeDir, 0
		h.Name += "/"
	case fs.ModeSymlink:
		h.Typeflag, h.Size, h.Linkname = tar.TypeSymlink, 0, i.Link
	}
	if err := t.WriteHeader(h); err != nil {
		return err
	}
	_, err := io.Copy(t.Writer, content)
	return err
}
