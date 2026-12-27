package archives

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"path"
	"strings"
	"sync"

	kit "github.com/castrowithcee/qatlas-kit/archive"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// through packs with qfiles itself, over the file access.
func (r *packing) through(ctx context.Context) error {
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	from := &source{files: r.files, base: r.base, stop: stop, links: map[string]error{}}
	names := make([]string, len(r.roots))
	for i, root := range r.roots {
		if names[i] = strings.TrimPrefix(strings.TrimPrefix(root, r.base), "/"); names[i] == "" {
			names[i] = "."
		}
	}
	to := &target{files: r.files, at: r.target}
	// The name only has to pass the kit: target knows where the archive goes, and the file access what may be there.
	// Packing has no limits of its own.
	out, err := kit.Pack(ctx, from, names, to, "archive", kit.PackOptions{Format: string(r.spec.Format),
		Compressions: []kit.Compression{archive.Zstd}, MaxEntries: math.MaxInt, MaxBytes: math.MaxInt64, Progress: r.follow()})
	for _, left := range out.Left {
		at := from.at(left.Name)
		r.progress.Fail(at, &fsys.Error{Op: fsys.OpOpen, Path: at, Err: fileops.ErrSpecial})
	}
	for _, left := range out.Unread {
		at := from.at(left.Name)
		r.progress.Fail(at, from.unread(at, left.Err))
	}
	switch {
	case to.made:
		return nil // also where a stop came after it
	case ctx.Err() != nil:
		return context.Cause(ctx)
	case errors.Is(err, kit.ErrIncomplete):
		return ErrIncomplete
	case errors.Is(err, kit.ErrNothing):
		return ErrNothing
	case err != nil:
		return archive.Translate(fsys.OpCreate, r.target, err)
	}
	return nil
}

// follow hands the progress of the kit on to the job.
func (r *packing) follow() func(kit.Progress) {
	var last kit.Progress
	planned := false
	return func(p kit.Progress) {
		if !planned {
			planned = true
			r.progress.Plan(p.TotalFiles, p.TotalBytes)
			r.progress.Planned()
		}
		if p.Entry != last.Entry {
			r.progress.Work(path.Join(r.base, p.Entry))
		}
		advance(r.progress, last, p)
		last = p
	}
}

// advance counts what is done since last.
func advance(progress *jobs.Progress, last, now kit.Progress) {
	if n := now.Bytes - last.Bytes; n != 0 {
		progress.Add(n)
	}
	for range now.Files - last.Files {
		progress.File()
	}
}

// source is the folder base of a host as the kit packs it. A failure after which everything else would fail as well
// stops the packing.
type source struct {
	files fsys.FS
	base  string
	stop  context.CancelCauseFunc
	// links are the links whose target could not be read. The kit reads one folder at a time under mu.
	mu    sync.Mutex
	links map[string]error
}

func (s *source) at(name string) string { return path.Join(s.base, name) }

func (s *source) check(err error) error {
	if err != nil && err != io.EOF && fatal(err) {
		s.stop(err)
	}
	return err
}

// unread is why the entry at could not be read, as the file access says it.
func (s *source) unread(at string, err error) error {
	if link := s.links[at]; link != nil {
		return link
	}
	if errors.Is(err, kit.ErrChanged) {
		return &fsys.Error{Op: fsys.OpRead, Path: at, Kind: fsys.ErrChanged}
	}
	return err
}

// describe adds the target of a link where the file access has not told it.
func (s *source) describe(ctx context.Context, at string, info fsys.Info) kit.Info {
	if info.Mode.Type() == fs.ModeSymlink && info.Link == "" {
		var err error
		if info.Link, err = s.files.ReadLink(ctx, at); s.check(err) != nil {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.links[at] = err
		}
	}
	return archive.ToKit(info)
}

func (s *source) Lstat(ctx context.Context, name string) (kit.Info, error) {
	info, err := s.files.Lstat(ctx, s.at(name))
	if err != nil {
		return kit.Info{}, s.check(err)
	}
	return s.describe(ctx, s.at(name), info), nil
}

func (s *source) List(ctx context.Context, name string) ([]kit.Info, error) {
	kids, err := fsys.Entries(ctx, s.files, s.at(name))
	if err != nil {
		return nil, s.check(err)
	}
	out := make([]kit.Info, 0, len(kids))
	for kid, info := range kids {
		info.Name = kid
		out = append(out, s.describe(ctx, path.Join(s.at(name), kid), info))
	}
	return out, nil
}

func (s *source) Open(ctx context.Context, name string) (kit.File, error) {
	f, err := s.files.Open(ctx, s.at(name))
	if err != nil {
		return nil, s.check(err)
	}
	return archive.File(checked{f, s}), nil
}

type checked struct {
	fsys.File
	from *source
}

func (c checked) ReadAt(ctx context.Context, p []byte, off int64) (int, error) {
	n, err := c.File.ReadAt(ctx, p, off)
	return n, c.from.check(err)
}

func (c checked) Stat(ctx context.Context) (fsys.Info, error) {
	info, err := c.File.Stat(ctx)
	return info, c.from.check(err)
}

// target is the one file the new archive becomes. fsys.Create already lets it appear only when it is complete and never
// in place of something else, so there is no folder on the way.
type target struct {
	files fsys.FS
	at    string
	made  bool
}

// WindowsNames is left to the file access, which checks the name it creates.
func (t *target) WindowsNames() bool { return false }

// Lstat finds nothing, as packing.free has looked already.
func (t *target) Lstat(context.Context, string) (kit.Info, error) { return kit.Info{}, fs.ErrNotExist }

func (t *target) Stage(context.Context) (kit.Stage, error) { return packStage{target: t}, nil }

// packStage is only asked to create the file, to publish it and to discard.
type packStage struct {
	kit.Stage
	*target
}

func (s packStage) Create(ctx context.Context, _ string, perm fs.FileMode, content io.Reader) error {
	err := s.files.Create(ctx, s.at, perm, content)
	s.made = err == nil
	return err
}

func (s packStage) PublishFile(context.Context, string, string) error { return nil }

func (s packStage) Discard(context.Context) error { return nil }
