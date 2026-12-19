// Package projects finds the folders someone works in and keeps the pinned ones.
package projects

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// markers are the files that make a folder a project without Git.
var markers = []string{"go.mod", "package.json", "composer.json", "pyproject.toml", "Cargo.toml"}

// Found is the project a folder belongs to.
type Found struct {
	Root string
	// Git says that Root is the root of a working tree.
	Git bool
}

// Find looks for the project dir belongs to: the nearest working tree at or above it, else the nearest folder with one
// of the markers. A marker in the home directory or at the root of the host makes no project.
func Find(ctx context.Context, files fsys.FS, dir string) (Found, bool) {
	var above []string
	for at := path.Clean(dir); ; at = path.Dir(at) {
		above = append(above, at)
		if at == "/" {
			break
		}
	}
	home, err := files.Home(ctx)
	if err != nil {
		home = ""
	}
	// Every look is a round trip on a remote host, so they go out together.
	git, marked := make([]bool, len(above)), make([]bool, len(above))
	var all sync.WaitGroup
	for i, at := range above {
		all.Go(func() { git[i] = isRoot(ctx, files, at) })
		if at != "/" && at != home {
			all.Go(func() { marked[i] = hasMarker(ctx, files, at) })
		}
	}
	all.Wait()
	if i := slices.Index(git, true); i >= 0 {
		return Found{Root: above[i], Git: true}, true
	}
	if i := slices.Index(marked, true); i >= 0 {
		return Found{Root: above[i]}, true
	}
	return Found{}, false
}

// isRoot reports whether dir is the root of a working tree. As for git itself, a folder .git counts only with a HEAD.
// One the user may not read counts too: git then says why.
func isRoot(ctx context.Context, files fsys.FS, dir string) bool {
	info, err := files.Stat(ctx, path.Join(dir, ".git"))
	if err != nil {
		return false
	}
	if !info.Mode.IsDir() {
		return info.Mode.IsRegular()
	}
	_, err = files.Lstat(ctx, path.Join(dir, ".git", "HEAD"))
	return err == nil || errors.Is(err, fsys.ErrPermission)
}

func hasMarker(ctx context.Context, files fsys.FS, dir string) bool {
	for _, name := range markers {
		if info, err := files.Stat(ctx, path.Join(dir, name)); err == nil && info.Mode.IsRegular() {
			return true
		}
	}
	return false
}

// The bounds of the search for repositories.
const (
	repoDepth   = 3
	repoFolders = 5000
	atOnce      = 8
)

// Repos returns the roots of all working trees in root, itself first, then by path. It looks repoDepth folders deep,
// also into folders git ignores, but not into hidden ones, node_modules or links. A folder it cannot read is left out.
func Repos(ctx context.Context, files fsys.FS, root string) ([]string, error) {
	var repos []string
	level, seen := []string{path.Clean(root)}, 0
	for depth := 0; depth <= repoDepth && len(level) > 0; depth++ {
		level = level[:min(len(level), repoFolders-seen)]
		seen += len(level)
		isRepo, below := make([]bool, len(level)), make([][]string, len(level))
		var all sync.WaitGroup
		slots := make(chan struct{}, atOnce)
		for i, dir := range level {
			slots <- struct{}{}
			all.Go(func() {
				defer func() { <-slots }()
				var names []string
				var git bool
				names, git = folders(ctx, files, dir)
				isRepo[i] = git && isRoot(ctx, files, dir)
				for _, name := range names {
					below[i] = append(below[i], path.Join(dir, name))
				}
			})
		}
		all.Wait()
		if err := context.Cause(ctx); err != nil {
			return nil, err
		}
		for i, dir := range level {
			if isRepo[i] {
				repos = append(repos, dir)
			}
		}
		level = slices.Concat(below...)
	}
	slices.Sort(repos)
	return repos, nil
}

// folders returns the folders in dir worth a look, and whether dir holds a .git.
func folders(ctx context.Context, files fsys.FS, dir string) (names []string, git bool) {
	listing, err := files.List(ctx, dir)
	if err != nil {
		return nil, false
	}
	defer func() { _ = listing.Close() }()
	for {
		infos, err := listing.Next(ctx)
		for _, info := range infos {
			switch {
			case info.Name == ".git":
				git = true
			case info.Mode.Type() == fs.ModeDir && !info.Hidden && !strings.HasPrefix(info.Name, ".") && info.Name != "node_modules":
				names = append(names, info.Name)
			}
		}
		if err != nil {
			if !errors.Is(err, io.EOF) {
				return names, git
			}
			slices.Sort(names)
			return names, git
		}
	}
}
