package git

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// changing is the environment of a git that changes something. As in a shell the text filters of the repository work,
// since without them the index would hold something else than git add puts there.
var changing = []string{"env", "-u", "GIT_DIR", "-u", "GIT_WORK_TREE", "-u", "GIT_INDEX_FILE", "GIT_TERMINAL_PROMPT=0"}

// noHooks keeps the hooks for a commit, a push, a pull and a switch, where a person expects them as in a shell.
var noHooks = []string{"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}

// maxPaths is how many bytes of paths one command takes, since a host bounds the length of a line.
const maxPaths = 16 << 10

// onPaths runs git with args and the paths behind them, in several steps where they are many.
func onPaths(ctx context.Context, files fsys.FS, root string, paths []string, args ...string) error {
	ctx = fsys.OwnRights(ctx)
	for len(paths) > 0 {
		n, size := 0, 0
		for n < len(paths) && (n == 0 || size+len(paths[n]) <= maxPaths) {
			size += len(paths[n])
			n++
		}
		var said bytes.Buffer
		line := slices.Concat(changing, []string{"GIT_LITERAL_PATHSPECS=1", "git"}, noHooks, args, []string{"--"}, paths[:n])
		code, err := start(ctx, files, fsys.Command{Args: line, Dir: root, Stdout: io.Discard, Stderr: &said})
		if err != nil {
			return err
		}
		if code != 0 {
			return ended{code, said.String()}.refusal()
		}
		paths = paths[n:]
	}
	return nil
}

// both are the paths of changes, with the old ones where one changed its name on the side of kind.
func both(changes []Change, kind func(Change) Kind) []string {
	var out []string
	for _, c := range changes {
		out = append(out, c.Path)
		if c.From != "" && kind(c) == Renamed {
			out = append(out, c.From)
		}
	}
	return out
}

// Stage puts the state of the working tree into the next commit, as git add does. It also settles a conflict.
func Stage(ctx context.Context, files fsys.FS, root string, changes []Change) error {
	return onPaths(ctx, files, root, both(changes, func(c Change) Kind { return c.Tree }), "add", "--all")
}

// Unstage takes changes out of the next commit, as git reset does. The working tree stays as it is.
func Unstage(ctx context.Context, files fsys.FS, root string, changes []Change) error {
	return onPaths(ctx, files, root, both(changes, func(c Change) Kind { return c.Index }), "reset", "--quiet")
}

// The reasons Discard refuses a change.
var (
	// ErrKeeps is a change nothing can be put back for: a conflict or a submodule.
	ErrKeeps = errors.New("this change cannot be discarded")
	// ErrBlocked means that a folder took the place of the file, or something else that of a folder above it. Git would
	// delete that.
	ErrBlocked = errors.New("something else took the place of the file or its folder")
)

// CanDiscard reports whether Discard takes c.
func (c Change) CanDiscard() bool {
	return !c.Unmerged && !c.Submodule && (c.Untracked || c.Tree != Same && c.Tree != Renamed && c.Tree != Copied)
}

// Discard puts back what is staged, or takes an untracked file away. What the working tree holds goes to trash first,
// and nothing changes where that fails. trash gets an absolute path.
func Discard(ctx context.Context, files fsys.FS, root string, c Change, trash func(context.Context, string) error) error {
	ctx = fsys.OwnRights(ctx)
	if !c.CanDiscard() {
		return ErrKeeps
	}
	at := path.Join(root, c.Path)
	// Git would make way for the file, also where that deletes something.
	for dir := path.Dir(at); len(dir) > len(root); dir = path.Dir(dir) {
		info, err := files.Lstat(ctx, dir)
		if err == nil && !info.Mode.IsDir() {
			return ErrBlocked
		}
		if err != nil && !errors.Is(err, fsys.ErrNotExist) {
			return err
		}
	}
	info, err := files.Lstat(ctx, at)
	switch {
	case err == nil && info.Mode.IsDir() && !c.Untracked:
		return ErrBlocked
	case err == nil:
		err = trash(ctx, at)
	case errors.Is(err, fsys.ErrNotExist):
		err = nil
	}
	if err != nil || c.Untracked {
		return err
	}
	return onPaths(ctx, files, root, []string{c.Path}, "checkout", "--quiet")
}

// Commit commits what is staged. It runs the hooks of the repository and signs as in a shell. Nobody can answer a question of them. said gets what the hooks say, and git where something is wrong; the
// result is how git sums the commit up. With amend the commit takes the place of the last one.
func Commit(ctx context.Context, files fsys.FS, root, message string, amend bool, said io.Writer) (string, error) {
	ctx = fsys.OwnRights(ctx)
	line := slices.Concat(changing, []string{"git", "commit", "--file=-"})
	if amend {
		line = append(line, "--amend")
	}
	var out bytes.Buffer
	code, err := start(ctx, files, fsys.Command{Args: line, Dir: root, Stdin: strings.NewReader(message), Stdout: &out, Stderr: said})
	if err != nil {
		return "", err
	}
	if code != 0 {
		return "", ended{code, out.String()}.refusal()
	}
	return out.String(), nil
}

// Last is the last commit of a repository.
type Last struct {
	Message string
	// Remote says that a branch of a remote already holds it.
	Remote bool
}

// LastCommit reads what an amended commit replaces.
func LastCommit(ctx context.Context, files fsys.FS, root string) (Last, error) {
	ctx = fsys.OwnRights(ctx)
	out, err := run(ctx, files, root, nil, "rev-list", "--max-count=1", "--format=%B", "HEAD")
	if err != nil {
		return Last{}, err
	}
	// The first line names the commit.
	_, message, _ := strings.Cut(out, "\n")
	remote, err := run(ctx, files, root, nil, "for-each-ref", "--count=1", "--contains=HEAD", "refs/remotes")
	return Last{Message: strings.TrimRight(message, "\n"), Remote: remote != ""}, err
}

// maxMessage is the longest prepared message that is read.
const maxMessage = 64 << 10

// MergeMessage is the message git prepared for the merge that the next commit ends.
func MergeMessage(ctx context.Context, files fsys.FS, root string) (string, error) {
	ctx = fsys.OwnRights(ctx)
	name, err := run(ctx, files, root, nil, "rev-parse", "--git-path", "MERGE_MSG")
	if err != nil {
		return "", err
	}
	name = strings.TrimSuffix(name, "\n")
	if files.Can(fsys.WindowsNames) {
		name = fsys.ParsePath(name)
	}
	if !path.IsAbs(name) {
		name = path.Join(root, name)
	}
	f, err := files.Open(ctx, name)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	text, err := io.ReadAll(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, maxMessage))
	if err != nil {
		return "", err
	}
	// Git itself drops its comments when it opens an editor.
	lines := slices.DeleteFunc(strings.Split(string(text), "\n"), func(l string) bool { return strings.HasPrefix(l, "#") })
	return strings.TrimSpace(strings.Join(lines, "\n")), nil
}
