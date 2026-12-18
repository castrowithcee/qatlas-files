package archives

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// Why there is no archive beside the errors of fsys.
var (
	// ErrIncomplete means that something could not be read. The job names it.
	ErrIncomplete = errors.New("no archive was made, because something could not be read")
	ErrNothing    = errors.New("nothing here can go into an archive")
)

// PackSpec says what to pack.
type PackSpec struct {
	Host string
	// Paths are the entries. Their names in the archive count from the deepest folder that holds all of them.
	Paths []string
	// Dir and Name are where the archive goes. The name has its ending.
	Dir, Name string
	Format    Format
	Connect   fileops.Connect
	Programs  *Programs
	Journal   *fileops.Journal
}

// Pack makes an archive. Links stay links, and sockets, pipes and devices stay out. The archive appears under its name
// only when it is complete, and never in place of something else.
type Pack struct {
	spec  PackSpec
	roots []string
	base  string

	mu   sync.Mutex
	made bool
}

// NewPack returns the work. Run starts it.
func NewPack(s PackSpec) *Pack {
	p := &Pack{spec: s}
	paths := slices.Clone(s.Paths)
	slices.Sort(paths)
	for _, one := range slices.Compact(paths) {
		if !slices.ContainsFunc(p.roots, func(dir string) bool { return inside(one, dir) }) {
			p.roots = append(p.roots, one)
		}
	}
	for i, one := range p.roots {
		dir := path.Dir(one)
		if i == 0 {
			p.base = dir
		}
		for !inside(dir, p.base) {
			p.base = path.Dir(p.base)
		}
	}
	return p
}

func inside(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, strings.TrimSuffix(dir, "/")+"/")
}

// Made is the path of the archive once it is there, and "" before.
func (p *Pack) Made() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.made {
		return ""
	}
	return path.Join(p.spec.Dir, p.spec.Name)
}

// Run is the Run of a job.
func (p *Pack) Run(ctx context.Context, progress *jobs.Progress) error {
	if p.Made() != "" {
		return nil // an earlier run made it and named what stays out
	}
	ctx, end := fsys.AsOne(ctx)
	defer end()
	files, err := p.spec.Connect(ctx, p.spec.Host)
	if err != nil {
		return err
	}
	r := &packing{Pack: p, files: files, progress: progress, target: path.Join(p.spec.Dir, p.spec.Name)}
	if err := r.free(ctx); err != nil {
		return err
	}
	if err := fsys.Allow(ctx, files, r.target); err != nil {
		return declined(err)
	}
	done := false
	if p.spec.Host != "" {
		done, err = r.onHost(ctx)
	}
	if err == nil && !done {
		progress.Restart()
		err = r.through(ctx)
	}
	if err != nil {
		return declined(err)
	}
	fileops.Host{Name: p.spec.Host, Files: files, Journal: p.spec.Journal}.Created(ctx, r.target)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.made = true
	return nil
}

// declined ends a job as the person wants it where err is a no to a question.
func declined(err error) error {
	if errors.Is(err, fsys.ErrDeclined) {
		return errors.Join(jobs.ErrStopped, err)
	}
	return err
}

// packing is one Run of a Pack.
type packing struct {
	*Pack
	files    fsys.FS
	progress *jobs.Progress
	target   string
}

// free looks whether the name is free, so that nobody waits for an archive that has no place.
func (r *packing) free(ctx context.Context) error {
	_, err := r.files.Lstat(ctx, r.target)
	if err == nil {
		return &fsys.Error{Op: fsys.OpCreate, Path: r.target, Kind: fsys.ErrExist}
	}
	if errors.Is(err, fsys.ErrNotExist) {
		return nil
	}
	return err
}

// plan counts what there is to do.
func (r *packing) plan(f found) {
	files, bytes := 0, int64(0)
	for _, e := range f.entries {
		if !e.info.Mode.IsDir() {
			files++
		}
		bytes += e.size()
	}
	r.progress.Plan(files, bytes)
	r.progress.Planned()
}

// report names what is not in the archive.
func (r *packing) report(left []jobs.Failure) {
	for _, f := range left {
		r.progress.Fail(f.Path, f.Err)
	}
}

// entry is one thing to pack.
type entry struct {
	path string
	// name is the path in the archive.
	name string
	info fsys.Info
}

func (e entry) size() int64 {
	if e.info.Mode.IsRegular() {
		return e.info.Size
	}
	return 0
}

// found is what a scan has found.
type found struct {
	entries []entry
	// special are the entries that stay out, and unread those that could not be read.
	special, unread []jobs.Failure
}

// parallel is how many folders are read at once, so that small ones do not wait for each answer of a distant host.
const parallel = 8

// scanner reads trees.
type scanner struct {
	files   fsys.FS
	base    string
	folders sync.WaitGroup
	room    chan struct{}

	mu sync.Mutex
	found
}

// scan reads the trees below the chosen entries, a folder before what it holds. It happens before anything is written,
// so the archive never holds itself.
func (r *packing) scan(ctx context.Context) (found, error) {
	s := &scanner{files: r.files, base: r.base, room: make(chan struct{}, parallel)}
	for _, name := range r.roots {
		info, err := r.files.Lstat(ctx, name)
		if err != nil {
			s.miss(name, err)
			continue
		}
		s.visit(ctx, name, info)
	}
	s.folders.Wait()
	if ctx.Err() != nil {
		return found{}, context.Cause(ctx)
	}
	for _, f := range s.unread {
		if fatal(f.Err) {
			return found{}, f.Err
		}
	}
	slices.SortFunc(s.entries, func(a, b entry) int { return compare(a.path, b.path) })
	byPath := func(a, b jobs.Failure) int { return compare(a.Path, b.Path) }
	slices.SortFunc(s.special, byPath)
	slices.SortFunc(s.unread, byPath)
	return s.found, nil
}

func (s *scanner) miss(name string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unread = append(s.unread, jobs.Failure{Path: name, Err: err})
}

func (s *scanner) visit(ctx context.Context, name string, info fsys.Info) {
	s.mu.Lock()
	if kind := info.Mode.Type(); kind == 0 || kind == fs.ModeDir || kind == fs.ModeSymlink {
		s.entries = append(s.entries, entry{name, strings.TrimPrefix(strings.TrimPrefix(name, s.base), "/"), info})
	} else {
		s.special = append(s.special, jobs.Failure{Path: name, Err: &fsys.Error{Op: fsys.OpOpen, Path: name, Err: fileops.ErrSpecial}})
	}
	s.mu.Unlock()
	if !info.Mode.IsDir() {
		return
	}
	s.folders.Go(func() {
		s.room <- struct{}{}
		kids, err := fsys.Entries(ctx, s.files, name)
		<-s.room
		if err != nil {
			s.miss(name, err)
			return
		}
		for kid, info := range kids {
			s.visit(ctx, path.Join(name, kid), info)
		}
	})
}

// compare puts a folder right before what it holds.
func compare(a, b string) int {
	return cmp.Compare(strings.ReplaceAll(a, "/", "\x00"), strings.ReplaceAll(b, "/", "\x00"))
}

// fatal reports whether everything after err would fail just the same.
func fatal(err error) bool {
	return errors.Is(err, fsys.ErrDisconnected) || errors.Is(err, fsys.ErrDeclined)
}
