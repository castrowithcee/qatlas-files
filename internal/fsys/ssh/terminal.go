package ssh

import (
	"context"
	"errors"
	"io"
	"os/exec"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// Terminal is a program that takes over the terminal of qfiles until it ends.
type Terminal interface {
	SetStdin(io.Reader)
	SetStdout(io.Writer)
	SetStderr(io.Writer)
	// Run returns an error only where the way to the program failed. Its exit code is a matter between it and the person.
	Run() error
}

// terminal connects and returns an ssh with a terminal on the host for line. ctx lasts as long as its login.
func (h *Host) terminal(ctx context.Context, line string) (Terminal, error) {
	if h.pool.ownLogins {
		d, err := h.direct(ctx)
		if err != nil {
			return nil, err
		}
		return d.terminal(ctx, line)
	}
	_, args, err := h.session(ctx, []string{"-t"}, line)
	if err != nil {
		return nil, err
	}
	return local.NewTerminal(args, ""), nil
}

// ownTerminal is an ssh that logs in itself and asks at the terminal for that. The interface cannot ask meanwhile, since
// the terminal is not its own then, and an answer from before would have to be kept.
type ownTerminal struct {
	host string
	cmd  *exec.Cmd
	gear *gear
}

func (d *direct) terminal(ctx context.Context, line string) (Terminal, error) {
	g, err := d.pool.equip(ctx, d.program, d.host, d.set, nil, nil)
	if err != nil {
		return nil, &Error{Host: d.host, Kind: ErrConnect, Detail: err.Error()}
	}
	if g.keys != nil {
		g.keys.login.Prepare()
	}
	cmd := exec.Command(d.program, d.arguments(g, []string{"-t"}, line)...)
	cmd.Env = g.env
	return &ownTerminal{host: d.host, cmd: cmd, gear: g}, nil
}

func (t *ownTerminal) SetStdin(r io.Reader)  { t.cmd.Stdin = r }
func (t *ownTerminal) SetStdout(w io.Writer) { t.cmd.Stdout = w }
func (t *ownTerminal) SetStderr(w io.Writer) { t.cmd.Stderr = w }

func (t *ownTerminal) Run() error {
	defer t.gear.close()
	release, err := startAtTerminal(t.cmd)
	if err != nil {
		return &Error{Host: t.host, Kind: ErrConnect, Detail: err.Error()}
	}
	defer release()
	err = t.cmd.Wait()
	exit := (*exec.ExitError)(nil)
	switch {
	case !errors.As(err, &exit):
		return err
	case exit.ExitCode() == 255:
		// Its own words were at the terminal, which shows the interface again.
		return &Error{Host: t.host, Kind: ErrConnect, Detail: "ssh has failed or lost the connection"}
	}
	return nil
}
