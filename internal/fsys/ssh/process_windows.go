package ssh

import (
	"os/exec"
	"syscall"

	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// ownLogins says that the ssh of this system cannot share a connection.
const ownLogins = true

// tie is a job that ends ssh with everything it started, at the latest with the end of qfiles.
type tie struct{ job *local.Job }

// tied is the command for startTied.
func tied(program string, args []string) *exec.Cmd {
	cmd := exec.Command(program, args...)
	cmd.SysProcAttr = ownSession()
	return cmd
}

func startTied(cmd *exec.Cmd) (*tie, error) {
	job, err := local.StartJob(cmd, true)
	if err != nil {
		return nil, err
	}
	return &tie{job}, nil
}

// startAtTerminal runs cmd at the terminal of qfiles and returns what comes after its end. It shares the console, so it
// gets the keys while qfiles reads none.
func startAtTerminal(cmd *exec.Cmd) (release func(), err error) {
	t, err := startTied(cmd)
	if err != nil {
		return nil, err
	}
	return t.release, nil
}

// quit and kill end ssh with everything it started. Windows has no way to ask a program without a window.
func (t *tie) quit() { t.job.Kill() }
func (t *tie) kill() { t.job.Kill() }

// release comes after the end of ssh and takes what it left behind.
func (t *tie) release() { t.job.Close() }

func ownSession() *syscall.SysProcAttr { return local.OwnConsole() }
