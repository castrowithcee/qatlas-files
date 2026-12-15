package git

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Branch is a branch of the repository or the copy of one on a remote.
type Branch struct {
	// Name lacks refs/heads/, or refs/remotes/ for Remote.
	Name   string
	Remote bool
	// Current is the one that is checked out.
	Current bool
	// Upstream is the Name of the remote branch it follows, empty for none.
	Upstream string
	// Local is the name a remote branch gets here.
	Local string
	// When is the time of its last commit, and Subject the first line of that.
	When    time.Time
	Subject string
}

const (
	heads   = "refs/heads/"
	remotes = "refs/remotes/"
)

// Branches are all branches, those changed last first. Like Read it changes nothing.
func Branches(ctx context.Context, files fsys.FS, root string) ([]Branch, error) {
	out, err := run(fsys.OwnRights(ctx), files, root, nil, "for-each-ref", "--sort=-committerdate",
		"--format=%(refname)%00%(HEAD)%00%(upstream)%00%(symref)%00%(refname:lstrip=3)%00%(committerdate:unix)%00%(contents:subject)", heads, remotes)
	if err != nil {
		return nil, err
	}
	var all []Branch
	for line := range strings.Lines(out) {
		f := strings.Split(strings.TrimSuffix(line, "\n"), "\x00")
		// origin/HEAD only points to another one.
		if len(f) != 7 || f[3] != "" {
			continue
		}
		seconds, _ := strconv.ParseInt(f[5], 10, 64)
		b := Branch{Current: f[1] == "*", Upstream: strings.TrimPrefix(f[2], remotes), When: time.Unix(seconds, 0), Subject: f[6]}
		if b.Name, b.Remote = strings.CutPrefix(f[0], remotes); b.Remote {
			b.Local = f[4]
		} else {
			b.Name = strings.TrimPrefix(f[0], heads)
		}
		all = append(all, b)
	}
	return all, nil
}

// Switch checks b out. A remote branch gets a local one that follows it. Git refuses where that would lose a change
// and names the files. The hooks run as in a shell.
func Switch(ctx context.Context, files fsys.FS, root string, b Branch) error {
	if strings.HasPrefix(b.Name, "-") {
		return &Error{Text: "the name of the branch " + strconv.Quote(b.Name) + " is not supported"} // git would read it as an option
	}
	if b.Remote {
		return act(ctx, files, root, Report{}, nil, "checkout", "-b", b.Local, "--track", remotes+b.Name, "--")
	}
	return act(ctx, files, root, Report{}, nil, "checkout", b.Name, "--")
}

// NewBranch makes a branch at the commit that is checked out and switches to it.
func NewBranch(ctx context.Context, files fsys.FS, root, name string) error {
	return act(ctx, files, root, Report{}, nil, "checkout", "-b", name)
}
