package ssh

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/castrowithcee/qatlas-kit/localipc"
)

// Keys offers keys for a login beside those ssh finds itself.
type Keys interface {
	// For returns the agent for a login to hosts, the target and those on the way there, or nil to leave ssh alone.
	// own is the socket of the ssh-agent ssh would use, empty for none. ctx ends with the login.
	For(ctx context.Context, hosts []string, own string) Login
}

// Login is an ssh-agent for one login. It includes the keys of the agent whose place it takes.
type Login interface {
	// Public are the public halves of the keys it adds, as lines of authorized_keys.
	Public() []string
	// Serve speaks the protocol of the ssh-agent until conn ends.
	Serve(conn net.Conn)
}

// AttachKeys names what offers more keys. It comes before the first Connect.
func (p *Pool) AttachKeys(k Keys) { p.keys = k }

// agentSocket is the running agent of one login.
type agentSocket struct {
	options []string
	// env replaces the socket in the environment of ssh, empty for leaving it.
	env    string
	listen net.Listener
	// files hold public halves, because ssh can be told to use only keys it finds in a file.
	files   []string
	stop    context.CancelFunc
	serving sync.WaitGroup
}

// serveKeys starts the agent for a login, or returns nil where none is needed. The agent of a session on the host
// stays the one of the person: ssh forwards that by its path and never the one here.
func (p *Pool) serveKeys(ctx context.Context, program, host, base string, set *Settings) (*agentSocket, error) {
	own, known := set.socketOf(set.identityAgent, os.Getenv("SSH_AUTH_SOCK"))
	forward, alsoKnown := set.socketOf(set.forward, own)
	if p.keys == nil || !known || !alsoKnown {
		return nil, nil
	}
	ctx, stop := context.WithCancel(ctx)
	login := p.keys.For(ctx, append([]string{host}, set.hops()...), own)
	if login == nil {
		stop()
		return nil, nil
	}
	a := &agentSocket{stop: stop}
	path := base + ".k"
	l, err := net.Listen("unix", path)
	if err != nil {
		stop()
		return nil, err
	}
	a.listen = l
	a.options = []string{"-o", "IdentityAgent=" + optionPath(path)}
	if set.agent {
		value := "no"
		if set.agent = forward != "" && forwards(ctx, program, forward); set.agent {
			value = optionPath(forward)
		}
		a.options = append(a.options, "-o", "ForwardAgent="+value)
	}
	if set.Jump != "" {
		// The ssh for a jump host reads its own configuration, and it only passes a connection on.
		a.env = path
	}
	a.serving.Go(func() { a.accept(ctx, login) })
	if set.onlyFiles {
		if err := a.nameKeys(base, set.files, login.Public()); err != nil {
			a.close()
			return nil, err
		}
	}
	return a, nil
}

func (a *agentSocket) accept(ctx context.Context, login Login) {
	for {
		conn, err := a.listen.Accept()
		if err != nil {
			return
		}
		if !sameUser(conn, os.Getuid()) {
			_ = conn.Close()
			continue
		}
		a.serving.Go(func() {
			defer conn.Close()
			defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
			login.Serve(conn)
		})
	}
}

// sameUser reports whether the process at the other end runs as uid. The folder of the socket is private as well, but
// that alone is no proof.
func sameUser(conn net.Conn, uid int) bool {
	peer, err := localipc.PeerUID(conn)
	return err == nil && int64(peer) == int64(uid)
}

// nameKeys is for IdentitiesOnly, with which ssh uses only keys of the agent whose public half it has in a file.
func (a *agentSocket) nameKeys(base string, files, public []string) error {
	for i, line := range public {
		name := base + "-" + strconv.Itoa(i) + ".pub"
		if err := os.WriteFile(name, []byte(line+"\n"), 0o600); err != nil {
			return err
		}
		a.files = append(a.files, name)
		a.options = append(a.options, "-o", "IdentityFile="+optionPath(name))
	}
	// Naming one file takes away those ssh looks for by itself.
	for _, name := range files {
		a.options = append(a.options, "-o", "IdentityFile="+quoteOption(name))
	}
	return nil
}

// close ends the agent with everything it waits for. ssh needs it only until the login is over.
func (a *agentSocket) close() {
	if a == nil {
		return
	}
	a.stop()
	_ = a.listen.Close()
	for _, name := range a.files {
		_ = os.Remove(name)
	}
	a.serving.Wait()
}

// optionPath writes a path as the value of an option, where a percent sign begins something else.
func optionPath(path string) string { return quoteOption(strings.ReplaceAll(path, "%", "%%")) }

func quoteOption(value string) string { return `"` + value + `"` }

// forwards reports whether this ssh can forward an agent by its path, which came with OpenSSH 8.2.
func forwards(ctx context.Context, program, path string) bool {
	cmd := exec.CommandContext(ctx, program, "-G", "-F", "none", "-o", "ForwardAgent="+optionPath(path), "--", "host")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Run() == nil
}

// socketOf is the socket the value of an option means, where SSH_AUTH_SOCK holds env. known is false for a path with
// something in it only ssh can fill in.
func (s *Settings) socketOf(value, env string) (socket string, known bool) {
	switch {
	case value == "", value == "SSH_AUTH_SOCK", value == "yes":
		return env, true
	case value == "none", value == "no":
		return "", true
	case strings.Contains(value, "${"):
		return "", false
	case strings.HasPrefix(value, "$"):
		return os.Getenv(value[1:]), true
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	if rest, ok := strings.CutPrefix(value, "~/"); ok {
		value = filepath.Join(home, rest)
	}
	value = strings.NewReplacer("%%", "%", "%d", home, "%h", s.HostName, "%i", strconv.Itoa(os.Getuid()), "%p", s.Port,
		"%r", s.User).Replace(value)
	return value, filepath.IsAbs(value) && !strings.Contains(value, "%")
}

// hops are the hosts on the way to the target.
func (s *Settings) hops() []string {
	if s.Jump == "" {
		return nil
	}
	return strings.Split(s.Jump, ",")
}

// withAgent is env with the socket in place of the one of the person.
func withAgent(env []string, socket string) []string {
	if socket == "" {
		return env
	}
	env = slices.DeleteFunc(slices.Clone(env), func(e string) bool { return strings.HasPrefix(e, "SSH_AUTH_SOCK=") })
	return append(env, "SSH_AUTH_SOCK="+socket)
}
