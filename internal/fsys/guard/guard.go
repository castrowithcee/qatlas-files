// Package guard asks the person before anything changes in the paths of the operating system of a host.
//
// It wraps a way to the files, so that every change goes through it. What counts is where a path leads once its links
// are followed. Commands are not looked at: who runs one that changes files calls fsys.Allow first.
package guard

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// system are the folders a host needs to start and work, on Linux and macOS.
var system = []string{"/bin", "/boot", "/dev", "/efi", "/etc", "/lib", "/lib32", "/lib64", "/libx32", "/proc", "/sbin", "/sys", "/usr",
	"/var/lib/dpkg", "/var/lib/pacman", "/var/lib/rpm",
	"/Library", "/System", "/private/etc", "/private/var/db"}

// windows are the entries of a drive that Windows and its programs need, in the form of fsys.Native. Every drive may hold
// them, since a path says nothing about the one Windows starts from.
var windows = []string{"/$WinREAgent", "/Boot", "/bootmgr", "/EFI", "/Program Files", "/Program Files (x86)", "/ProgramData", "/Recovery",
	"/System Volume Information", "/Windows"}

// short are the beginnings of the second names Windows gives those of them that are too long for old programs.
var short = []string{"/PROGRA~", "/SYSTEM~"}

// open are folders below those that hold the files of people.
var open = []string{"/dev/shm", "/System/Volumes/Data"}

// Root returns the system folder that holds the entry at name, a path without links, or lies in it, or "". The entries directly in "/"
// belong to the system as well, except for a trash.
func Root(name string) string {
	for _, dir := range open {
		if below(name, dir) {
			return ""
		}
	}
	if volume, rest, ok := fsys.Volume(name); ok {
		return rootOnDrive("/"+volume, rest)
	}
	for _, dir := range system {
		if name == dir || below(name, dir) || below(dir, name) {
			return dir
		}
	}
	if path.Dir(name) == "/" && !strings.HasPrefix(name, "/.Trash") {
		return "/"
	}
	return ""
}

// rootOnDrive is Root for the path rest on a drive of Windows. What else lies directly on a drive belongs to people.
func rootOnDrive(drive, rest string) string {
	for _, dir := range windows {
		if strings.EqualFold(rest, dir) || below(rest, dir) {
			return drive + dir
		}
	}
	top, _, _ := strings.Cut(strings.TrimPrefix(rest, "/"), "/")
	for _, begin := range short {
		if len(top) >= len(begin) && strings.EqualFold("/"+top[:len(begin)-1], begin) {
			return drive + "/" + top
		}
	}
	return ""
}

// below ignores case, since the file system of macOS does.
func below(name, dir string) bool {
	return len(name) > len(dir) && name[len(dir)] == '/' && strings.EqualFold(name[:len(dir)], dir)
}

// Question is about a change in a system folder.
type Question struct {
	// Host is empty for this device.
	Host string
	// Path is the entry, with all links followed, and Root the system folder it is in or holds.
	Path, Root string
}

// Answer is what the person says.
type Answer uint8

// The answers.
const (
	No Answer = iota
	// Once allows the rest of the operation in this system folder.
	Once
	// Always allows every change in this system folder of the host until qfiles ends.
	Always
)

// Keeper knows what the person has allowed. It is safe for concurrent use.
type Keeper struct {
	mu     sync.Mutex
	ask    func(context.Context, Question) (Answer, error)
	always map[[2]string]bool
}

// New returns a Keeper. Until Attach it allows nothing in a system folder.
func New() *Keeper {
	return &Keeper{always: map[[2]string]bool{}, ask: func(context.Context, Question) (Answer, error) { return No, nil }}
}

// Attach names who answers questions. It runs outside of the event loop. It comes before the first call of a FS.
func (k *Keeper) Attach(ask func(context.Context, Question) (Answer, error)) { k.ask = ask }

func (k *Keeper) allowed(host, root string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.always[[2]string{host, root}]
}

// FS is files with the questions of k. host is empty for this device.
func (k *Keeper) FS(host string, files fsys.FS) fsys.FS {
	return &guarded{FS: files, keeper: k, host: host, operations: map[*fsys.Operation]*operation{}}
}

type guarded struct {
	fsys.FS
	keeper *Keeper
	host   string

	mu         sync.Mutex
	operations map[*fsys.Operation]*operation
}

// operation is what one operation has found out.
type operation struct {
	// asking lets one question be open at a time.
	asking  sync.Mutex
	answers map[string]Answer

	mu sync.Mutex
	// folders are folders by where they lead, and made what the operation made, which is no link.
	folders map[string]string
	made    map[string]bool
}

func newOperation() *operation {
	return &operation{answers: map[string]Answer{}, folders: map[string]string{}, made: map[string]bool{}}
}

func (g *guarded) operation(ctx context.Context) *operation {
	op := fsys.OperationOf(ctx)
	if op == nil {
		return newOperation()
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	o := g.operations[op]
	if o == nil {
		o = newOperation()
		g.operations[op] = o
		op.After(func() {
			g.mu.Lock()
			defer g.mu.Unlock()
			delete(g.operations, op)
		})
	}
	return o
}

// Allow implements fsys.Asker.
func (g *guarded) Allow(ctx context.Context, name string) error {
	return g.check(ctx, g.operation(ctx), fsys.OpStat, name, false)
}

// check asks about a change of the entry at name, or with follow of what that leads to.
func (g *guarded) check(ctx context.Context, o *operation, op fsys.Op, name string, follow bool) error {
	if err := fsys.CheckPath(op, name); err != nil {
		return err
	}
	real, err := g.resolve(ctx, o, name, follow)
	if errors.Is(err, fsys.ErrNotExist) {
		return nil // the call says so itself
	}
	if err != nil {
		return err
	}
	root := Root(real)
	if root == "" || g.keeper.allowed(g.host, root) {
		return nil
	}
	o.asking.Lock()
	defer o.asking.Unlock()
	answer, known := o.answers[root]
	if !known && fsys.IsQuiet(ctx) {
		return &fsys.Error{Op: op, Path: name, Err: fsys.ErrDeclined}
	}
	if !known && !g.keeper.allowed(g.host, root) {
		if answer, err = g.keeper.ask(ctx, Question{Host: g.host, Path: real, Root: root}); err != nil {
			return &fsys.Error{Op: op, Path: name, Err: err}
		}
		o.answers[root] = answer
		if answer == Always {
			g.keeper.mu.Lock()
			g.keeper.always[[2]string{g.host, root}] = true
			g.keeper.mu.Unlock()
		}
	}
	if answer == No && !g.keeper.allowed(g.host, root) {
		return &fsys.Error{Op: op, Path: name, Err: fsys.ErrDeclined}
	}
	return nil
}

// resolve is where the entry at name lies, or with follow what it leads to.
func (g *guarded) resolve(ctx context.Context, o *operation, name string, follow bool) (string, error) {
	base := path.Base(name)
	if base == ".." || strings.HasSuffix(name, "/") || strings.HasSuffix(name, "/.") {
		return g.realPath(ctx, name)
	}
	dir := name[:len(name)-len(base)]
	o.mu.Lock()
	real, known := o.folders[dir]
	made := o.made[name]
	o.mu.Unlock()
	if !known {
		var err error
		if real, err = g.realPath(ctx, dir); err != nil {
			return "", err
		}
		o.mu.Lock()
		o.folders[dir] = real
		o.mu.Unlock()
	}
	at := path.Join(real, base)
	if !follow || made {
		return at, nil
	}
	return g.realPath(ctx, at)
}

// realPath takes more rights only where those of the user do not do, since those lead to a question as well.
func (g *guarded) realPath(ctx context.Context, name string) (string, error) {
	real, err := fsys.RealPath(fsys.OwnRights(ctx), g.FS, name)
	if errors.Is(err, fsys.ErrPermission) {
		return fsys.RealPath(ctx, g.FS, name)
	}
	return real, err
}

// change runs a call that changes the entries at names once the person allows it.
func (g *guarded) change(ctx context.Context, op fsys.Op, follow bool, call func(o *operation) error, names ...string) error {
	o := g.operation(ctx)
	for _, name := range names {
		if err := g.check(ctx, o, op, name, follow); err != nil {
			return err
		}
	}
	return call(o)
}

// remember notes a new entry.
func (o *operation) remember(name string, err error) error {
	if err == nil {
		o.mu.Lock()
		defer o.mu.Unlock()
		o.made[name] = true
	}
	return err
}

func (g *guarded) Create(ctx context.Context, name string, perm fs.FileMode, content io.Reader) error {
	return g.change(ctx, fsys.OpCreate, false, func(o *operation) error {
		return o.remember(name, g.FS.Create(ctx, name, perm, content))
	}, name)
}

func (g *guarded) Replace(ctx context.Context, name string, content fsys.Content, expected fsys.Version) (info fsys.Info, err error) {
	err = g.change(ctx, fsys.OpReplace, true, func(*operation) (err error) {
		info, err = g.FS.Replace(ctx, name, content, expected)
		return err
	}, name)
	return info, err
}

func (g *guarded) Rename(ctx context.Context, from, to string) error {
	return g.rename(ctx, from, to, g.FS.Rename)
}

func (g *guarded) RenameOver(ctx context.Context, from, to string) error {
	return g.rename(ctx, from, to, g.FS.RenameOver)
}

func (g *guarded) rename(ctx context.Context, from, to string, call func(ctx context.Context, from, to string) error) error {
	return g.change(ctx, fsys.OpRename, false, func(*operation) error { return call(ctx, from, to) }, from, to)
}

func (g *guarded) Remove(ctx context.Context, name string) error {
	return g.change(ctx, fsys.OpRemove, false, func(*operation) error { return g.FS.Remove(ctx, name) }, name)
}

func (g *guarded) Mkdir(ctx context.Context, name string, perm fs.FileMode) error {
	return g.change(ctx, fsys.OpMkdir, false, func(o *operation) error { return o.remember(name, g.FS.Mkdir(ctx, name, perm)) }, name)
}

func (g *guarded) Symlink(ctx context.Context, target, name string) error {
	return g.change(ctx, fsys.OpSymlink, false, func(*operation) error { return g.FS.Symlink(ctx, target, name) }, name)
}

func (g *guarded) Chmod(ctx context.Context, name string, mode fs.FileMode) error {
	return g.change(ctx, fsys.OpChmod, true, func(*operation) error { return g.FS.Chmod(ctx, name, mode) }, name)
}

func (g *guarded) Chown(ctx context.Context, name string, uid, gid int) error {
	return g.change(ctx, fsys.OpChown, true, func(*operation) error { return g.FS.Chown(ctx, name, uid, gid) }, name)
}

func (g *guarded) SetModTime(ctx context.Context, name string, t time.Time) error {
	return g.change(ctx, fsys.OpSetModTime, true, func(*operation) error { return g.FS.SetModTime(ctx, name, t) }, name)
}
