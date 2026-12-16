package git

import (
	"context"
	"errors"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// State is the state of an entry, the weakest first. A folder has the strongest one of what lies in it.
type State uint8

const (
	// Clean is tracked and unchanged.
	Clean State = iota
	// Ignored is left out by an ignore rule. It never counts for the folder above.
	Ignored
	// New is not in the last commit.
	New
	// Changed differs from the last commit, or something in it is gone.
	Changed
	// Conflict waits for someone to finish a merge.
	Conflict
)

// Status is the state of the entries of one folder in a working tree.
type Status struct {
	// Branch is the branch, or the short commit where none is checked out.
	Branch string
	// Detached says that Branch is a commit.
	Detached bool
	// all is the state of the whole folder where git names only a folder above.
	all     State
	entries map[string]State
}

// State is the state of the entry name of the folder.
func (s Status) State(name string) State { return max(s.all, s.entries[name]) }

// ErrOutside means that the folder is in no working tree, although one lies above its path.
var ErrOutside = errors.New("not in a working tree")

// Read asks for the state of the entries of dir, which lies in or is the working tree root. A submodule counts as
// changed only when another commit is checked out: a look into it would follow the configuration of that repository.
func Read(ctx context.Context, files fsys.FS, root, dir string) (Status, error) {
	out, err := run(ctx, files, dir, nil, "rev-parse", "--is-inside-work-tree", "--show-prefix")
	if err != nil {
		var refused *Error
		if errors.As(err, &refused) && root != dir {
			// A link can lead out of the working tree that lies above it.
			if _, rootErr := run(ctx, files, root, nil, "rev-parse", "--is-inside-work-tree"); rootErr == nil {
				return Status{}, ErrOutside
			}
		}
		return Status{}, err
	}
	prefix, inside := strings.CutPrefix(out, "true\n")
	if !inside {
		return Status{}, ErrOutside
	}
	settings, err := noFilters(ctx, files, dir)
	if err != nil {
		return Status{}, err
	}
	out, err = run(ctx, files, dir, settings, "status", "--porcelain=v2", "-z", "--branch", "--no-ahead-behind", "--no-renames",
		"--untracked-files=normal", "--ignored=matching", "--ignore-submodules=dirty", "--", ".")
	if err != nil {
		return Status{}, err
	}
	return parse(out, strings.TrimSuffix(prefix, "\n")), nil
}

// parse reads the output of git status for the folder prefix, which is empty or ends with a slash.
func parse(out, prefix string) Status {
	s := Status{entries: map[string]State{}}
	commit := ""
	for _, record := range strings.Split(out, "\x00") {
		kind, rest, _ := strings.Cut(record, " ")
		switch kind {
		case "#":
			switch key, value, _ := strings.Cut(rest, " "); key {
			case "branch.oid":
				commit = value
			case "branch.head":
				s.Branch = value
			}
		case "1":
			// XY, submodule, three modes and two hashes stand before the path.
			if f := strings.SplitN(rest, " ", 8); len(f) == 8 {
				s.add(prefix, f[7], changeOf(f[0]))
			}
		case "u":
			if f := strings.SplitN(rest, " ", 10); len(f) == 10 {
				s.add(prefix, f[9], Conflict)
			}
		case "?":
			s.add(prefix, rest, New)
		case "!":
			s.add(prefix, rest, Ignored)
		}
	}
	// No branch can have this name.
	if s.Branch == "(detached)" {
		s.Branch, s.Detached = commit[:min(len(commit), 8)], true
	}
	return s
}

// changeOf reads the states of the index and of the working tree.
func changeOf(xy string) State {
	if strings.HasPrefix(xy, "A") || xy == ".A" {
		return New
	}
	return Changed
}

func (s *Status) add(prefix, path string, state State) {
	if strings.HasSuffix(path, "/") && strings.HasPrefix(prefix, path) {
		s.all = max(s.all, state)
		return
	}
	path, below := strings.CutPrefix(path, prefix)
	if !below {
		return
	}
	name, rest, _ := strings.Cut(path, "/")
	if state == Ignored && rest != "" {
		return
	}
	s.entries[name] = max(s.entries[name], state)
}

// Head is the branch of the working tree root, or the short commit where none is checked out.
func Head(ctx context.Context, files fsys.FS, root string) (string, error) {
	out, err := run(ctx, files, root, nil, "symbolic-ref", "--short", "HEAD")
	var refused *Error
	if errors.As(err, &refused) {
		out, err = run(ctx, files, root, nil, "rev-parse", "--short=8", "HEAD")
	}
	return strings.TrimSpace(out), err
}
