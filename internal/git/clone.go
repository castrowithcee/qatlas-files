package git

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// CloneSpec is one clone.
type CloneSpec struct {
	From Source
	// Dir is the absolute folder the new one goes into; it is made where it is missing. Name is the new folder.
	Dir, Name string
	// Progress, where not nil, hears each line of progress of git with its share in percent.
	Progress func(line string, percent int)
}

// LeftoverError says that a clone failed for Cause and that what it left at Path could not be removed for Err.
type LeftoverError struct {
	Path       string
	Err, Cause error
}

func (e *LeftoverError) Error() string {
	return fmt.Sprintf("%v; %s holds an unfinished clone: %v", e.Cause, e.Path, e.Err)
}
func (e *LeftoverError) Unwrap() []error { return []error{e.Cause, e.Err} }

// ErrLogin means that the Git host refused who the host logs in as, or that it does not know the Git host yet.
var ErrLogin = errors.New("the login at the Git host failed")

// noLogin finds the words of git and ssh for that.
var noLogin = regexp.MustCompile(`Permission denied \(|Host key verification failed|Too many authentication failures|could not read (Username|Password)|` +
	`Authentication failed|returned error: 40[13]`)

// removeTime is how long the removal of an unfinished clone may take after the end of its context.
const removeTime = time.Minute

// cloneEnvironment keeps git from asking where nobody can answer, and from transports that start a program. noLogin reads
// what it says in English.
var cloneEnvironment = []string{"env", "-u", "GIT_DIR", "-u", "GIT_WORK_TREE", "-u", "GIT_INDEX_FILE", "LC_ALL=C", "GIT_TERMINAL_PROMPT=0",
	"GIT_ALLOW_PROTOCOL=https:http:ssh:git:file"}

// Clone brings the repository into the new folder Name in Dir. An entry that is there already is ErrExist and stays as
// it is. The folder appears only when the clone is complete; before that it lies beside it under a hidden name, which
// goes again after a failure. Submodules stay out.
func Clone(ctx context.Context, files fsys.FS, spec CloneSpec) (err error) {
	ctx = fsys.OwnRights(ctx)
	target := path.Join(spec.Dir, spec.Name)
	switch _, err := files.Lstat(ctx, target); {
	case err == nil:
		return &fsys.Error{Op: fsys.OpMkdir, Path: target, Kind: fsys.ErrExist}
	case !errors.Is(err, fsys.ErrNotExist):
		return err
	}
	made, err := makeFolders(ctx, files, spec.Dir)
	defer func() {
		if err == nil {
			return
		}
		after, stop := context.WithTimeout(context.WithoutCancel(ctx), removeTime)
		defer stop()
		// One that holds something by now stays.
		for _, dir := range slices.Backward(made) {
			_ = files.Remove(after, dir)
		}
	}()
	if err != nil {
		return err
	}
	temp := path.Join(spec.Dir, ".qfiles-clone-"+rand.Text()[:10])
	if err := files.Mkdir(ctx, temp, 0o777); err != nil {
		return err
	}
	if err := fetch(ctx, files, spec, temp); err != nil {
		return discard(ctx, files, temp, err)
	}
	if err := files.Rename(ctx, temp, target); err != nil {
		return discard(ctx, files, temp, err)
	}
	return nil
}

// makeFolders makes dir and what is missing above it, and returns what it made.
func makeFolders(ctx context.Context, files fsys.FS, dir string) (made []string, err error) {
	var missing []string
	for at := path.Clean(dir); ; at = path.Dir(at) {
		_, err := files.Stat(ctx, at)
		if err == nil {
			break
		}
		if !errors.Is(err, fsys.ErrNotExist) || at == "/" {
			return nil, err
		}
		missing = append(missing, at)
	}
	for _, at := range slices.Backward(missing) {
		if err := files.Mkdir(ctx, at, 0o777); err != nil {
			return made, err
		}
		made = append(made, at)
	}
	return made, nil
}

// loginScript reads the credentials from the input, so that no list of processes shows them, and hands them to the
// helper in the environment.
const loginScript = `IFS= read -r QFILES_USER && IFS= read -r QFILES_PASSWORD || exit 1
export QFILES_USER QFILES_PASSWORD
exec "$@" </dev/null`

const loginHelper = `!f() { test "$1" = get && printf "username=%s\npassword=%s\n" "$QFILES_USER" "$QFILES_PASSWORD"; }; f`

// fetch runs git clone into the empty folder temp.
func fetch(ctx context.Context, files fsys.FS, spec CloneSpec, temp string) error {
	login := spec.From.secret
	line := slices.Clone(cloneEnvironment)
	var in io.Reader
	target := temp
	windows := files.Can(fsys.WindowsNames)
	if windows {
		target = fsys.Native("", temp)
	}
	switch {
	case login != nil && windows:
		// There is no sh. The way does the work of env itself, so no list of processes shows this.
		line = append(line, "QFILES_USER="+login.user, "QFILES_PASSWORD="+login.password)
	case login != nil:
		line = append(line, "sh", "-c", loginScript, "sh")
		in = strings.NewReader(login.user + "\n" + login.password + "\n")
	}
	line = append(line, "git", "-c", "submodule.recurse=false")
	if login != nil {
		// The empty helper drops those of the user, since git tells each of them a password that worked.
		line = append(line, "-c", "credential.helper=", "-c", "credential."+login.host+".helper="+loginHelper)
	}
	line = append(line, "clone", "--progress", "--", spec.From.URL, target)
	// The first line names the hidden folder, which tells nobody anything.
	said := &talk{Report: Report{Progress: spec.Progress}, skip: path.Base(temp)}
	out := &lines{take: said.take}
	code, err := files.Run(ctx, fsys.Command{Args: line, Dir: spec.Dir, Stdin: in, Stdout: io.Discard, Stderr: out})
	out.end()
	switch {
	case errors.Is(err, fsys.ErrNotExist):
		return ErrMissing
	case err != nil:
		return err
	case code != 0:
		text := login.hide(strings.Join(strings.Fields(said.text()), " "))
		if text == "" {
			text = fmt.Sprintf("git ended with code %d", code)
		}
		refused := &Error{Text: text}
		if noLogin.MatchString(text) {
			refused.Kind = ErrLogin
		}
		return refused
	}
	return nil
}

// discard removes a clone that failed for cause, which nobody else knows of, and returns cause.
func discard(ctx context.Context, files fsys.FS, temp string, cause error) error {
	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), removeTime)
	defer stop()
	if files.Can(fsys.WindowsNames) {
		if err := fsys.RemoveAll(ctx, files, temp); err != nil && !errors.Is(err, fsys.ErrNotExist) {
			return &LeftoverError{Path: temp, Err: err, Cause: cause}
		}
		return cause
	}
	var said bytes.Buffer
	code, err := files.Run(ctx, fsys.Command{Args: []string{"rm", "-rf", "--", temp}, Dir: path.Dir(temp), Stderr: &said})
	if err == nil && code != 0 {
		err = &Error{Text: strings.Join(strings.Fields(said.String()), " ")}
	}
	if err != nil {
		return &LeftoverError{Path: temp, Err: err, Cause: cause}
	}
	return cause
}
