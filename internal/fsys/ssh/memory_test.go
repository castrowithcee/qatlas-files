package ssh

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"

	"github.com/pkg/sftp"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
)

// memory serves a host in memory over SFTP, as the files of another system that Windows itself cannot have. A new
// directory never gets the permissions of the request, because the library of the server loses them.
type memory struct{ *memfs.FS }

// coded gives an error the code that OpenSSH has for it.
func coded(err error) error {
	for kind, code := range map[error]error{fsys.ErrNotExist: os.ErrNotExist, fsys.ErrPermission: sftp.ErrSSHFxPermissionDenied,
		fsys.ErrInvalid: sftp.ErrSSHFxBadMessage, fsys.ErrUnsupported: sftp.ErrSSHFxOpUnsupported} {
		if errors.Is(err, kind) {
			return code
		}
	}
	return err
}

type opened struct {
	fsys.File
	memory
	path string
	// writing keeps the parts of a file that come at once apart.
	writing sync.Mutex
}

func (m memory) open(path string) (*opened, error) {
	f, err := m.Open(context.Background(), path)
	if err != nil {
		return nil, coded(err)
	}
	return &opened{File: f, memory: m, path: path}, nil
}

func (o *opened) ReadAt(p []byte, off int64) (int, error) {
	return o.File.ReadAt(context.Background(), p, off)
}

func (o *opened) WriteAt(p []byte, off int64) (int, error) {
	o.writing.Lock()
	defer o.writing.Unlock()
	err := o.change(o.path, func(old []byte) []byte {
		if grow := int(off) + len(p) - len(old); grow > 0 {
			old = append(old, make([]byte, grow)...)
		}
		copy(old[off:], p)
		return old
	})
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

func (o *opened) Close() error { return nil }

// content is a whole file.
type content []byte

func (c content) Size() int64 { return int64(len(c)) }
func (c content) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(c)) {
		return 0, io.EOF
	}
	n := copy(p, c[off:])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// change replaces the content of a file, also of one that its owner may only read, as an open file allows.
func (m memory) change(path string, to func([]byte) []byte) error {
	ctx := context.Background()
	before, err := m.Stat(ctx, path)
	if err != nil {
		return coded(err)
	}
	if err := m.Chmod(ctx, path, 0o600); err != nil {
		return coded(err)
	}
	defer func() { _ = m.Chmod(ctx, path, before.Mode) }()
	f, err := m.Open(ctx, path)
	if err != nil {
		return coded(err)
	}
	old, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, before.Size))
	if err != nil {
		return err
	}
	_, err = m.Replace(ctx, path, content(to(old)), before.Version())
	return coded(err)
}

func (m memory) Fileread(r *sftp.Request) (io.ReaderAt, error) { return m.open(r.Filepath) }

func (m memory) Filewrite(r *sftp.Request) (io.WriterAt, error) { return m.OpenFile(r) }

func (m memory) OpenFile(r *sftp.Request) (sftp.WriterAtReaderAt, error) {
	if r.Pflags().Creat {
		mode := fs.FileMode(0o666)
		if r.AttrFlags().Permissions {
			mode = r.Attributes().FileMode()
		}
		if err := m.Create(context.Background(), r.Filepath, mode|0o400, content(nil)); err != nil {
			return nil, coded(err)
		}
	} else if info, err := m.Stat(context.Background(), r.Filepath); err == nil && info.Mode&0o200 == 0 {
		return nil, sftp.ErrSSHFxPermissionDenied
	}
	return m.open(r.Filepath)
}

// Read makes an empty content the reader of a new file.
func (c content) Read([]byte) (int, error) { return 0, io.EOF }

func (m memory) Filecmd(r *sftp.Request) error {
	ctx := r.Context()
	switch r.Method {
	case "Setstat":
		return m.set(ctx, r)
	case "Rename":
		return coded(m.Rename(ctx, r.Filepath, r.Target))
	case "Remove", "Rmdir":
		return coded(m.Remove(ctx, r.Filepath))
	case "Mkdir":
		return coded(m.Mkdir(ctx, r.Filepath, 0o755))
	case "Symlink":
		return coded(m.Symlink(ctx, r.Filepath, r.Target))
	}
	return sftp.ErrSSHFxOpUnsupported
}

func (m memory) set(ctx context.Context, r *sftp.Request) error {
	flags, to := r.AttrFlags(), r.Attributes()
	var errs []error
	if flags.Size {
		errs = append(errs, m.change(r.Filepath, func(old []byte) []byte { return old[:min(len(old), int(to.Size))] }))
	}
	if flags.Permissions {
		errs = append(errs, m.Chmod(ctx, r.Filepath, to.FileMode()))
	}
	if flags.UidGid {
		errs = append(errs, m.Chown(ctx, r.Filepath, int(int32(to.UID)), int(int32(to.GID))))
	}
	if flags.Acmodtime {
		errs = append(errs, m.SetModTime(ctx, r.Filepath, time.Unix(int64(to.Mtime), 0)))
	}
	return coded(errors.Join(errs...))
}

func (m memory) PosixRename(r *sftp.Request) error {
	return coded(m.RenameOver(r.Context(), r.Filepath, r.Target))
}

func (m memory) StatVFS(r *sftp.Request) (*sftp.StatVFS, error) {
	space, err := m.Space(r.Context(), r.Filepath)
	if err != nil {
		return nil, coded(err)
	}
	return &sftp.StatVFS{Bsize: 1, Frsize: 1, Blocks: uint64(space.Total), Bfree: uint64(space.Free), Bavail: uint64(space.Free)}, nil
}

// entry is an fsys.Info as the library takes it.
type entry struct{ fsys.Info }

func (e entry) Name() string       { return e.Info.Name }
func (e entry) Size() int64        { return e.Info.Size }
func (e entry) Mode() fs.FileMode  { return e.Info.Mode }
func (e entry) ModTime() time.Time { return e.Info.ModTime }
func (e entry) IsDir() bool        { return e.Info.Mode.IsDir() }
func (e entry) Sys() any           { return nil }
func (e entry) Uid() uint32        { return uint32(e.Info.UID) }
func (e entry) Gid() uint32        { return uint32(e.Info.GID) }

type entries []fs.FileInfo

func (e entries) ListAt(to []fs.FileInfo, off int64) (int, error) {
	if off >= int64(len(e)) {
		return 0, io.EOF
	}
	return copy(to, e[off:]), nil
}

func (m memory) Filelist(r *sftp.Request) (sftp.ListerAt, error) {
	ctx := r.Context()
	if r.Method != "List" {
		info, err := m.Stat(ctx, r.Filepath)
		return entries{entry{info}}, coded(err)
	}
	l, err := m.List(ctx, r.Filepath)
	if err != nil {
		return nil, coded(err)
	}
	defer l.Close()
	var all entries
	for {
		part, err := l.Next(ctx)
		for _, info := range part {
			all = append(all, entry{info})
		}
		if err == io.EOF {
			return all, nil
		}
		if err != nil {
			return nil, coded(err)
		}
	}
}

func (m memory) Lstat(r *sftp.Request) (sftp.ListerAt, error) {
	info, err := m.FS.Lstat(r.Context(), r.Filepath)
	return entries{entry{info}}, coded(err)
}

func (m memory) Readlink(path string) (string, error) {
	target, err := m.ReadLink(context.Background(), path)
	return target, coded(err)
}
