// Package local reaches the files and commands of this device.
//
// A system call cannot be interrupted, so a context ends a call between two blocks or entries.
package local

import (
	"context"
	"io/fs"
	"os"
	"os/user"
	"path"
	"strconv"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// FS is the way to this device. It is safe for concurrent use.
type FS struct {
	users, groups names
	// write stands in for a full disk in tests.
	write func(f *os.File, p []byte, off int64) (int, error)
}

// New returns the way to this device with the rights of the current user.
func New() *FS {
	return &FS{
		users: names{find: func(id string) (string, error) {
			u, err := user.LookupId(id)
			if err != nil {
				return "", err
			}
			return u.Username, nil
		}},
		groups: names{find: func(id string) (string, error) {
			g, err := user.LookupGroupId(id)
			if err != nil {
				return "", err
			}
			return g.Name, nil
		}},
		write: (*os.File).WriteAt,
	}
}

var _ fsys.FS = (*FS)(nil)

// Can is true for everything but more rights.
func (f *FS) Can(c fsys.Capability) bool { return c != fsys.CanRoot }

func (f *FS) Home(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fail(fsys.OpHome, "", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fail(fsys.OpHome, "", err)
	}
	return home, fsys.CheckPath(fsys.OpHome, home)
}

func (f *FS) Stat(ctx context.Context, name string) (fsys.Info, error) {
	if err := begin(ctx, fsys.OpStat, name); err != nil {
		return fsys.Info{}, err
	}
	st, err := os.Stat(name)
	if err != nil {
		return fsys.Info{}, fail(fsys.OpStat, name, err)
	}
	return f.info(path.Base(name), st), nil
}

func (f *FS) Lstat(ctx context.Context, name string) (fsys.Info, error) {
	if err := begin(ctx, fsys.OpLstat, name); err != nil {
		return fsys.Info{}, err
	}
	info, err := f.lstat(name)
	return info, fail(fsys.OpLstat, name, err)
}

func (f *FS) lstat(name string) (fsys.Info, error) {
	st, err := os.Lstat(name)
	if err != nil {
		return fsys.Info{}, err
	}
	info := f.info(path.Base(name), st)
	if info.Mode&fs.ModeSymlink != 0 {
		info.Link, err = os.Readlink(name)
	}
	return info, err
}

func (f *FS) ReadLink(ctx context.Context, name string) (string, error) {
	if err := begin(ctx, fsys.OpReadLink, name); err != nil {
		return "", err
	}
	target, err := os.Readlink(name)
	return target, fail(fsys.OpReadLink, name, err)
}

func (f *FS) Space(ctx context.Context, name string) (fsys.Space, error) {
	if err := begin(ctx, fsys.OpSpace, name); err != nil {
		return fsys.Space{}, err
	}
	var st unix.Statfs_t
	if err := retry(func() error { return unix.Statfs(name, &st) }); err != nil {
		return fsys.Space{}, fail(fsys.OpSpace, name, err)
	}
	size := int64(st.Bsize)
	return fsys.Space{Total: int64(st.Blocks) * size, Free: int64(st.Bavail) * size}, nil
}

func (f *FS) Remove(ctx context.Context, name string) error {
	return do(ctx, fsys.OpRemove, name, func() error { return os.Remove(name) })
}

func (f *FS) Mkdir(ctx context.Context, name string, perm fs.FileMode) error {
	return do(ctx, fsys.OpMkdir, name, func() error { return os.Mkdir(name, perm.Perm()) })
}

func (f *FS) Symlink(ctx context.Context, target, name string) error {
	return do(ctx, fsys.OpSymlink, name, func() error { return os.Symlink(target, name) })
}

func (f *FS) Chmod(ctx context.Context, name string, mode fs.FileMode) error {
	return do(ctx, fsys.OpChmod, name, func() error { return os.Chmod(name, mode) })
}

func (f *FS) Chown(ctx context.Context, name string, uid, gid int) error {
	return do(ctx, fsys.OpChown, name, func() error { return os.Chown(name, uid, gid) })
}

func (f *FS) SetModTime(ctx context.Context, name string, t time.Time) error {
	return do(ctx, fsys.OpSetModTime, name, func() error { return os.Chtimes(name, time.Time{}, t) })
}

func (f *FS) Rename(ctx context.Context, from, to string) error {
	if err := fsys.CheckPath(fsys.OpRename, to); err != nil {
		return err
	}
	return do(ctx, fsys.OpRename, from, func() error { return renameNew(from, to) })
}

func (f *FS) RenameOver(ctx context.Context, from, to string) error {
	if err := fsys.CheckPath(fsys.OpRename, to); err != nil {
		return err
	}
	return do(ctx, fsys.OpRename, from, func() error { return os.Rename(from, to) })
}

func (f *FS) info(name string, st fs.FileInfo) fsys.Info {
	info := fsys.Info{Name: name, Size: st.Size(), Mode: st.Mode(), ModTime: st.ModTime()}
	if sys, ok := st.Sys().(*syscall.Stat_t); ok {
		info.UID, info.GID = int(sys.Uid), int(sys.Gid)
		info.User, info.Group = f.users.name(info.UID), f.groups.name(info.GID)
		const block = 512 // whatever the file system has
		info.Disk = fsys.Disk{Known: true, Used: int64(sys.Blocks) * block, Device: uint64(sys.Dev), Inode: uint64(sys.Ino), Links: uint64(sys.Nlink)}
	}
	return info
}

// names remembers the name of each number, because a lookup reads the user database of the system every time.
type names struct {
	find  func(id string) (string, error)
	known sync.Map
}

func (n *names) name(id int) string {
	if v, ok := n.known.Load(id); ok {
		return v.(string)
	}
	name, err := n.find(strconv.Itoa(id))
	if err != nil {
		name = ""
	}
	n.known.Store(id, name)
	return name
}
