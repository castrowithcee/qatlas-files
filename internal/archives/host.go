package archives

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

// cleanupTime bounds what follows a packing, also one that was stopped.
const cleanupTime = 10 * time.Second

// onHost lets the host pack with its own programs. It is not done where it lacks one, where the user may not read
// everything, or where the program fails for a reason that qfiles finds out better itself.
func (r *packing) onHost(ctx context.Context) (done bool, err error) {
	if r.spec.Programs == nil {
		return false, nil
	}
	tools, err := r.spec.Programs.of(ctx, r.spec.Host, r.files)
	if err != nil {
		return false, err
	}
	own := fsys.OwnRights(ctx)
	// A folder of its own, since a program that is stopped may leave files of its own beside the archive.
	folder := path.Join(r.spec.Dir, ".qfiles-"+rand.Text()+".tmp")
	temp := path.Join(folder, "archive.tmp") // zip adds an ending to a name without one
	p := tools.program(r.spec.Format, temp)
	if p == nil {
		return false, nil
	}
	// The programs have no more than the rights of the user, so more of them would only find too much.
	found, err := r.scan(own)
	if err != nil {
		return false, err
	}
	if len(found.unread) > 0 || len(found.entries) == 0 || !p.takes(found.entries) {
		return false, nil
	}
	if err := r.files.Mkdir(own, folder, 0o700); err != nil {
		if errors.Is(err, fsys.ErrPermission) {
			err = nil
		}
		return false, err
	}
	r.plan(found)
	done, err = p.run(ctx, r.files, r.progress, fsys.Command{Dir: r.base, Stdin: p.list(found.entries)}, found.entries, r.target)
	if done {
		err = r.files.Rename(own, temp, r.target)
	}
	left := r.remove(own, folder)
	if done && err == nil {
		r.report(found.special)
		return true, nil
	}
	if err == nil {
		err = left
	}
	return false, err
}

// remove deletes the folder of a program with the files in it, also after a stop.
func (r *packing) remove(ctx context.Context, folder string) error {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), cleanupTime)
	defer stop()
	left, err := fsys.Entries(ctx, r.files, folder)
	if err != nil {
		return err
	}
	for name := range left {
		if err := r.files.Remove(ctx, path.Join(folder, name)); err != nil {
			return err
		}
	}
	return r.files.Remove(ctx, folder)
}

// program is a call that packs the names it reads, or that unpacks.
type program struct {
	args []string
	// end stands behind each name, and lead is what a name needs in front.
	end  byte
	lead func(name string) string
	// count reports whether a line is about a new entry, and harmless whether a complaint changes nothing.
	count, harmless func(line string) bool
	// partial is an exit code that is fine when every complaint is harmless.
	partial int
	// mark begins the lines about entries where the program writes them beside its complaints.
	mark string
}

// program returns the call for a format that writes to the file at, or nil.
func (t tools) program(f Format, at string) *program {
	if f == Zip {
		if !t.has("zip") {
			return nil
		}
		return &program{args: []string{"env", "LC_ALL=C.UTF-8", "zip", "-y", "-@", at}, end: '\n',
			lead:  func(string) string { return "./" }, // it drops this itself
			count: func(line string) bool { return strings.HasPrefix(line, "  adding: ") },
			// It leaves out what is gone and ends well.
			harmless: func(line string) bool { return !strings.Contains(line, "zip warning:") }}
	}
	packer := map[Format]string{TarGz: "gzip", TarZst: "zstd"}[f]
	if !t.has("tar") || !t.has(packer) || !t.gnu && !t.bsd {
		return nil
	}
	p := &program{
		args: []string{"env", "LC_ALL=C", "COPYFILE_DISABLE=1", "tar", "-c", "-v", "--no-recursion", "--use-compress-program=" + packer, "--null"},
		// Older ones take such a name in the list for an option.
		lead: func(name string) string {
			if strings.HasPrefix(name, "-") {
				return "./"
			}
			return ""
		},
		mark:     "a ",
		count:    func(string) bool { return true },
		harmless: func(string) bool { return true },
	}
	if t.gnu {
		p.args = append(p.args, "--no-unquote")
		p.partial, p.mark = 1, ""
		p.harmless = func(line string) bool {
			return !strings.HasPrefix(line, "tar: ") || strings.HasSuffix(line, ": file changed as we read it")
		}
	}
	p.args = append(p.args, "-T", "-", "-f", at)
	return p
}

// takes reports whether every name can stand in the list.
func (p *program) takes(entries []entry) bool {
	for _, e := range entries {
		if p.end == '\n' && strings.ContainsAny(e.name, "\n\r") {
			return false
		}
	}
	return true
}

var errDenied = errors.New("the user may not read everything")

// run starts the program with the rest of cmd. It is not ok without an error where qfiles should try it itself. target
// is what a full disk keeps from being there.
func (p *program) run(ctx context.Context, files fsys.FS, progress *jobs.Progress, cmd fsys.Command, entries []entry, target string) (ok bool, err error) {
	inner, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	w := &watch{program: p, progress: progress, entries: entries, stop: stop}
	out, complaints := &lines{take: w.line}, &lines{take: w.complaint}
	cmd.Args, cmd.Stdout, cmd.Stderr = p.args, out, complaints
	code, err := files.Run(inner, cmd)
	out.end()
	complaints.end()
	switch {
	case ctx.Err() != nil:
		return false, context.Cause(ctx)
	case w.full:
		return false, &fsys.Error{Op: fsys.OpCreate, Path: target, Kind: fsys.ErrNoSpace}
	case errors.Is(context.Cause(inner), errDenied), err != nil && noProgram(err):
		return false, nil
	case err != nil:
		return false, err
	case w.bad || code != 0 && code != p.partial:
		return false, nil
	}
	w.finish()
	return true, nil
}

// list are the names as the program reads them.
func (p *program) list(entries []entry) io.Reader {
	var rest []byte
	return reader(func(buf []byte) (int, error) {
		for len(rest) < len(buf) && len(entries) > 0 {
			name := entries[0].name
			rest = append(append(append(rest, p.lead(name)...), name...), p.end)
			entries = entries[1:]
		}
		if len(rest) == 0 {
			return 0, io.EOF
		}
		n := copy(buf, rest)
		rest = rest[n:]
		return n, nil
	})
}

type reader func([]byte) (int, error)

func (r reader) Read(p []byte) (int, error) { return r(p) }

// watch follows the lines of a program. Each one that counts says that the next entry of the list has begun.
type watch struct {
	program  *program
	progress *jobs.Progress
	entries  []entry
	stop     context.CancelCauseFunc

	mu sync.Mutex
	// begun is how many entries have begun. bad says that the archive is not whole, and full that the disk is.
	begun     int
	bad, full bool
}

func (w *watch) line(line string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.program.count(line) || w.begun == len(w.entries) {
		return
	}
	if w.begun > 0 {
		w.done(w.entries[w.begun-1])
	}
	w.progress.Work(w.entries[w.begun].path)
	w.begun++
}

func (w *watch) finish() {
	for _, e := range w.entries[max(w.begun-1, 0):] {
		w.done(e)
	}
}

func (w *watch) done(e entry) {
	w.progress.Add(e.size())
	if !e.info.Mode.IsDir() {
		w.progress.File()
	}
}

func (w *watch) complaint(line string) {
	if w.program.mark != "" && strings.HasPrefix(line, w.program.mark) {
		w.line(line)
		return
	}
	w.mu.Lock()
	full := strings.Contains(line, "No space left") || strings.Contains(line, "Disk quota exceeded") || strings.Contains(line, "disk full")
	w.full = w.full || full
	w.bad = w.bad || !w.program.harmless(line)
	w.mu.Unlock()
	if strings.Contains(line, "Permission denied") && !full {
		w.stop(errDenied) // the rest would only take time
	}
}

// maxLine is how much of a line counts.
const maxLine = 64 << 10

// lines hands on what is written line by line.
type lines struct {
	take func(string)
	rest []byte
}

func (l *lines) Write(p []byte) (int, error) {
	n := len(p)
	for {
		line, rest, whole := bytes.Cut(p, []byte{'\n'})
		l.rest = append(l.rest, line[:min(len(line), maxLine-len(l.rest))]...)
		if !whole {
			return n, nil
		}
		l.take(string(l.rest))
		l.rest, p = l.rest[:0], rest
	}
}

func (l *lines) end() {
	if len(l.rest) > 0 {
		l.take(string(l.rest))
	}
}
