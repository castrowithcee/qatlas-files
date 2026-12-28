package archives

import (
	"context"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
)

// onHost lets the host unpack with its own programs. It is not done where it lacks one, where the program fails, and
// for every archive that a program may treat in another way than qfiles, above all one with an entry that wants to go
// somewhere else.
func (r *unpacking) onHost(ctx context.Context, kind Format) (done bool, err error) {
	tools, err := r.spec.Programs.of(ctx, r.spec.Host, r.files)
	if err != nil {
		return false, err
	}
	own := fsys.OwnRights(ctx)
	var found *listing
	var p *program
	if kind == Zip {
		if !tools.has("unzip") || !r.files.Can(fsys.CanSymlink) {
			return false, nil
		}
		if found, err = r.listZip(ctx); err != nil {
			return false, err
		}
		// It takes brackets in the name of an archive for a pattern.
		at := path.Join(r.outer, "archive.zip")
		if err := r.files.Symlink(own, r.archive, at); err != nil {
			return false, err
		}
		p = unzip(at, r.inner)
	} else {
		if p = tools.untar(kind, "--extract", r.archive, r.inner); p == nil {
			return false, nil
		}
		if found, err = r.listTar(ctx, tools, kind); err != nil {
			return false, err
		}
	}
	if ok, err := found.clean(own, r.files, r.outer); !ok {
		return false, err
	}
	made, err := r.files.Lstat(own, r.inner)
	if err != nil {
		return false, err
	}
	r.plan(found.entries)
	done, err = p.run(ctx, r.files, r.progress, fsys.Command{Dir: r.inner}, found.entries, folderOf(r.archive))
	if !done || !found.top {
		return done, err
	}
	// The archive described the new folder itself, which qfiles takes no notice of.
	if err = r.files.Chmod(own, r.inner, made.Mode&^fs.ModeType); err == nil {
		err = r.files.SetModTime(own, r.inner, time.Now())
	}
	return err == nil, err
}

// unzip is the call that unpacks the archive at into the folder to. It deletes the bits for setuid and setgid itself,
// makes links at its end, and reads a time without a zone as qfiles does.
func unzip(at, to string) *program {
	return &program{
		args: []string{"env", "LC_ALL=C.UTF-8", "TZ=UTC", "UNZIP=", "UNZIPOPT=", "unzip", "-n", at, "-d", to},
		count: func(line string) bool {
			what, _, ok := strings.Cut(strings.TrimLeft(line, " "), ": ")
			return ok && (what == "inflating" || what == "extracting" || what == "creating" || what == "linking")
		},
		harmless: func(string) bool { return true },
	}
}

// untar is the call of tar that lists or extracts an archive, or nil. Neither takes over the owner, setuid or setgid.
func (t tools) untar(kind Format, do, at, to string) *program {
	packer := map[Format]string{TarGz: "gzip", TarZst: "zstd"}[kind]
	if !t.has("tar") || packer != "" && !t.has(packer) || !t.gnu && !t.bsd {
		return nil
	}
	p := &program{count: func(string) bool { return true }, harmless: func(string) bool { return true }}
	if t.gnu {
		p.args = []string{"env", "LC_ALL=C", "TAR_OPTIONS=", "tar", do, "--verbose", "--numeric-owner", "--quoting-style=escape", "--force-local"}
		if packer != "" {
			p.args = append(p.args, "--use-compress-program="+packer)
		}
	} else {
		// It finds out the format itself.
		p.args, p.mark = []string{"env", "LC_ALL=C", "TAR_OPTIONS=", "tar", do, "--verbose", "--numeric-owner"}, "x "
	}
	if to != "" {
		p.args = append(p.args, "--no-same-owner", "--no-same-permissions", "-C", to)
	}
	p.args = append(p.args, "-f", at)
	return p
}

// entries reads the directory of the archive.
func (r *unpacking) entries(ctx context.Context) ([]archive.Entry, error) {
	return archive.New(r.files).Entries(archive.WithProgress(ctx, r.reading), r.archive)
}

// listZip takes the directory of a zip archive, which is small, from qfiles.
func (r *unpacking) listZip(ctx context.Context) (*listing, error) {
	found, err := r.entries(ctx)
	if err != nil {
		return nil, err
	}
	l := newListing(r.archive)
	for _, e := range found {
		if e.Implied {
			continue
		}
		// It may take a backslash for a slash and drops control characters.
		odd := e.Odd || strings.ContainsFunc(e.Name, func(c rune) bool { return c < ' ' || c == 0x7f || c == '\\' })
		if odd || e.Err != nil || special(e.Info.Mode) {
			l.odd = true
			break
		}
		l.add(entry{name: e.Name, info: e.Info}, "")
	}
	return l, nil
}

// listTar lets tar list the archive, which is read whole for that, but on the host.
func (r *unpacking) listTar(ctx context.Context, t tools, kind Format) (*listing, error) {
	l := newListing(r.archive)
	l.gnu = t.gnu
	p := t.untar(kind, "--list", r.archive, "")
	r.progress.Work(r.archive)
	out := &lines{take: l.line}
	code, err := r.files.Run(ctx, fsys.Command{Args: p.args, Dir: "/", Stdout: out})
	out.end()
	if err != nil && !noProgram(err) {
		return nil, err
	}
	l.odd = l.odd || err != nil || code != 0
	return l, nil
}
