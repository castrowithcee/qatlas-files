package hostinstall

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/release"
)

const (
	// changeTime bounds what may no longer be stopped: the exchange of the program and its transitions.
	changeTime = 2 * time.Minute
	// cleanTime bounds the removal of unfinished files.
	cleanTime = 20 * time.Second
	// loadShare is how much of the whole, in percent, the download is.
	loadShare = 40
)

// Names of unfinished files beside the program. They are always the same, so that the next try removes what a lost
// connection has left.
const (
	newSuffix = ".new"
	oldSuffix = ".old"
)

// Install puts a release on the host behind files, where Find has found this state, and runs its transitions there.
// Until everything is in place under another name, nothing changes. A failure after that puts the version from before
// back.
func (s Source) Install(ctx context.Context, files fsys.FS, found Found, version string, p *jobs.Progress) error {
	if err := found.Refusal(); err != nil {
		return err
	}
	p.Step(release.ArchiveNameFor(version, found.System.OS, found.System.Arch), 0)
	load, err := s.load(ctx, found.System, version, func(done, total int64) {
		if total > 0 {
			p.Step(release.ArchiveNameFor(version, found.System.OS, found.System.Arch), int(loadShare*done/total))
		}
	})
	if err != nil {
		return err
	}
	ctx, end := fsys.AsOne(ctx)
	defer end()
	w := &work{files: files, found: found, load: load, program: found.Place(), progress: p}
	w.manpage = manpageOf(w.program)
	defer w.clean(ctx)
	if err := w.prepare(ctx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// From here on only an end brings the host into a known state.
	last, stop := context.WithTimeout(context.WithoutCancel(ctx), changeTime)
	defer stop()
	if err := w.change(last); err != nil {
		return err
	}
	// The new program makes them itself, but it cannot write into a folder of the system.
	for _, name := range LinkShortNames(last, files, w.program) {
		p.Say(name + " stays as it is: something else has that name")
	}
	p.Step(w.program, 100)
	return nil
}

// manpageOf is where the manpage of program lies: <prefix>/share/man/man1 for <prefix>/bin. It is empty for a program
// outside a bin folder.
func manpageOf(program string) string {
	bin := path.Dir(program)
	if path.Base(bin) != "bin" {
		return ""
	}
	return path.Join(path.Dir(bin), release.ManEntry)
}

func beside(name, suffix string) string {
	return path.Join(path.Dir(name), "."+path.Base(name)+suffix)
}

// work is one installation.
type work struct {
	files            fsys.FS
	found            Found
	load             *payload
	program, manpage string
	progress         *jobs.Progress
	// unfinished are the files to remove at the end.
	unfinished []string
}

// prepare brings everything to the host under other names and tries the new program.
func (w *work) prepare(ctx context.Context) error {
	places := []string{w.program}
	if w.manpage != "" {
		places = append(places, w.manpage)
	}
	allowed := slices.Clone(places)
	for _, short := range shortNames {
		allowed = append(allowed, path.Join(path.Dir(w.program), short))
	}
	if err := fsys.Allow(ctx, w.files, allowed...); err != nil {
		return err
	}
	for _, name := range places {
		if err := makeDirs(ctx, w.files, path.Dir(name)); err != nil {
			return err
		}
	}
	perm := fs.FileMode(0o755)
	if w.found.Installed() {
		info, err := w.files.Stat(ctx, w.program)
		if err != nil {
			return err
		}
		perm = info.Mode.Perm() | 0o500
	}
	staged := beside(w.program, newSuffix)
	if err := w.put(ctx, staged, perm, &counted{content: bytes.NewReader(w.load.program), w: w}); err != nil {
		return err
	}
	if said, err := output(ctx, w.files, staged, "version"); err != nil || versionOf(said) != w.load.version {
		return errors.Join(fmt.Errorf("the new program does not run on this host: %q", said), err)
	}
	if w.found.Installed() {
		if err := w.keep(ctx, perm); err != nil {
			return err
		}
	}
	if w.manpage == "" {
		return nil
	}
	return w.put(ctx, beside(w.manpage, newSuffix), 0o644, bytes.NewReader(w.load.manpage))
}

// put makes a file that goes away at the end unless it gets another name.
func (w *work) put(ctx context.Context, name string, perm fs.FileMode, content io.Reader) error {
	if err := w.files.Remove(ctx, name); err != nil && !errors.Is(err, fsys.ErrNotExist) {
		return err
	}
	w.unfinished = append(w.unfinished, name)
	if err := w.files.Create(ctx, name, perm, content); err != nil {
		return err
	}
	// The umask of the host may be a narrow one.
	return w.files.Chmod(ctx, name, perm)
}

// keep makes a second copy of the installed program, on the host itself where the rights of the user do for that.
func (w *work) keep(ctx context.Context, perm fs.FileMode) error {
	old := beside(w.program, oldSuffix)
	if err := w.files.Remove(ctx, old); err != nil && !errors.Is(err, fsys.ErrNotExist) {
		return err
	}
	w.unfinished = append(w.unfinished, old)
	if _, err := output(ctx, w.files, "cp", "-p", w.program, old); err == nil {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	from, err := w.files.Open(ctx, w.program)
	if err != nil {
		return err
	}
	defer func() { _ = from.Close() }()
	info, err := from.Stat(ctx)
	if err != nil {
		return err
	}
	return w.put(ctx, old, perm, io.NewSectionReader(fsys.ReaderAt(ctx, from), 0, info.Size))
}

// change puts the new program in place of the old one in one step and lets it take over the data.
func (w *work) change(ctx context.Context) error {
	staged, back := beside(w.program, newSuffix), w.files.Remove
	var err error
	if w.found.Installed() {
		back = func(ctx context.Context, name string) error {
			return w.files.RenameOver(ctx, beside(name, oldSuffix), name)
		}
		err = w.files.RenameOver(ctx, staged, w.program)
	} else {
		err = w.files.Rename(ctx, staged, w.program)
	}
	if err != nil {
		return err
	}
	args := []string{w.program, "update", release.MigrateCommand}
	if w.found.Installed() {
		args = append(args, w.found.Version)
	}
	if _, err := output(ctx, w.files, args...); err != nil {
		err = fmt.Errorf("%s does not take over the data of this host, which keeps what it had: %w", w.load.version, err)
		if undone := back(ctx, w.program); undone != nil {
			return errors.Join(err, fmt.Errorf("the version from before could not be put back: %w", undone))
		}
		return err
	}
	if w.manpage == "" {
		return nil
	}
	if err := w.files.RenameOver(ctx, beside(w.manpage, newSuffix), w.manpage); err != nil {
		return fmt.Errorf("%s is installed, but not its manpage: %w", w.load.version, err)
	}
	return nil
}

// clean removes the unfinished files, also after the person has stopped the work.
func (w *work) clean(ctx context.Context) {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), cleanTime)
	defer stop()
	for _, name := range w.unfinished {
		_ = w.files.Remove(ctx, name)
	}
}

// makeDirs makes dir with everything above it that is missing.
func makeDirs(ctx context.Context, files fsys.FS, dir string) error {
	if _, err := files.Stat(ctx, dir); !errors.Is(err, fsys.ErrNotExist) || dir == "/" {
		return err
	}
	if err := makeDirs(ctx, files, path.Dir(dir)); err != nil {
		return err
	}
	if err := files.Mkdir(ctx, dir, 0o755); err != nil && !errors.Is(err, fsys.ErrExist) {
		return err
	}
	return nil
}

// counted shows how much of the program has reached the host.
type counted struct {
	content *bytes.Reader
	w       *work
}

func (c *counted) Read(p []byte) (int, error) {
	n, err := c.content.Read(p)
	total := max(c.content.Size(), 1)
	c.w.progress.Step(c.w.program, int(loadShare+(100-loadShare)*(total-int64(c.content.Len()))/total))
	return n, err
}
