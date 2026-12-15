package local

import (
	"cmp"
	"errors"
	"io"
	"os"
	"os/exec"
)

// Terminal is a program that takes over the terminal of qfiles until it ends.
type Terminal struct{ cmd *exec.Cmd }

// Shell is the shell of the user in dir.
func Shell(dir string) *Terminal {
	return NewTerminal([]string{cmp.Or(os.Getenv("SHELL"), "/bin/sh")}, dir)
}

// NewTerminal is the program args[0] with the other args in dir, empty for the present folder.
func NewTerminal(args []string, dir string) *Terminal {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	return &Terminal{cmd}
}

// SetStdin, SetStdout and SetStderr name the terminal.
func (t *Terminal) SetStdin(r io.Reader)  { t.cmd.Stdin = r }
func (t *Terminal) SetStdout(w io.Writer) { t.cmd.Stdout = w }
func (t *Terminal) SetStderr(w io.Writer) { t.cmd.Stderr = w }

// Run returns an error only where the program did not start. Its exit code is a matter between it and the person.
func (t *Terminal) Run() error {
	err := t.cmd.Run()
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		return nil
	}
	return err
}
