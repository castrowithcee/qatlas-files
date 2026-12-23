package hostinstall

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"regexp"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// shortNames are the links beside the program that start its snippets, on Windows with the ending of the program.
var shortNames = []string{"qsn", "qsnip"}

// seriesProgram is what the short names of another tool of the series lead to: a program beside them with such a name.
var seriesProgram = regexp.MustCompile(`^q[a-z]+$`)

// LinkShortNames makes the short names beside program that are missing or lead nowhere, on Windows also those that lead
// to an older program, and returns those that something else has. It never fails: without the right to write there the
// names stay as they are.
func LinkShortNames(ctx context.Context, files fsys.FS, program string) (taken []string) {
	if device, ok := files.(hardLinker); ok && files.Can(fsys.WindowsNames) {
		for _, short := range shortNames {
			if name := hardName(ctx, device, program, short); name != "" {
				taken = append(taken, name)
			}
		}
		return taken
	}
	real, err := fsys.RealPath(ctx, files, program)
	if err != nil || !files.Can(fsys.CanSymlink) {
		return nil
	}
	for _, short := range shortNames {
		if name := path.Join(path.Dir(program), short); !link(ctx, files, real, name) {
			taken = append(taken, name)
		}
	}
	return taken
}

// link makes name lead to program where it may. It is false where something else has the name.
func link(ctx context.Context, files fsys.FS, program, name string) bool {
	target := path.Base(program)
	if files.Symlink(ctx, target, name) == nil {
		return true
	}
	info, err := files.Lstat(ctx, name)
	if err != nil {
		return true
	}
	if info.Mode&fs.ModeSymlink == 0 {
		return false
	}
	real, err := fsys.RealPath(ctx, files, name)
	if errors.Is(err, fsys.ErrNotExist) {
		return replaceDead(ctx, files, target, name)
	}
	if err != nil || real == program {
		return true
	}
	said, err := files.ReadLink(ctx, name)
	return err == nil && seriesProgram.MatchString(said)
}

// replaceDead puts a new link in place of one that leads nowhere. It moves the entry aside first and looks at what it
// has moved, so that nothing another program puts there in between is deleted.
func replaceDead(ctx context.Context, files fsys.FS, target, name string) bool {
	aside := beside(name, oldSuffix)
	if files.Rename(ctx, name, aside) != nil {
		return true
	}
	info, err := files.Lstat(ctx, aside)
	if err == nil && info.Mode&fs.ModeSymlink != 0 {
		if _, err = fsys.RealPath(ctx, files, aside); errors.Is(err, fsys.ErrNotExist) && files.Remove(ctx, aside) == nil {
			return files.Symlink(ctx, target, name) == nil
		}
	}
	// It is something else by now. It goes back, or stays aside where the name has been taken again.
	_ = files.Rename(ctx, aside, name)
	return false
}
