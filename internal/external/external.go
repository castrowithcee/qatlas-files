// Package external keeps the private copies on which programs of the user work outside of qfiles. No program runs with
// the rights of sudo or of an administrator, and none sees the file itself.
package external

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/castrowithcee/qatlas-kit/exteditor"
)

var (
	// ErrNoMemory means that this device has no folder that lies in memory only.
	ErrNoMemory = errors.New("no folder in memory")
	// ErrCopy means that the program has left something else than a file in place of the copy.
	ErrCopy = errors.New("the copy is no regular file any more")
	// ErrTooLarge means that the program has made the copy too large.
	ErrTooLarge = errors.New("the copy is too large")
	// ErrRuns means that the default program of the system would run the file and not show it.
	ErrRuns = errors.New("the file would be run")
	// ErrScript means that the program is a script of cmd.exe, which would read the path of the copy as a command.
	ErrScript = errors.New("a script of cmd.exe cannot take the path of a file safely")
)

// Copies are the folders that programs work in. The zero value is ready.
type Copies struct {
	// Launch starts the default program of the system for a file; nil is the system itself.
	Launch func(path string) error
	mu     sync.Mutex
	open   map[string]bool
}

// Room is a folder for one copy that only the user can enter. What a program writes beside the copy lies in it too.
type Room struct {
	Dir    string
	copies *Copies
}

// Room makes a folder, in memory where there is one. With secret it is there or nowhere.
func (c *Copies) Room(secret bool) (*Room, error) {
	var dir string
	err := ErrNoMemory
	for _, base := range memoryDirs() {
		if dir, err = os.MkdirTemp(base, "qfiles-"); err == nil {
			break
		}
	}
	switch {
	case err != nil && secret:
		return nil, ErrNoMemory
	case err != nil:
		if dir, err = os.MkdirTemp("", "qfiles-"); err != nil {
			return nil, err
		}
	}
	if err := private(dir); err != nil {
		_ = os.Remove(dir)
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.open == nil {
		c.open = map[string]bool{}
	}
	c.open[dir] = true
	return &Room{Dir: dir, copies: c}, nil
}

// Close removes every copy, also one that a program still shows.
func (c *Copies) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for dir := range c.open {
		_ = os.RemoveAll(dir)
	}
	c.open = nil
}

// Close removes the folder with everything in it. Where a program still holds something of it, Close of the copies
// tries again.
func (r *Room) Close() error {
	r.copies.mu.Lock()
	defer r.copies.mu.Unlock()
	err := os.RemoveAll(r.Dir)
	if err == nil {
		delete(r.copies.open, r.Dir)
	}
	return err
}

// Put writes the copy of the file name and returns its path.
func (r *Room) Put(name string, content []byte) (string, error) {
	if err := checkName(name); err != nil {
		return "", err
	}
	at := filepath.Join(r.Dir, filepath.Base(name))
	f, err := os.OpenFile(at, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(content)
	return at, errors.Join(err, f.Close())
}

// Take reads the copy at path, of which a program may have made a new file.
func (r *Room) Take(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrCopy
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	content, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(content)) > limit {
		err = fmt.Errorf("%w: the limit is %d MiB", ErrTooLarge, limit>>20)
	}
	return content, err
}

// Command is a program on a copy. Without a terminal it reads and shows nothing.
type Command struct{ cmd *exec.Cmd }

// Command runs e on the copy at path.
func (r *Room) Command(e exteditor.Editor, path string) *Command {
	cmd := exec.Command(e.Path, append(append([]string(nil), e.Args...), path)...)
	cmd.Dir = workDir(r.Dir)
	return &Command{cmd}
}

// Open hands the copy at path to the default program of the system. It returns at once and cannot tell when the person
// is done there.
func (r *Room) Open(path string) error {
	if runs(path) {
		return ErrRuns
	}
	if r.copies.Launch != nil {
		return r.copies.Launch(path)
	}
	return launch(path)
}

// SetStdin, SetStdout and SetStderr name the terminal.
func (c *Command) SetStdin(in io.Reader)   { c.cmd.Stdin = in }
func (c *Command) SetStdout(out io.Writer) { c.cmd.Stdout = out }
func (c *Command) SetStderr(out io.Writer) { c.cmd.Stderr = out }

// Run returns an error also for an exit code other than 0.
func (c *Command) Run() error { return c.cmd.Run() }
