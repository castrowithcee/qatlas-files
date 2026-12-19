package git

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// ErrNoBase means that two commits have no common ancestor, and ErrShallow that this may be because the clone has only
// the newest part of its history.
var (
	ErrNoBase  = errors.New("the commits have no common ancestor")
	ErrShallow = errors.New("the clone is shallow, so a common ancestor may lie beyond its history")
)

// Ref is the full name of the branch, which no option of git can be mistaken for.
func (b Branch) Ref() string {
	if b.Remote {
		return remotes + b.Name
	}
	return heads + b.Name
}

// Resolve returns the commit a name stands for, as the full ID. A name beginning with "-" is refused, since git would
// read it as an option: a branch is passed by Ref. Like Read it changes nothing and runs nothing of the repository.
func Resolve(ctx context.Context, files fsys.FS, root, name string) (string, error) {
	if strings.HasPrefix(name, "-") {
		return "", &Error{Text: "the name " + strconv.Quote(name) + " is not supported"}
	}
	var out strings.Builder
	end, err := look(fsys.OwnRights(ctx), files, root, nil, &out, "rev-parse", "--verify", "--quiet", name+"^{commit}")
	switch {
	case err != nil:
		return "", err
	case end.code == 1:
		return "", &Error{Text: "no commit is named " + strconv.Quote(name)}
	case end.code != 0:
		return "", end.refusal()
	}
	return strings.TrimSpace(out.String()), nil
}

// MergeBase returns the best common ancestor of two commits, or ErrNoBase, or ErrShallow in a clone that lacks the
// rest of its history.
func MergeBase(ctx context.Context, files fsys.FS, root, a, b string) (string, error) {
	ctx = fsys.OwnRights(ctx)
	var out strings.Builder
	end, err := look(ctx, files, root, nil, &out, "merge-base", a, b)
	switch {
	case err != nil:
		return "", err
	case end.code == 0:
		return strings.TrimSpace(out.String()), nil
	case end.code != 1:
		return "", end.refusal()
	}
	shallow, err := run(ctx, files, root, nil, "rev-parse", "--is-shallow-repository")
	if err == nil && strings.TrimSpace(shallow) == "true" {
		return "", ErrShallow
	}
	return "", ErrNoBase
}

// Lines is how many lines of a file a comparison adds and removes.
type Lines struct{ Added, Removed int }

// CountLines returns the lines that differ between two commits by the path at id. A binary file has no entry.
func CountLines(ctx context.Context, files fsys.FS, root, id, parent string) (map[string]Lines, error) {
	out, err := run(fsys.OwnRights(ctx), files, root, nil, treeArgs(id, parent, append([]string{"-z", "--numstat"}, compareOptions...)...)...)
	if err != nil {
		return nil, err
	}
	all := map[string]Lines{}
	records := strings.Split(out, "\x00")
	for i := 0; i < len(records); i++ {
		f := strings.SplitN(records[i], "\t", 3)
		if len(f) != 3 {
			break
		}
		name := f[2]
		// A renamed file leaves its name empty, and the old and the new one follow.
		if name == "" && i+2 < len(records) {
			name = records[i+2]
			i += 2
		}
		added, errAdded := strconv.Atoi(f[0])
		removed, errRemoved := strconv.Atoi(f[1])
		if errAdded == nil && errRemoved == nil {
			all[name] = Lines{Added: added, Removed: removed}
		}
	}
	return all, nil
}
