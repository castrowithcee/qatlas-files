package archives

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"

	kit "github.com/castrowithcee/qatlas-kit/archive"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// through unpacks with qfiles itself, over the file access, and gives the new folder its name.
func (r *unpacking) through(ctx context.Context) (to string, err error) {
	f, err := r.files.Open(ctx, r.archive)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	opts := archive.Options()
	opts.Progress = r.reading
	in, err := kit.Read(ctx, archive.File(f), opts)
	if err != nil {
		if ctx.Err() != nil {
			return "", context.Cause(ctx)
		}
		return "", archive.Translate(fsys.OpList, r.archive, err)
	}
	stage := &stage{unpacking: r}
	planned := false
	var last kit.Progress
	// The name only has to pass the kit, and Another keeps it from looking: stage takes the name of folderOf.
	made, err := in.Unpack(ctx, stage, "out", kit.UnpackOptions{OutsideLinks: true, Another: func(int) string { return "" },
		Progress: func(p kit.Progress) {
			if !planned {
				planned = true
				r.expect(p.TotalFiles, p.TotalBytes)
			}
			if p.Entry != last.Entry {
				r.progress.Work(path.Join(r.archive, p.Entry))
			}
			advance(r.progress, last, p)
			last = p
		}})
	switch {
	case ctx.Err() != nil:
		return "", context.Cause(ctx)
	case err != nil:
		return "", r.failure(err)
	}
	if !planned {
		r.expect(0, 0) // the archive holds only folders
	}
	for _, left := range made.Left {
		// A later entry of the same name replaces an earlier one, as with tar, and that is no failure.
		if !errors.Is(left.Err, kit.ErrReplaced) {
			r.out = append(r.out, r.leftOut(left))
		}
	}
	return stage.to, nil
}

// reading reports how far the archive is read, which takes long for a packed tar.
func (r *unpacking) reading(done, total int64) {
	r.progress.Step(r.archive, int(100*done/max(total, 1)))
}

func (r *unpacking) expect(files int, bytes int64) {
	r.progress.Restart()
	r.progress.Plan(files, bytes)
	r.progress.Planned()
}

// failure is err of the kit as the job tells it.
func (r *unpacking) failure(err error) error {
	var own stageError
	if errors.As(err, &own) {
		return own.error
	}
	at, op := r.archive, fsys.OpRead
	if name, ok := archive.Named(err); ok {
		at = path.Join(r.archive, name)
	}
	if errors.Is(err, archive.ErrEncrypted) || errors.Is(err, archive.ErrUnsafe) {
		op = fsys.OpOpen
	}
	return archive.Translate(op, at, err)
}

// leftOut is an entry that is not in the new folder.
func (r *unpacking) leftOut(left kit.Left) jobs.Failure {
	at := path.Join(r.archive, left.Name)
	var own stageError
	switch {
	case errors.As(left.Err, &own):
		return jobs.Failure{Path: at, Err: own.error}
	case errors.Is(left.Err, kit.ErrSpecial):
		return jobs.Failure{Path: at, Err: &fsys.Error{Op: fsys.OpOpen, Path: at, Err: fileops.ErrSpecial}}
	case errors.Is(left.Err, kit.ErrName):
		why := left.Err
		for one := range strings.SplitSeq(left.Name, "/") {
			if err := fsys.WindowsName(one); err != nil {
				why = err
				break
			}
		}
		return jobs.Failure{Path: at, Err: &fsys.Error{Op: fsys.OpCreate, Path: path.Join(r.inner, left.Name), Kind: fsys.ErrInvalid, Err: why}}
	}
	return jobs.Failure{Path: at, Err: archive.Translate(fsys.OpOpen, at, left.Err)}
}

// stage is the folder inner, which within has made and takes away, as the kit unpacks into it.
type stage struct {
	*unpacking
	// to is the new folder once it has its name.
	to string
}

// stageError keeps the kit from taking err for a reason to leave a link out, or with is makes it one.
type stageError struct {
	error
	is error
}

func (e stageError) Is(target error) bool { return target == e.is }

func (s *stage) place(name string) string { return path.Join(s.inner, name) }

func (s *stage) WindowsNames() bool { return s.files.Can(fsys.WindowsNames) }

// Lstat is not asked, as the folder gets a free name in Publish.
func (s *stage) Lstat(context.Context, string) (kit.Info, error) { return kit.Info{}, fs.ErrNotExist }

func (s *stage) Stage(context.Context) (kit.Stage, error) { return s, nil }

func (s *stage) Mkdir(ctx context.Context, name string, perm fs.FileMode) error {
	return s.files.Mkdir(ctx, s.place(name), perm)
}

func (s *stage) Create(ctx context.Context, name string, perm fs.FileMode, content io.Reader) error {
	return s.files.Create(ctx, s.place(name), perm, content)
}

func (s *stage) Open(ctx context.Context, name string) (kit.File, error) {
	f, err := s.files.Open(ctx, s.place(name))
	if err != nil {
		return nil, err
	}
	return archive.File(f), nil
}

func (s *stage) Symlink(ctx context.Context, target, name string) error {
	err := s.files.Symlink(ctx, target, s.place(name))
	switch {
	case err == nil:
		return nil
	// Windows lets not everybody make links, and none that begins with "/". The rest is of use without them.
	case s.WindowsNames() && (errors.Is(err, fsys.ErrPermission) || errors.Is(err, fsys.ErrInvalid)):
		return stageError{err, fs.ErrPermission}
	}
	return stageError{error: err}
}

func (s *stage) SetModTime(ctx context.Context, name string, t time.Time) error {
	return s.files.SetModTime(ctx, s.place(name), t)
}

// Restrict gives a folder exactly perm, and takes from a file what perm does not hold.
func (s *stage) Restrict(ctx context.Context, name string, perm fs.FileMode) error {
	if !s.files.Can(fsys.CanRights) {
		return nil
	}
	info, err := s.files.Lstat(ctx, s.place(name))
	if err != nil {
		return err
	}
	if !info.Mode.IsDir() {
		perm &= info.Mode.Perm()
	}
	return s.files.Chmod(ctx, s.place(name), perm)
}

func (s *stage) Publish(ctx context.Context, _ string) (err error) {
	s.to, err = s.publish(ctx)
	return err
}

func (s *stage) PublishFile(context.Context, string, string) error { return errors.ErrUnsupported }

// Discard is left to within, which also serves the programs of a host.
func (s *stage) Discard(context.Context) error { return nil }
