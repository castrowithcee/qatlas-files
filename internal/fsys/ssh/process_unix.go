//go:build unix

package ssh

import (
	"os"
	"os/exec"
	"syscall"
)

// ownLogins says that the ssh of this system cannot share a connection.
const ownLogins = false

// guard runs ssh and ends it as soon as descriptor 3 closes. That happens with the end of qfiles whatever ends it,
// so no login outlives it. Descriptor 4 hands the input on, which a shell takes from a program in the background.
const guard = `exec 4<&0
"$@" <&4 3<&- 4<&- & ssh=$!
{ cat >/dev/null; kill 0; } <&3 4<&- >/dev/null 2>&1 &
exec 3<&- 4<&- </dev/null
wait "$ssh"`

// tie holds an ssh to the life of this program.
type tie struct {
	group int
	life  *os.File
}

// tied is the command for startTied.
func tied(program string, args []string) *exec.Cmd {
	cmd := exec.Command("/bin/sh", append([]string{"-c", guard, "sh", program}, args...)...)
	cmd.SysProcAttr = ownSession()
	return cmd
}

func startTied(cmd *exec.Cmd) (*tie, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	cmd.ExtraFiles = []*os.File{r}
	if err := cmd.Start(); err != nil {
		_ = w.Close()
		return nil, err
	}
	return &tie{group: cmd.Process.Pid, life: w}, nil
}

// startAtTerminal runs cmd at the terminal of qfiles and returns what comes after its end. The end of the terminal ends
// it, as it does every program there.
func startAtTerminal(cmd *exec.Cmd) (release func(), err error) { return func() {}, cmd.Start() }

// quit and kill reach ssh with everything it started.
func (t *tie) quit() { _ = syscall.Kill(-t.group, syscall.SIGTERM) }
func (t *tie) kill() { _ = syscall.Kill(-t.group, syscall.SIGKILL) }

// release comes after the end of ssh and takes what it left behind.
func (t *tie) release() {
	t.kill()
	_ = t.life.Close()
}

// ownSession keeps a program away from the terminal of qfiles.
func ownSession() *syscall.SysProcAttr { return &syscall.SysProcAttr{Setsid: true} }
