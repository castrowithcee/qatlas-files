// Package git asks the git of a host about a repository. Looking at a folder never runs code from it: hooks, file
// system monitors and text filters stay off, and git writes nothing.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// ErrMissing means that the host has no git.
var ErrMissing = errors.New("git is not installed")

// Error is a refusal of git, such as a repository that belongs to someone else.
type Error struct {
	// Text is what git said, in the language of the host. That of Fetch, Pull, Push, Switch and NewBranch has several lines.
	Text string
	// Kind is the reason where this package knows it, such as ErrRejected, else nil.
	Kind error
	code int
}

func (e *Error) Error() string { return e.Text }
func (e *Error) Unwrap() error { return e.Kind }

// environment keeps a git that started qfiles from naming the repository, and git from writing, asking and fetching.
// A fetch would run the ssh command of the repository. Older versions know only GIT_ALLOW_PROTOCOL against it.
var environment = []string{"env", "-u", "GIT_DIR", "-u", "GIT_WORK_TREE", "-u", "GIT_INDEX_FILE", "GIT_OPTIONAL_LOCKS=0",
	"GIT_NO_LAZY_FETCH=1", "GIT_ALLOW_PROTOCOL=none", "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1"}

// ended is how a git that ran came to its end.
type ended struct {
	code int
	said string
}

// oldPath is the warning of Git for Windows about the hooksPath of look, which leads to nothing there as well.
var oldPath = regexp.MustCompile(`(?m)^.*'%\(prefix\)/dev/null'.*\n?`)

func (e ended) refusal() *Error {
	text := strings.Join(strings.Fields(oldPath.ReplaceAllString(e.said, "")), " ")
	if text == "" {
		text = fmt.Sprintf("git ended with code %d", e.code)
	}
	return &Error{Text: text}
}

// run starts git in dir and returns its output. Any exit code beside 0 is an *Error.
func run(ctx context.Context, files fsys.FS, dir string, settings []string, args ...string) (string, error) {
	var out bytes.Buffer
	end, err := look(ctx, files, dir, settings, &out, args...)
	switch {
	case err != nil:
		return "", err
	case end.code != 0:
		return "", end.refusal()
	}
	return out.String(), nil
}

// look starts a git that only reads.
func look(ctx context.Context, files fsys.FS, dir string, settings []string, out io.Writer, args ...string) (ended, error) {
	line := append(slices.Clone(environment), "git", "--no-pager", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null")
	for _, s := range settings {
		line = append(line, "-c", s)
	}
	var said bytes.Buffer
	end := ended{}
	var err error
	end.code, err = start(ctx, files, fsys.Command{Args: append(line, args...), Dir: dir, Stdout: out, Stderr: &said})
	end.said = said.String()
	return end, err
}

// start runs cmd, which is a git. It tells a host without git from a folder that is gone.
func start(ctx context.Context, files fsys.FS, cmd fsys.Command) (int, error) {
	code, err := files.Run(ctx, cmd)
	if errors.Is(err, fsys.ErrNotExist) && (code == 127 || !missing(ctx, files, cmd.Dir)) {
		return code, ErrMissing
	}
	return code, err
}

func missing(ctx context.Context, files fsys.FS, dir string) bool {
	_, err := files.Stat(ctx, dir)
	return errors.Is(err, fsys.ErrNotExist)
}

// noFilters are the settings that switch off every text filter the configuration names. An empty command is none.
func noFilters(ctx context.Context, files fsys.FS, dir string) ([]string, error) {
	// Without a match git ends with a code, so the one key that is always set by run stands in.
	out, err := run(ctx, files, dir, nil, "config", "--null", "--name-only", "--get-regexp", `^(filter\..*|core\.hookspath)$`)
	if err != nil {
		return nil, err
	}
	var settings []string
	seen := map[string]bool{}
	for _, key := range strings.Split(out, "\x00") {
		name, ok := strings.CutPrefix(key, "filter.")
		end := strings.LastIndexByte(name, '.')
		if !ok || end < 0 || seen[name[:end]] {
			continue
		}
		name = name[:end]
		seen[name] = true
		if strings.Contains(name, "=") {
			// -c ends the key at the first "=", so this filter could not be switched off.
			return nil, &Error{Text: fmt.Sprintf("the name of the text filter %q is not supported", name)}
		}
		for _, off := range []string{".clean=", ".smudge=", ".process=", ".required=false"} {
			settings = append(settings, "filter."+name+off)
		}
	}
	return settings, nil
}
