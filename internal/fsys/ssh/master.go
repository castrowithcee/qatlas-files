package ssh

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// stopDelay is how long ssh may take to end by itself.
const stopDelay = 2 * time.Second

// guard runs ssh and ends it as soon as descriptor 3 closes. That happens with the end of qfiles whatever ends it,
// so no login outlives it.
const guard = `"$@" 3<&- & ssh=$!
{ cat >/dev/null; kill 0; } <&3 2>/dev/null &
exec 3<&-
wait "$ssh"`

// master is the ssh that holds the connection to a host.
type master struct {
	host   string
	socket string
	// agent says that sessions may use the ssh-agent of this device, as the configuration wants it.
	agent bool
	cmd   *exec.Cmd
	life  *os.File
	said  tail
	ended chan struct{}
}

// startMaster starts ssh in a session of its own, so it has no terminal to ask at. The socket appears once the login
// has succeeded.
func startMaster(program, host, socket string, set Settings, keys *agentSocket, env []string) (*master, error) {
	args := append([]string{"-c", guard, "sh", program, "-N", "-T", "-x",
		"-S", strings.ReplaceAll(socket, "%", "%%"), "-o", "ControlMaster=yes", "-o", "ControlPersist=no"}, set.options()...)
	if keys != nil {
		args, env = append(args, keys.options...), withAgent(env, keys.env)
	}
	m := &master{host: host, socket: socket, agent: set.agent, ended: make(chan struct{})}
	m.cmd = exec.Command("/bin/sh", append(args, destination(host)...)...)
	m.cmd.Env = env
	m.cmd.Stderr = &m.said
	m.cmd.SysProcAttr = ownSession()
	m.cmd.WaitDelay = time.Second
	r, w, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	defer r.Close()
	m.cmd.ExtraFiles, m.life = []*os.File{r}, w
	if err := m.cmd.Start(); err != nil {
		_ = w.Close()
		return nil, err
	}
	go func() {
		_ = m.cmd.Wait()
		m.signal(syscall.SIGKILL)
		_ = m.life.Close()
		_ = os.Remove(m.socket)
		close(m.ended)
	}()
	return m, nil
}

// signal reaches ssh with everything it started.
func (m *master) signal(s syscall.Signal) { signalGroup(m.cmd.Process.Pid, s) }

// stop ends the connection and waits for it.
func (m *master) stop() {
	select {
	case <-m.ended:
		return
	default:
	}
	m.signal(syscall.SIGTERM)
	select {
	case <-m.ended:
	case <-time.After(stopDelay):
		m.signal(syscall.SIGKILL)
		<-m.ended
	}
}

// up reports whether the connection takes sessions.
func (m *master) up() bool {
	_, err := os.Stat(m.socket)
	return err == nil
}

// wait returns once the host has accepted the login. The end of ctx ends the login.
func (m *master) wait(ctx context.Context) error {
	look := time.NewTicker(20 * time.Millisecond)
	defer look.Stop()
	for {
		select {
		case <-ctx.Done():
			m.stop()
			return context.Cause(ctx)
		case <-m.ended:
			// A declined question ends ssh as well, so both may be ready.
			if ctx.Err() != nil {
				return context.Cause(ctx)
			}
			return m.failure()
		case <-look.C:
			if m.up() {
				return nil
			}
		}
	}
}

// failure is why the login did not succeed.
func (m *master) failure() error {
	said := m.said.String()
	e := &Error{Host: m.host, Kind: ErrConnect, Detail: lastLines(said)}
	switch {
	case keyRefused(said) && strings.Contains(said, "HOST IDENTIFICATION HAS CHANGED"):
		e.Kind, e.Detail = ErrKeyChanged, changedKey(said)
	case strings.Contains(e.Detail, "Permission denied ("):
		e.Kind = ErrLogin
	}
	return e
}

// keyRefused reports whether ssh ended over the key of the host. The host speaks only after that check, so it cannot
// fake this with a banner. The ssh for a jump host says it first, and the one behind it only loses its connection.
func keyRefused(said string) bool {
	all := lines(said)
	for len(all) > 0 && (strings.HasPrefix(all[len(all)-1], "kex_exchange_identification: ") ||
		strings.HasPrefix(all[len(all)-1], "Connection closed by UNKNOWN ")) {
		all = all[:len(all)-1]
	}
	return len(all) > 0 && all[len(all)-1] == "Host key verification failed."
}

// loss is why the connection ended.
func (m *master) loss() error {
	return &Error{Host: m.host, Kind: fsys.ErrDisconnected, Detail: lastLines(m.said.String())}
}

// changedKey keeps the fingerprint and the place of the known key from the warning of ssh.
func changedKey(said string) string {
	var out []string
	for _, line := range lines(said) {
		if strings.HasPrefix(line, "SHA256:") || strings.HasPrefix(line, "Offending ") {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// lastLines are the last lines ssh wrote, where the reason stands.
func lastLines(said string) string {
	all := lines(said)
	return strings.Join(all[max(0, len(all)-2):], "\n")
}

func lines(text string) []string {
	var out []string
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out
}

// tail keeps the end of what is written to it.
type tail struct {
	mu   sync.Mutex
	kept []byte
}

const tailSize = 16 << 10

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.kept = append(t.kept, p...)
	t.kept = slices.Clone(t.kept[max(0, len(t.kept)-tailSize):])
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.kept)
}

// environment is the one of qfiles with env in place of its own way to ask.
func environment(helper string, env []string) []string {
	out := slices.DeleteFunc(os.Environ(), func(e string) bool {
		return strings.HasPrefix(e, "SSH_ASKPASS") || strings.HasPrefix(e, channelEnv)
	})
	out = append(out, env...)
	// Before OpenSSH 8.4 only DISPLAY and a missing terminal make ssh ask through the helper.
	if os.Getenv("DISPLAY") == "" {
		out = append(out, "DISPLAY=:0")
	}
	return append(out, "SSH_ASKPASS="+helper, "SSH_ASKPASS_REQUIRE=force")
}
