package folder

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
)

// A part of a folder goes to the list when it holds partEntries or after partTime. The list takes one pass over
// all its entries for each part, so small parts would make a large folder slow.
const (
	partEntries = 2000
	partTime    = 100 * time.Millisecond
)

// arrived is the answer to pane.open.
type arrived struct {
	pane *pane
	// asked counts the requests of the pane, those for a link too; only the answer to the last one is of use.
	asked int
	// loc is the place as it was asked for.
	loc   fsys.Location
	place place
	how   step
	files fsys.FS
	me    user
	err   error
}

// place is a folder on a host and the entry to mark there.
type place struct {
	host, dir, mark string
	// archive is the one the folder lies in or is the top of, or "".
	archive string
}

// location of the top of an archive ends with a slash, since without one it would be that of a file.
func (p place) location() fsys.Location {
	loc := fsys.Location{Host: p.host, Path: p.dir}
	if p.archive != "" && p.dir == p.archive {
		loc.Path += "/"
	}
	return loc
}

// resolve connects to the host of loc and finds the folder it names. The folder of a file is returned with the file
// as its mark, but an archive with a slash behind it is a folder.
func resolve(ctx context.Context, connect func(context.Context, string) (fsys.FS, error), loc fsys.Location) (place, fsys.FS, user, error) {
	files, err := connect(ctx, loc.Host)
	if err != nil {
		return place{}, nil, user{}, err
	}
	dir, err := fsys.Absolute(ctx, files, loc.Path)
	if err != nil {
		return place{}, nil, user{}, err
	}
	info, err := files.Stat(ctx, dir)
	if err != nil {
		return place{}, nil, user{}, err
	}
	at := place{host: loc.Host, dir: dir}
	if info.Mode.IsRegular() && strings.HasSuffix(loc.Path, "/") {
		if at.archive, err = opens(ctx, files, dir); err != nil {
			return place{}, nil, user{}, err
		}
	}
	if !info.Mode.IsDir() && at.archive == "" {
		at.dir, at.mark = path.Split(dir)
		at.dir = path.Clean(at.dir)
	}
	if at.archive == "" {
		at.archive = fsys.ArchiveOf(ctx, files, at.dir)
	}
	return at, files, whoami(fsys.Quiet(ctx), files), nil
}

// part is some entries of a folder, the last one with done or err.
type part struct {
	pane  *pane
	read  int
	infos []fsys.Info
	done  bool
	err   error
	more  <-chan part
}

// list reads dir in the background until ctx ends and hands over one part after the other.
func list(ctx context.Context, files fsys.FS, dir string, first part) <-chan part {
	out := make(chan part)
	go func() {
		defer close(out)
		send := func(p part) {
			select {
			case out <- p:
			case <-ctx.Done():
			}
		}
		listing, err := files.List(ctx, dir)
		if err != nil {
			first.err = err
			send(first)
			return
		}
		defer func() { _ = listing.Close() }()
		next, began := first, time.Now()
		for {
			infos, err := listing.Next(ctx)
			next.infos = append(next.infos, infos...)
			if errors.Is(err, io.EOF) {
				next.done = true
			} else {
				next.err = err
			}
			if err != nil {
				send(next)
				return
			}
			if len(next.infos) >= partEntries || time.Since(began) > partTime {
				send(next)
				next, began = first, time.Now()
			}
		}
	}()
	return out
}

// take waits for the next part.
func take(parts <-chan part) tea.Cmd {
	return func() tea.Msg {
		p, ok := <-parts
		if !ok {
			return nil
		}
		p.more = parts
		return p
	}
}

// linkRead says what the link at path leads to.
type linkRead struct {
	pane  *pane
	asked int
	path  string
	mode  fs.FileMode
	// archive says that the file opens as a folder.
	archive bool
	err     error
}

// opens returns name where the file there is an archive that can open, and "" otherwise.
func opens(ctx context.Context, files fsys.FS, name string) (string, error) {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	if fsys.ArchiveOf(ctx, files, name) != "" {
		return "", nil // one in another stays closed
	}
	if kind, err := archive.Kind(ctx, files, name); kind == "" || err != nil {
		return "", err
	}
	return name, nil
}

func follow(ctx context.Context, files fsys.FS, link linkRead) tea.Cmd {
	return func() tea.Msg {
		info, err := files.Stat(ctx, link.path)
		link.mode, link.err = info.Mode, err
		if _, named := archive.Stem(path.Base(link.path)); named && err == nil && info.Mode.IsRegular() {
			var at string
			at, link.err = opens(ctx, files, link.path)
			link.archive = at != ""
		}
		return link
	}
}
