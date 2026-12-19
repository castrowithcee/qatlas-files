package hostinstall

import (
	"context"
	"errors"
	"io/fs"
	"path"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Kept is the folder with the settings and data of qfiles, which outlive it on a host.
const Kept = "~/.qatlas/files/"

// shortNames are the links beside the program that start its snippets.
var shortNames = []string{"qsn", "qsnip"}

// Remove takes the program, the links to it and its manpage off the host. Settings and data stay.
func Remove(ctx context.Context, files fsys.FS, found Found) error {
	if found.Program == "" {
		return ErrNone
	}
	if err := found.Foreign(); err != nil {
		return err
	}
	ctx, end := fsys.AsOne(ctx)
	defer end()
	rest := linksTo(ctx, files, found)
	if page := manpageOf(found.Program); page != "" {
		rest = append(rest, page)
	}
	if err := fsys.Allow(ctx, files, append([]string{found.Program}, rest...)...); err != nil {
		return err
	}
	if err := files.Remove(ctx, found.Program); err != nil {
		return err
	}
	var errs []error
	for _, name := range rest {
		if err := files.Remove(ctx, name); !errors.Is(err, fsys.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// linksTo are the links that lead nowhere without the program: the one it was called by and its short names.
func linksTo(ctx context.Context, files fsys.FS, found Found) []string {
	var out []string
	names := []string{found.called}
	for _, short := range shortNames {
		names = append(names, path.Join(path.Dir(found.Program), short))
	}
	for _, name := range names {
		info, err := files.Lstat(ctx, name)
		if err != nil || info.Mode&fs.ModeSymlink == 0 {
			continue
		}
		if real, err := fsys.RealPath(ctx, files, name); err == nil && real == found.Program {
			out = append(out, name)
		}
	}
	return out
}
