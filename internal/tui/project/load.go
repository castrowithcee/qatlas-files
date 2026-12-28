package project

import (
	"context"
	"iter"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/projects"
)

const (
	// readTime bounds everything that only reads, and changeTime a change. A commit may run as long as its hooks.
	readTime   = time.Minute
	changeTime = 5 * time.Minute
	// atOnce is how many repositories are asked at the same time.
	atOnce = 4
)

// repo is a repository of the project.
type repo struct {
	root, name string
	work       git.Work
	// err is why git says nothing about it.
	err error
}

// looked brings the repositories of the project.
type looked struct {
	read int
	// path is the absolute one of the project, "" where the host cannot be reached.
	path  string
	files fsys.FS
	repos []repo
	err   error
}

// Reload implements tui.Worker. The list stays usable meanwhile.
func (t *Tab) Reload() tea.Cmd {
	t.reads++
	t.loading = true
	read, at, connect := t.reads, t.at, t.area.Connect
	return t.area.shell.For(t, func() tea.Msg {
		ctx, stop := context.WithTimeout(fsys.OwnRights(t.ctx), readTime)
		defer stop()
		ctx, end := fsys.AsOne(ctx)
		defer end()
		files, err := connect(ctx, at.Host)
		if err != nil {
			return looked{read: read, err: err}
		}
		root, err := fsys.Absolute(ctx, files, at.Path)
		if err != nil {
			return looked{read: read, err: err}
		}
		repos, err := lookAt(ctx, files, root)
		return looked{read: read, path: root, files: files, repos: repos, err: err}
	})
}

func lookAt(ctx context.Context, files fsys.FS, root string) ([]repo, error) {
	if _, err := files.Stat(ctx, root); err != nil {
		return nil, err
	}
	roots, err := projects.Repos(ctx, files, root)
	if err != nil {
		return nil, err
	}
	if len(roots) == 0 {
		// The folder itself may lie in a repository.
		if found, ok := projects.Find(ctx, files, root); ok && found.Git {
			roots = []string{found.Root}
		}
	}
	out := make([]repo, len(roots))
	var all sync.WaitGroup
	slots := make(chan struct{}, atOnce)
	for i, at := range roots {
		slots <- struct{}{}
		all.Go(func() {
			defer func() { <-slots }()
			name := strings.TrimPrefix(strings.TrimPrefix(at, root), "/")
			if name == "" || strings.HasPrefix(name, "/") || at == root {
				name = path.Base(at)
			}
			out[i] = repo{root: at, name: name}
			out[i].work, out[i].err = git.Look(ctx, files, at)
		})
	}
	all.Wait()
	return out, context.Cause(ctx)
}

// side is the part of the changes of a repository an entry stands in.
type side uint8

const (
	conflicts side = iota
	staged
	changed
	untracked
	sides
)

var sideTexts = [sides]kit.TextID{textConflicts, textStaged, textChanged, textUntracked}

func (s side) holds(c git.Change) bool {
	switch s {
	case conflicts:
		return c.Unmerged
	case staged:
		return c.Staged()
	case changed:
		return c.Tree != git.Same
	}
	return c.Untracked
}

// entry is a row of the list.
type entry struct {
	repo   int
	side   side
	change git.Change
}

// letter names the kind of the change.
func (e entry) letter() string {
	switch {
	case e.change.Unmerged:
		return "!"
	case e.change.Untracked:
		return "+"
	case e.side == staged:
		return string(rune(e.change.Index))
	}
	return string(rune(e.change.Tree))
}

// cells are the kind of the change with the name, and then the folder or the old path of a renamed file. A repository of
// its own ends with a slash.
func (e entry) cells() []string {
	dir, name := path.Split(strings.TrimSuffix(e.change.Path, "/"))
	if e.change.Submodule || strings.HasSuffix(e.change.Path, "/") {
		name += "/"
	}
	where := strings.TrimSuffix(dir, "/")
	if kind := e.change.Tree; e.change.From != "" && (e.side == staged || kind == git.Renamed || kind == git.Copied) {
		where = strings.TrimSpace(where + " ← " + e.change.From)
	}
	return []string{e.letter() + " " + name, where}
}

// tone is the colour for the first cell.
func tone(cell string) kit.TextStyle {
	switch letter, _, _ := strings.Cut(cell, " "); letter {
	case "!", string(rune(git.Deleted)):
		return kit.StyleFail
	case "+", string(rune(git.Added)), string(rune(git.Copied)):
		return kit.StyleOK
	}
	return kit.StyleWarn
}

// fill shows the repositories in the list. The ID of an entry names what it is, so the mark stays on it.
func (t *Tab) fill() {
	if t.broken != nil {
		return
	}
	t.entries = map[kit.ItemID]entry{}
	var groups []kit.ListGroup
	var items []kit.ListItem
	for i, r := range t.repos {
		head := headOf(r)
		groups = append(groups, kit.ListGroup{Key: head, Title: t.headline(r), Keep: true})
		for s := range sides {
			key, n := head+" "+strconv.Itoa(int(s)), 0
			for _, c := range r.work.Changes {
				if !s.holds(c) {
					continue
				}
				e := entry{i, s, c}
				id := idOf(r, s, c.Path)
				t.entries[id] = e
				items = append(items, kit.ListItem{ID: id, Group: key, Cells: e.cells(), SearchText: c.Path})
				n++
			}
			if n > 0 {
				groups = append(groups, kit.ListGroup{Key: key, Title: t.text(sideTexts[s], n)})
			}
		}
	}
	if t.broken = t.list.SetGroups(groups); t.broken == nil {
		t.broken = t.list.SetItems(items)
	}
}

// headline says how a repository stands.
func (t *Tab) headline(r repo) string {
	if r.err != nil {
		return r.name + "  " + t.text(textNoStatus)
	}
	w := r.work
	out := r.name + "  " + w.Branch
	if w.Ahead > 0 {
		out += " ↑" + strconv.Itoa(w.Ahead)
	}
	if w.Behind > 0 {
		out += " ↓" + strconv.Itoa(w.Behind)
	}
	switch {
	case w.Merging:
		out += "  " + t.text(textMerging)
	case w.Commit == "":
		out += "  " + t.text(textUnborn)
	case w.Upstream == "" && !w.Detached:
		out += "  " + t.text(textNoUpstream)
	}
	if len(w.Changes) == 0 {
		out += "  " + t.text(textClean)
	}
	return out
}

// heirs are the entries the mark may go to once the marked one is gone, the best first: itself, its neighbours in the
// group, and the same file in another group.
func (t *Tab) heirs() []kit.ItemID {
	e, ok := t.marked()
	if !ok {
		return nil
	}
	id, _ := t.list.Selected()
	shown := t.list.Shown()
	at := slices.Index(shown, id)
	out := []kit.ItemID{id}
	group := func(all iter.Seq2[int, kit.ItemID]) {
		for _, other := range all {
			if o := t.entries[other]; o.repo == e.repo && o.side == e.side {
				out = append(out, other)
			}
		}
	}
	if at >= 0 {
		group(slices.All(shown[at+1:]))
		group(slices.Backward(shown[:at]))
	}
	for s := range sides {
		out = append(out, idOf(t.repos[e.repo], s, e.change.Path))
	}
	return out
}

// headOf is the key of the group of a repository. It names the path, since the place in the list changes as repositories
// come and go. It is quoted because the list refuses a key with a control character.
func headOf(r repo) string { return strconv.Quote(r.root) }

// idOf names an entry. The key of the repository begins it, and with the number of the side it is the key of its group.
func idOf(r repo, s side, name string) kit.ItemID {
	return kit.ItemID(headOf(r) + " " + strconv.Itoa(int(s)) + " " + strconv.Quote(name))
}
