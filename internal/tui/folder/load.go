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
	place place
	how   step
	files fsys.FS
	me    user
	err   error
}

// place is a folder on a host and the entry to mark there.
type place struct {
	host, dir, mark string
}

func (p place) location() fsys.Location { return fsys.Location{Host: p.host, Path: p.dir} }

// resolve connects to the host of loc and finds the folder it names. The folder of a file is returned with the file
// as its mark.
func resolve(ctx context.Context, connect func(context.Context, string) (fsys.FS, error), loc fsys.Location) (place, fsys.FS, user, error) {
	files, err := connect(ctx, loc.Host)
	if err != nil {
		return place{}, nil, user{}, err
	}
	dir, err := absolute(ctx, files, loc.Path)
	if err != nil {
		return place{}, nil, user{}, err
	}
	info, err := files.Stat(ctx, dir)
	if err != nil {
		return place{}, nil, user{}, err
	}
	at := place{host: loc.Host, dir: dir}
	if !info.Mode.IsDir() {
		at.dir, at.mark = path.Split(dir)
		at.dir = path.Clean(at.dir)
	}
	return at, files, whoami(ctx, files), nil
}

// absolute reads a path relative to the home of the user, with or without "~".
func absolute(ctx context.Context, files fsys.FS, name string) (string, error) {
	if strings.HasPrefix(name, "/") {
		return path.Clean(name), nil
	}
	home, err := files.Home(ctx)
	if err != nil {
		return "", err
	}
	if rest, ok := strings.CutPrefix(name, "~"); ok && (rest == "" || rest[0] == '/') {
		name = rest
	}
	return path.Join(home, name), nil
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
	err   error
}

func follow(ctx context.Context, files fsys.FS, link linkRead) tea.Cmd {
	return func() tea.Msg {
		info, err := files.Stat(ctx, link.path)
		link.mode, link.err = info.Mode, err
		return link
	}
}
