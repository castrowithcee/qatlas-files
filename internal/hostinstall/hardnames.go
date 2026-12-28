package hostinstall

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-kit/fileretry"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/release"
)

// Windows makes symlinks only for some users, so there the short names are hard links to the program. After an update
// one still leads to the program from before and has to follow. A script instead would let cmd.exe read the arguments a
// second time and ask about the batch job on ctrl+c.

const (
	module = "github.com/" + release.Repository
	// seriesModule begins the module of every tool of the series.
	seriesModule = "github.com/castrowithcee/qatlas-"
)

// scriptEndings are what a shell of Windows also starts under a name without an ending.
var scriptEndings = []string{".com", ".bat", ".cmd", ".ps1"}

// hardLinker is the way to a device that has hard links.
type hardLinker interface {
	fsys.FS
	Link(ctx context.Context, from, name string) error
	SameFile(ctx context.Context, a, b string) (bool, error)
}

// hardName makes short beside program lead to it where it may. It returns what else has the name, or "".
func hardName(ctx context.Context, files hardLinker, program, short string) (taken string) {
	bare := path.Join(path.Dir(program), short)
	name := bare + path.Ext(program)
	if _, err := files.Lstat(ctx, name); errors.Is(err, fsys.ErrNotExist) {
		for _, ending := range scriptEndings {
			if _, err := files.Lstat(ctx, bare+ending); err == nil {
				return bare + ending
			}
		}
		_ = files.Link(ctx, program, name)
		return ""
	}
	switch made := moduleOf(ctx, files, name); {
	case made == module:
		if same, err := files.SameFile(ctx, program, name); err == nil && !same {
			follow(ctx, files, program, short, name)
		}
	case !strings.HasPrefix(made, seriesModule):
		return name
	}
	return ""
}

// follow puts a new link in place of one to an older program. That one may run, so it moves aside, under a name that
// selfupdate.CleanupLeftovers removes later. Whatever fails, the name goes on starting what it did.
func follow(ctx context.Context, files hardLinker, program, short, name string) {
	aside := fmt.Sprintf("%s.old-%s-%d", program, short, time.Now().UnixNano())
	if move(ctx, files, name, aside) != nil {
		return
	}
	// Another program may have taken the name since the look at it.
	if moduleOf(ctx, files, aside) != module || files.Link(ctx, program, name) != nil {
		_ = move(ctx, files, aside, name)
		return
	}
	_ = files.Remove(ctx, aside)
}

// move renames a file, also where a virus scanner has it open for a moment.
func move(ctx context.Context, files fsys.FS, from, to string) error {
	return fileretry.Do(func() error { return files.Rename(ctx, from, to) }, fileretry.Options{Transient: fileretry.Transient})
}

// moduleOf is the Go module that the program name was built from, or "" for any other file.
func moduleOf(ctx context.Context, files fsys.FS, name string) string {
	f, err := files.Open(ctx, name)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	info, err := buildinfo.Read(fsys.ReaderAt(ctx, f))
	if err != nil {
		return ""
	}
	return info.Main.Path
}
