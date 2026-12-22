package ssh

import (
	"context"
	"errors"
	"net"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
)

// master is the ssh that holds the connection to a host. The socket appears once the login has succeeded.
type master struct {
	*process
	socket string
	// agent says that sessions may use the ssh-agent of this device, as the configuration wants it.
	agent bool
}

func startMaster(program, host string, g *gear, config ...string) (*master, error) {
	args := slices.Concat(config, []string{"-N", "-T", "-x", "-S", strings.ReplaceAll(g.base, "%", "%%"),
		"-o", "ControlMaster=yes", "-o", "ControlPersist=no"}, g.options, destination(host))
	m := &master{process: newProcess(host, program, args, g.env), socket: g.base, agent: g.agent}
	if err := m.start(func() { _ = os.Remove(m.socket) }); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *master) gone() <-chan struct{} { return m.ended }

// alive asks the socket as well: ssh gives it up before its sessions end, and may itself take a while to end after that.
// A socket that an ssh left behind refuses.
func (m *master) alive() bool {
	if !m.process.alive() {
		return false
	}
	c, err := net.Dial("unix", m.socket)
	if err == nil {
		_ = c.Close()
	}
	return !errors.Is(err, syscall.ENOENT) && !errors.Is(err, syscall.ECONNREFUSED)
}

// up reports whether the connection takes sessions.
func (m *master) up() bool {
	_, err := os.Stat(m.socket)
	return err == nil
}

// wait returns once the host has accepted the login. The end of ctx ends the login.
func (m *master) wait(ctx context.Context) error { return m.await(ctx, m.up) }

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

// environment is the one of qfiles with env in place of its own way to ask. Without a helper ssh asks at its terminal.
func environment(helper string, env []string) []string {
	out := slices.DeleteFunc(os.Environ(), func(e string) bool {
		return strings.HasPrefix(e, "SSH_ASKPASS") || strings.HasPrefix(e, channelEnv)
	})
	if helper == "" {
		return append(out, "SSH_ASKPASS_REQUIRE=never")
	}
	out = append(out, env...)
	// Before OpenSSH 8.4 only DISPLAY and a missing terminal make ssh ask through the helper.
	if os.Getenv("DISPLAY") == "" {
		out = append(out, "DISPLAY=:0")
	}
	return append(out, "SSH_ASKPASS="+helper, "SSH_ASKPASS_REQUIRE=force")
}
