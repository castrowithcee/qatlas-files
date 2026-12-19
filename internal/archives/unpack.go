package archives

import (
	"context"
	"crypto/rand"
	"errors"
	"io/fs"
	"path"
	"slices"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// ErrNoArchive means that the content of a file is no archive.
var ErrNoArchive = errors.New("the file is no archive")

// UnpackSpec says what to unpack.
type UnpackSpec struct {
	Host string
	// Paths are archives. Each goes into a new folder beside it.
	Paths    []string
	Connect  fileops.Connect
	Programs *Programs
	Journal  *fileops.Journal
}

// Unpack unpacks archives. A folder appears under its name only when all of its archive is in it. An entry whose place
// is not allowed stays out, as do devices, pipes and sockets.
type Unpack struct {
	spec UnpackSpec

	mu sync.Mutex
	// made are the new folders by their archives.
	made map[string]string
	// left are folders under a temporary name that could not go.
	left []string
}

// NewUnpack returns the work. Run starts it.
func NewUnpack(s UnpackSpec) *Unpack { return &Unpack{spec: s, made: map[string]string{}} }

// Made are the folders that are there.
func (u *Unpack) Made() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	var out []string
	for _, at := range u.spec.Paths {
		if to := u.made[at]; to != "" {
			out = append(out, to)
		}
	}
	return out
}

// Run is the Run of a job. A run after the first one takes what is still missing.
func (u *Unpack) Run(ctx context.Context, progress *jobs.Progress) error {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	files, err := u.spec.Connect(ctx, u.spec.Host)
	if err != nil {
		return err
	}
	before := u.Made()
	defer func() {
		if made := slices.DeleteFunc(u.Made(), func(at string) bool { return slices.Contains(before, at) }); len(made) > 0 {
			fileops.Host{Name: u.spec.Host, Files: files, Journal: u.spec.Journal}.Created(ctx, made...)
		}
	}()
	for _, at := range slices.Clone(u.left) {
		u.clear(ctx, files, at)
	}
	var open []string
	for _, at := range u.spec.Paths {
		if u.made[at] == "" {
			open = append(open, at)
		}
	}
	for _, at := range open {
		if err := fsys.Allow(ctx, files, folderOf(at)); err != nil {
			return declined(err)
		}
	}
	for _, at := range open {
		progress.Restart()
		r := &unpacking{Unpack: u, files: files, progress: progress, archive: at}
		to, err := r.run(ctx)
		switch {
		case ctx.Err() != nil:
			return context.Cause(ctx)
		case err != nil && (fatal(err) || errors.Is(err, fsys.ErrNoSpace)):
			return declined(err)
		case err != nil:
			progress.Fail(at, err)
		default:
			u.mu.Lock()
			u.made[at] = to
			u.mu.Unlock()
			for _, f := range r.out {
				progress.Fail(f.Path, f.Err)
			}
		}
	}
	return nil
}

// folderOf is where an archive goes, unless that is taken.
func folderOf(at string) string {
	name, _ := archive.Stem(path.Base(at))
	if name == path.Base(at) || fileops.CheckName(name) != fileops.OK {
		name += " unpacked"
	}
	return path.Join(path.Dir(at), name)
}

// unpacking is one archive.
type unpacking struct {
	*Unpack
	files    fsys.FS
	progress *jobs.Progress
	archive  string
	// was is the archive at the start.
	was fsys.Info
	// outer is a folder only the user may look into, and inner the new one in it.
	outer, inner string
	// out are the entries that stay out.
	out []jobs.Failure
}

func (r *unpacking) run(ctx context.Context) (to string, err error) {
	if r.was, err = r.files.Stat(ctx, r.archive); err != nil {
		return "", err
	}
	kind, err := archive.Kind(ctx, r.files, r.archive)
	if err != nil {
		return "", err
	}
	if kind == "" {
		return "", &fsys.Error{Op: fsys.OpOpen, Path: r.archive, Err: ErrNoArchive}
	}
	if r.spec.Host != "" && r.spec.Programs != nil {
		own := fsys.OwnRights(ctx)
		err := r.within(own, func() error {
			done, err := r.onHost(ctx, Format(kind))
			if done && err == nil {
				to, err = r.publish(own)
			}
			return err
		})
		if to != "" || err != nil && !errors.Is(err, fsys.ErrPermission) {
			return to, err
		}
		r.progress.Restart()
	}
	err = r.within(ctx, func() error {
		err := r.through(ctx)
		if err == nil {
			to, err = r.publish(ctx)
		}
		return err
	})
	return to, err
}

// publish gives the new folder its name, unless the archive changed meanwhile.
func (r *unpacking) publish(ctx context.Context) (string, error) {
	now, err := r.files.Stat(ctx, r.archive)
	if err != nil {
		return "", err
	}
	if !now.Version().Same(r.was.Version()) {
		return "", &fsys.Error{Op: fsys.OpRead, Path: r.archive, Kind: fsys.ErrChanged}
	}
	return fileops.PutFolder(ctx, r.files, r.inner, folderOf(r.archive))
}

// within makes the folders, calls do, and takes away what is left of them.
func (r *unpacking) within(ctx context.Context, do func() error) error {
	r.outer = path.Join(path.Dir(r.archive), ".qfiles-"+rand.Text()+".tmp")
	r.inner = path.Join(r.outer, "out")
	if err := r.files.Mkdir(ctx, r.outer, 0o700); err != nil {
		return err
	}
	err := r.files.Mkdir(ctx, r.inner, 0o777)
	if err == nil {
		err = do()
	}
	r.clear(ctx, r.files, r.outer)
	return err
}

// clearTime bounds the end of an unpacking that failed or was stopped, which may have to delete many files.
const clearTime = 2 * time.Minute

// clear deletes the folder at and remembers it where that fails, such as after a lost connection.
func (u *Unpack) clear(ctx context.Context, files fsys.FS, at string) {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), clearTime)
	defer stop()
	u.left = slices.DeleteFunc(u.left, func(old string) bool { return old == at })
	if u.spec.Host != "" && files.Can(fsys.CanRun) {
		// Where this leaves something, the rest goes one by one.
		_, _ = files.Run(ctx, fsys.Command{Args: []string{"rm", "-rf", "--", at}, Dir: "/"})
	}
	if err := clearFolder(ctx, files, at); err != nil && !errors.Is(err, fsys.ErrNotExist) {
		u.left = append(u.left, at)
	}
}

func clearFolder(ctx context.Context, files fsys.FS, at string) error {
	held, err := fsys.Entries(ctx, files, at)
	if err != nil {
		return err
	}
	for name, info := range held {
		one := path.Join(at, name)
		if !info.Mode.IsDir() {
			err = files.Remove(ctx, one)
		} else {
			if info.Mode&0o700 != 0o700 && files.Can(fsys.CanRights) {
				err = files.Chmod(ctx, one, 0o700)
			}
			if err == nil {
				err = clearFolder(ctx, files, one)
			}
		}
		if err != nil {
			return err
		}
	}
	return files.Remove(ctx, at)
}

// plan counts what there is to do.
func (r *unpacking) plan(entries []entry) {
	files, bytes := 0, int64(0)
	for _, e := range entries {
		if !e.info.Mode.IsDir() {
			files++
		}
		bytes += e.size()
	}
	r.progress.Restart()
	r.progress.Plan(files, bytes)
	r.progress.Planned()
}

// special reports whether mode is neither of a file, a folder nor a link.
func special(mode fs.FileMode) bool {
	kind := mode.Type()
	return kind != 0 && kind != fs.ModeDir && kind != fs.ModeSymlink
}
