package git

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// The reasons Fetch, Pull and Push know.
var (
	// ErrRejected means that the remote has commits the pushed branch lacks.
	ErrRejected = errors.New("the remote has commits that are missing here")
	// ErrDiverged means that both sides have commits of their own and no setting says how to join them.
	ErrDiverged = errors.New("both sides have commits of their own")
	// ErrNoRemote is a repository without a remote, and ErrWhichRemote one with several and no choice between them.
	ErrNoRemote    = errors.New("the repository has no remote")
	ErrWhichRemote = errors.New("no setting says which remote is meant")
	// ErrNoUpstream is a branch that follows none.
	ErrNoUpstream = errors.New("the branch follows no remote branch")
	// ErrOtherName is a branch that follows one of another name. Pushing there may not be what the person wants.
	ErrOtherName = errors.New("the branch follows one with another name")
	// ErrMoved means that another branch is checked out by now.
	ErrMoved = errors.New("another branch is checked out")
)

// acting is the environment of a git that may reach a remote or run hooks. Nothing may ask, since nobody would see the
// question: not git, not ssh, not an editor and not a window on some screen. Credentials come from what git has on the
// host, such as a helper or an agent.
var acting = []string{"env", "-u", "GIT_DIR", "-u", "GIT_WORK_TREE", "-u", "GIT_INDEX_FILE", "-u", "SSH_ASKPASS", "-u", "GPG_TTY",
	"GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=", "SSH_ASKPASS_REQUIRE=never", "GCM_INTERACTIVE=never",
	"GIT_EDITOR=:", "GIT_SEQUENCE_EDITOR=:", "GIT_MERGE_AUTOEDIT=no"}

// act runs such a git with the hooks of the repository. Each line of the standard output also goes to seen, where that is
// not nil.
func act(ctx context.Context, files fsys.FS, root string, r Report, seen func(string), args ...string) error {
	said := &talk{Report: r}
	out, errs := &lines{take: func(line string) {
		if seen != nil {
			seen(line)
		}
		said.take(line)
	}}, &lines{take: said.take}
	line := slices.Concat(acting, []string{"git", "--no-pager", "-c", "core.fsmonitor=false"}, args)
	code, err := start(fsys.OwnRights(ctx), files, fsys.Command{Args: line, Dir: root, Stdout: out, Stderr: errs})
	out.end()
	errs.end()
	switch {
	case err != nil:
		return err
	case code == 0:
		return nil
	case said.text() == "":
		return ended{code: code}.refusal()
	}
	return &Error{Text: said.text(), code: code}
}

// remoteNames are the names of all remotes.
func remoteNames(ctx context.Context, files fsys.FS, root string) ([]string, error) {
	out, err := run(ctx, files, root, nil, "remote")
	return strings.Fields(out), err
}

// Fetch brings what is new on every remote. The branches here stay as they are.
func Fetch(ctx context.Context, files fsys.FS, root string, r Report) error {
	ctx = fsys.OwnRights(ctx)
	names, err := remoteNames(ctx, files, root)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return ErrNoRemote
	}
	return act(ctx, files, root, r, nil, "fetch", "--all", "--progress")
}

// settings are what the configuration says about pulling and pushing. Names are as git writes them.
func settings(ctx context.Context, files fsys.FS, root string) (map[string]string, error) {
	// Without a match git ends with a code, so the one key that is always set by run stands in.
	out, err := run(ctx, files, root, nil, "config", "--null", "--get-regexp",
		`^(pull\.(rebase|ff)|branch\..*\.rebase|rebase\.autostash|push\.default|core\.hookspath)$`)
	if err != nil {
		return nil, err
	}
	all := map[string]string{}
	for _, one := range strings.Split(out, "\x00") {
		key, value, set := strings.Cut(one, "\n")
		if !set {
			value = "true"
		}
		all[key] = value
	}
	return all, nil
}

// way is where a branch comes from and goes to.
type way struct {
	// remote and ref are those the branch follows, and push is the remote it goes to where a setting names one.
	remote, ref, push string
}

// wayOf returns the way of branch, and ErrMoved where another one is checked out.
func wayOf(ctx context.Context, files fsys.FS, root, branch string) (way, error) {
	out, err := run(ctx, files, root, nil, "for-each-ref", "--format=%(HEAD)%00%(upstream:remotename)%00%(upstream:remoteref)%00%(push:remotename)", heads+branch)
	if err != nil {
		return way{}, err
	}
	f := strings.Split(strings.TrimSuffix(out, "\n"), "\x00")
	if len(f) != 4 || f[0] != "*" {
		return way{}, ErrMoved
	}
	return way{remote: f[1], ref: f[2], push: f[3]}, nil
}

// Pull brings the commits of the remote into branch, which has to be checked out. How it joins two sides that both have
// commits is up to the configuration; without a word there it changes nothing and returns ErrDiverged. The hooks run as
// in a shell.
func Pull(ctx context.Context, files fsys.FS, root, branch string, r Report) error {
	ctx = fsys.OwnRights(ctx)
	w, err := wayOf(ctx, files, root, branch)
	if err != nil {
		return err
	}
	if w.remote == "" {
		return ErrNoUpstream
	}
	set, err := settings(ctx, files, root)
	if err != nil {
		return err
	}
	rebase, known := set["branch."+branch+".rebase"]
	if !known {
		rebase, known = set["pull.rebase"]
	}
	args := []string{"pull", "--progress"}
	_, ff := set["pull.ff"]
	undecided := !known && !ff
	if undecided {
		// Older versions of git would merge. The advice speaks of commands that nobody can type here.
		args = []string{"-c", "advice.diverging=false", "pull", "--progress", "--ff-only"}
	}
	err = act(ctx, files, root, r, nil, args...)
	var refused *Error
	if errors.As(err, &refused) {
		explainPull(ctx, files, root, r, refused, undecided, !isFalse(rebase) && isFalse(set["rebase.autostash"]))
	}
	return err
}

// explainPull adds to refused what git left out. undecided says that no setting says how to join two sides, and clean that
// git wanted a working tree without changes.
func explainPull(ctx context.Context, files fsys.FS, root string, r Report, refused *Error, undecided, clean bool) {
	work, err := Look(ctx, files, root)
	if err != nil {
		return
	}
	if undecided && refused.code == 128 && work.Ahead > 0 && work.Behind > 0 { // a fetch that fails ends with 1
		refused.Kind = ErrDiverged
	}
	if !clean || work.Detached {
		return
	}
	// Git refuses to rebase over changes before anything else, and names no file.
	for _, c := range work.Changes {
		if c.Untracked {
			continue
		}
		refused.Text += "\n\t" + c.Path
		if r.Say != nil {
			r.Say("\t" + c.Path)
		}
	}
}

// isFalse reports whether a setting that may be a truth value is off.
func isFalse(value string) bool {
	switch strings.ToLower(value) {
	case "", "false", "no", "off", "0":
		return true
	}
	return false
}

// Push brings the commits of branch to its remote, and never by force. A branch that follows none gets one of the same
// name there and follows it. Hooks run as in a shell.
func Push(ctx context.Context, files fsys.FS, root, branch string, r Report) error {
	ctx = fsys.OwnRights(ctx)
	remote, ref, fresh, err := destination(ctx, files, root, branch)
	if err != nil {
		return err
	}
	// ErrRejected takes the place of the advice.
	args := []string{"-c", "advice.pushUpdateRejected=false", "push", "--porcelain", "--progress"}
	if fresh {
		args = append(args, "--set-upstream")
	}
	rejected := false
	// The full names leave no room for a setting that pushes more or by force.
	err = act(ctx, files, root, r, func(line string) {
		rejected = rejected || strings.HasPrefix(line, "!") && strings.Contains(line, "\t[rejected]")
	}, append(args, "--", remote, heads+branch+":"+ref)...)
	var refused *Error
	if rejected && errors.As(err, &refused) {
		refused.Kind = ErrRejected
	}
	return err
}

// destination is the remote and the branch there that branch goes to. fresh says that it follows none yet.
func destination(ctx context.Context, files fsys.FS, root, branch string) (remote, ref string, fresh bool, err error) {
	w, err := wayOf(ctx, files, root, branch)
	if err != nil {
		return "", "", false, err
	}
	same := heads + branch
	switch {
	case w.remote != "" && w.push != "" && w.push != w.remote:
		return w.push, same, false, nil
	case w.remote != "":
		set, err := settings(ctx, files, root)
		if how := set["push.default"]; err == nil && (w.remote == "." || w.ref != same && how != "upstream" && how != "tracking") {
			err = ErrOtherName
		}
		return w.remote, w.ref, false, err
	case w.push != "":
		return w.push, same, true, nil
	}
	remote, err = onlyRemote(ctx, files, root)
	return remote, same, true, err
}

// onlyRemote is the remote a branch goes to for which no setting names one.
func onlyRemote(ctx context.Context, files fsys.FS, root string) (string, error) {
	names, err := remoteNames(ctx, files, root)
	switch {
	case err != nil:
		return "", err
	case len(names) == 0:
		return "", ErrNoRemote
	case len(names) == 1:
		return names[0], nil
	case slices.Contains(names, "origin"):
		return "origin", nil
	}
	return "", ErrWhichRemote
}
