package sudo

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// files tries every call with the rights of the user and then, where they do not do, with those of root.
type files struct {
	plain fsys.FS
	door  *door
}

var _ fsys.FS = (*files)(nil)

// Can offers the rights of root unless the user is root.
func (f *files) Can(c fsys.Capability) bool {
	if c == fsys.CanRoot {
		return !f.door.isRoot() && !f.plain.Can(fsys.WindowsNames)
	}
	return f.plain.Can(c)
}

// Home and Run never need more rights: commands always run as the user.
func (f *files) Home(ctx context.Context) (string, error)             { return f.plain.Home(ctx) }
func (f *files) Run(ctx context.Context, c fsys.Command) (int, error) { return f.plain.Run(ctx, c) }

// skipped is the failure that stands for the try with the rights of the user where the caller wants those of root.
func (f *files) skipped(ctx context.Context, op fsys.Op, name string) error {
	if !fsys.WithRoot(ctx) || !f.Can(fsys.CanRoot) {
		return nil
	}
	return &fsys.Error{Op: op, Path: name, Kind: fsys.ErrPermission}
}

// enter returns a service with one use after a call has failed with denied, or the error for the caller.
func (f *files) enter(ctx context.Context, op fsys.Op, name string, denied error) (*session, error) {
	// A call that already changed something must not start anew.
	if fsys.WithOwnRights(ctx) || !errors.Is(denied, fsys.ErrPermission) || errors.Is(denied, fsys.ErrIncomplete) {
		return nil, denied
	}
	if f.plain.Can(fsys.WindowsNames) {
		if fsys.IsQuiet(ctx) {
			return nil, denied
		}
		return nil, &fsys.Error{Op: op, Path: name, Kind: fsys.ErrPermission, Err: &Error{Kind: fsys.ErrNotOnWindows}}
	}
	s, err := f.door.enter(ctx, name)
	var known *Error
	switch {
	case err == nil:
		return s, nil
	case errors.Is(err, ErrDeclined), errors.Is(err, errRoot), errors.Is(err, errQuiet):
		return nil, denied
	case errors.As(err, &known):
		return nil, &fsys.Error{Op: op, Path: name, Kind: fsys.ErrPermission, Err: err}
	case ctx.Err() != nil:
		return nil, &fsys.Error{Op: op, Path: name, Err: ctx.Err()}
	}
	return nil, &fsys.Error{Op: op, Path: name, Kind: fsys.ErrDisconnected, Err: err}
}

// try runs a call that is over when it returns.
func try[T any](ctx context.Context, f *files, op fsys.Op, name string, call func(fsys.FS) (T, error)) (T, error) {
	var v T
	err := f.skipped(ctx, op, name)
	if err == nil {
		if v, err = call(f.plain); err == nil {
			return v, nil
		}
	}
	s, err := f.enter(ctx, op, name, err)
	if err != nil {
		return v, err
	}
	defer f.door.leave(s)
	return call(s.files)
}

func (f *files) do(ctx context.Context, op fsys.Op, name string, call func(fsys.FS) error) error {
	_, err := try(ctx, f, op, name, func(to fsys.FS) (struct{}, error) { return struct{}{}, call(to) })
	return err
}

func (f *files) List(ctx context.Context, name string) (fsys.Listing, error) {
	var l fsys.Listing
	err := f.skipped(ctx, fsys.OpList, name)
	if err == nil {
		if l, err = f.plain.List(ctx, name); err == nil {
			return l, nil
		}
	}
	s, err := f.enter(ctx, fsys.OpList, name, err)
	if err != nil {
		return nil, err
	}
	if l, err = s.files.List(ctx, name); err != nil {
		f.door.leave(s)
		return nil, err
	}
	return &listing{l, f.door.leaving(s)}, nil
}

// listing and file keep the service until they are closed.
type listing struct {
	fsys.Listing
	leave func()
}

func (l *listing) Close() error { defer l.leave(); return l.Listing.Close() }

func (f *files) Open(ctx context.Context, name string) (fsys.File, error) {
	var h fsys.File
	err := f.skipped(ctx, fsys.OpOpen, name)
	if err == nil {
		if h, err = f.plain.Open(ctx, name); err == nil {
			return h, nil
		}
	}
	s, err := f.enter(ctx, fsys.OpOpen, name, err)
	if err != nil {
		return nil, err
	}
	if h, err = s.files.Open(ctx, name); err != nil {
		f.door.leave(s)
		return nil, err
	}
	return &file{h, f.door.leaving(s)}, nil
}

type file struct {
	fsys.File
	leave func()
}

func (h *file) Close() error { defer h.leave(); return h.File.Close() }

func (f *files) Stat(ctx context.Context, name string) (fsys.Info, error) {
	return try(ctx, f, fsys.OpStat, name, func(to fsys.FS) (fsys.Info, error) { return to.Stat(ctx, name) })
}

func (f *files) Lstat(ctx context.Context, name string) (fsys.Info, error) {
	return try(ctx, f, fsys.OpLstat, name, func(to fsys.FS) (fsys.Info, error) { return to.Lstat(ctx, name) })
}

func (f *files) ReadLink(ctx context.Context, name string) (string, error) {
	return try(ctx, f, fsys.OpReadLink, name, func(to fsys.FS) (string, error) { return to.ReadLink(ctx, name) })
}

func (f *files) Space(ctx context.Context, name string) (fsys.Space, error) {
	return try(ctx, f, fsys.OpSpace, name, func(to fsys.FS) (fsys.Space, error) { return to.Space(ctx, name) })
}

// Create tries again only while nothing of content is read, since that comes just once.
func (f *files) Create(ctx context.Context, name string, perm fs.FileMode, content io.Reader) error {
	first := &untouched{Reader: content}
	err := f.skipped(ctx, fsys.OpCreate, name)
	if err == nil {
		if err = f.plain.Create(ctx, name, perm, first); err == nil || first.read {
			return err
		}
	}
	s, err := f.enter(ctx, fsys.OpCreate, name, err)
	if err != nil {
		return err
	}
	defer f.door.leave(s)
	return s.files.Create(ctx, name, perm, content)
}

type untouched struct {
	io.Reader
	read bool
}

func (u *untouched) Read(p []byte) (int, error) { u.read = true; return u.Reader.Read(p) }

func (f *files) Replace(ctx context.Context, name string, content fsys.Content, expected fsys.Version) (fsys.Info, error) {
	return try(ctx, f, fsys.OpReplace, name, func(to fsys.FS) (fsys.Info, error) { return to.Replace(ctx, name, content, expected) })
}

func (f *files) Rename(ctx context.Context, from, to string) error {
	return f.do(ctx, fsys.OpRename, from, func(way fsys.FS) error { return way.Rename(ctx, from, to) })
}

func (f *files) RenameOver(ctx context.Context, from, to string) error {
	return f.do(ctx, fsys.OpRename, from, func(way fsys.FS) error { return way.RenameOver(ctx, from, to) })
}

func (f *files) Remove(ctx context.Context, name string) error {
	return f.do(ctx, fsys.OpRemove, name, func(to fsys.FS) error { return to.Remove(ctx, name) })
}

func (f *files) Mkdir(ctx context.Context, name string, perm fs.FileMode) error {
	return f.do(ctx, fsys.OpMkdir, name, func(to fsys.FS) error { return to.Mkdir(ctx, name, perm) })
}

func (f *files) Symlink(ctx context.Context, target, name string) error {
	return f.do(ctx, fsys.OpSymlink, name, func(to fsys.FS) error { return to.Symlink(ctx, target, name) })
}

func (f *files) Chmod(ctx context.Context, name string, mode fs.FileMode) error {
	return f.do(ctx, fsys.OpChmod, name, func(to fsys.FS) error { return to.Chmod(ctx, name, mode) })
}

func (f *files) Chown(ctx context.Context, name string, uid, gid int) error {
	return f.do(ctx, fsys.OpChown, name, func(to fsys.FS) error { return to.Chown(ctx, name, uid, gid) })
}

func (f *files) SetModTime(ctx context.Context, name string, t time.Time) error {
	return f.do(ctx, fsys.OpSetModTime, name, func(to fsys.FS) error { return to.SetModTime(ctx, name, t) })
}
