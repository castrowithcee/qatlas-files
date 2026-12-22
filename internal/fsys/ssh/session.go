package ssh

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

const (
	// maxCommands is how many commands run on a host at once. OpenSSH takes 10 sessions over one connection; the
	// rest is for files and for ending a command.
	maxCommands = 7
	// maxCommandLine is a little less than Linux takes as one argument.
	maxCommandLine = 120_000
	// killDelay is how long a cancelled command may clean up.
	killDelay = 2 * time.Second
)

// Host is one host of a Pool. Every call connects where there is no connection, and then may ask the person.
type Host struct {
	pool *Pool
	name string
	// commands limits those at once.
	commands chan struct{}
	device   *local.FS
}

// Host returns the host name. Keep it, because it limits the commands that run at once.
func (p *Pool) Host(name string) *Host {
	limit := maxCommands
	if p.ownLogins {
		limit = maxOwnCommands
	}
	return &Host{pool: p, name: name, commands: make(chan struct{}, limit), device: local.New()}
}

// direct connects and returns the connection where every session logs in itself.
func (h *Host) direct(ctx context.Context) (*direct, error) {
	if err := h.pool.Connect(ctx, h.name); err != nil {
		return nil, err
	}
	d, ok := h.pool.link(h.name).(*direct)
	if !ok {
		return nil, &Error{Host: h.name, Kind: fsys.ErrDisconnected}
	}
	return d, nil
}

// shell connects and returns a shell for commands with the connection it belongs to.
func (h *Host) shell(ctx context.Context) (*direct, *session, error) {
	for again := false; ; again = true {
		d, err := h.direct(ctx)
		if err != nil {
			return nil, nil, err
		}
		s, err := d.shell(ctx)
		// The connection may end in this moment. Nothing has run yet, so a new one does as well.
		if err == nil || again || ctx.Err() != nil || d.life.Err() == nil {
			return d, s, err
		}
	}
}

// session connects and returns the arguments of ssh for a session over the connection it returns.
func (h *Host) session(ctx context.Context, flags []string, command string) (*master, []string, error) {
	if err := h.pool.Connect(ctx, h.name); err != nil {
		return nil, nil, err
	}
	m, _ := h.pool.link(h.name).(*master)
	args, err := h.over(m, append(flags, "--", "host", command)...)
	return m, args, err
}

// over returns the arguments of ssh for rest over the connection m, nil for none. It reads no configuration, since the
// connection has it already, and never logs in itself: without the connection it fails.
func (h *Host) over(m *master, rest ...string) ([]string, error) {
	program, err := h.pool.lookUp(h.name)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, &Error{Host: h.name, Kind: fsys.ErrDisconnected}
	}
	args := []string{program, "-F", "none", "-T", "-S", strings.ReplaceAll(m.socket, "%", "%%"),
		"-o", "ControlMaster=no", "-o", "ProxyCommand=false", "-o", "BatchMode=yes", "-o", "LogLevel=ERROR"}
	if m.agent {
		args = append(args, "-A")
	}
	return append(args, rest...), nil
}

// Serve starts the SFTP service of the host.
func (h *Host) Serve(ctx context.Context) (io.ReadWriteCloser, error) {
	if h.pool.ownLogins {
		d, err := h.direct(ctx)
		if err != nil {
			return nil, err
		}
		return d.serve(ctx)
	}
	_, args, err := h.session(ctx, []string{"-s"}, "sftp")
	if err != nil {
		return nil, err
	}
	s := &service{said: &tail{}}
	s.ReadWriteCloser, err = local.Start(args, s.said)
	return s, err
}

// Start runs script in the standard shell of the host and returns its input and output. What the start files of the
// user write may come before its output. The host closes the input when the connection ends.
func (h *Host) Start(ctx context.Context, script string, said io.Writer) (io.ReadWriteCloser, error) {
	if h.pool.ownLogins {
		d, s, err := h.shell(ctx)
		if err != nil {
			return nil, err
		}
		d.lose()
		return s.become(script, said), nil
	}
	_, args, err := h.session(ctx, nil, shellLine(script))
	if err != nil {
		return nil, err
	}
	return local.Start(args, said)
}

// service is a running SFTP session.
type service struct {
	io.ReadWriteCloser
	said *tail
}

// Read ends with what ssh says about the reason.
func (s *service) Read(p []byte) (int, error) {
	n, err := s.ReadWriteCloser.Read(p)
	if err != nil {
		if said := lastLines(s.said.String()); said != "" {
			err = errors.New(said)
		}
	}
	return n, err
}

// Run implements fsys.Runner.
func (h *Host) Run(ctx context.Context, c fsys.Command) (int, error) {
	name := ""
	if len(c.Args) > 0 {
		name = c.Args[0]
	}
	fail := func(kind, err error) (int, error) {
		return 0, &fsys.Error{Op: fsys.OpRun, Path: name, Kind: kind, Err: err}
	}
	if err := ctx.Err(); err != nil {
		return fail(nil, err)
	}
	r := &remoteRun{host: h, name: name, out: start{mark: rand.Text(), to: c.Stdout, named: make(chan struct{})}}
	line, err := remoteCommand(r.out.mark, c)
	if err != nil {
		return fail(fsys.ErrInvalid, err)
	}
	select {
	case h.commands <- struct{}{}:
		defer func() { <-h.commands }()
	case <-ctx.Done():
		return fail(nil, ctx.Err())
	}
	if h.pool.ownLogins {
		return h.runInShell(ctx, c)
	}
	m, args, err := h.session(ctx, nil, line)
	if err != nil && ctx.Err() == nil {
		return fail(fsys.ErrDisconnected, err)
	}
	code := 0
	if err == nil {
		r.over = m
		code, err = r.run(ctx, fsys.Command{Args: args, Stdin: c.Stdin, Stdout: &r.out, Stderr: c.Stderr})
	}
	if ctx.Err() != nil {
		return fail(nil, ctx.Err())
	}
	return r.result(ctx, code, err)
}

// result tells the end of the command from a failure of the way there.
func (r *remoteRun) result(ctx context.Context, code int, err error) (int, error) {
	out := &fsys.Error{Op: fsys.OpRun, Path: r.name}
	var own *fsys.Error
	switch {
	case refused(r.name, code) != nil:
		return code, refused(r.name, code)
	case errors.As(err, &own):
		code, out.Kind, out.Err = 0, own.Kind, own.Err
	case err != nil:
		return 0, err
	case code == 255 && !r.host.reachable(ctx, r.over):
		code, out.Kind = 0, fsys.ErrDisconnected
	case !r.out.found():
		code, out.Err = 0, errNoCommands
	default:
		return code, nil
	}
	return code, out
}

// refused is what the codes of a shell for a program that did not start mean, nil for any other.
func refused(name string, code int) error {
	switch code {
	case 126:
		return &fsys.Error{Op: fsys.OpRun, Path: name, Kind: fsys.ErrPermission}
	case 127:
		return &fsys.Error{Op: fsys.OpRun, Path: name, Kind: fsys.ErrNotExist}
	}
	return nil
}

// errNoCommands is for a host that lets a user in and then starts something else than a shell.
var errNoCommands = errors.New("the host runs no commands for this user")

// remoteRun is one command on the host. The local ssh alone cannot end it: the host goes on when a session without
// a terminal closes.
type remoteRun struct {
	host *Host
	name string
	// over is the connection it runs over. The host may have another one by the time it ends.
	over *master
	out  start
}

func (r *remoteRun) run(ctx context.Context, c fsys.Command) (int, error) {
	local, stop := context.WithCancel(context.WithoutCancel(ctx))
	defer stop()
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-ctx.Done():
			r.end()
			stop()
		case <-done:
		}
	}()
	code, err := r.host.device.Run(local, c)
	close(done)
	<-stopped
	var own *fsys.Error
	if err != nil && ctx.Err() == nil && !errors.As(err, &own) {
		// A stream of the caller broke, which ended only the local ssh.
		r.end()
	}
	return code, err
}

// end stops the command on the host with everything in its process group.
func (r *remoteRun) end() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*killDelay)
	defer cancel()
	// Right after the start the host may not have named the process yet.
	select {
	case <-r.out.named:
	case <-time.After(killDelay):
		return
	}
	pid := r.out.pid()
	m, _ := r.host.pool.link(r.host.name).(*master)
	args, err := r.host.over(m, "-n", "--", "host", fmt.Sprintf(
		"exec /bin/sh -c 'kill -TERM -%[1]d; i=0; while kill -0 -%[1]d && [ $i -lt %[2]d ]; do i=$((i+1)); sleep 1; done; kill -KILL -%[1]d' >/dev/null 2>&1",
		pid, int(killDelay.Seconds())))
	if err == nil {
		_, _ = r.host.device.Run(ctx, fsys.Command{Args: args})
	}
}

// reachable reports whether the connection m still stands, which an exit code of 255 leaves open.
func (h *Host) reachable(ctx context.Context, m *master) bool {
	args, err := h.over(m, "-O", "check", "--", "host")
	if err != nil {
		return false
	}
	code, err := h.device.Run(ctx, fsys.Command{Args: args})
	return err == nil && code == 0
}

// remoteCommand is c as one line for the shell of the user. It first writes mark and its process group to the standard
// output, because a start file of the user may have written something before.
func remoteCommand(mark string, c fsys.Command) (string, error) {
	script, err := commandScript(c)
	if err != nil {
		return "", err
	}
	return shellLine("echo " + mark + " $$\n" + script), nil
}

// commandScript is c as a program for the standard shell.
//
// A subshell runs the command as a program, never as a builtin, and the shell around it turns the end by a signal into
// an exit code.
func commandScript(c fsys.Command) (string, error) {
	if len(c.Args) == 0 || c.Args[0] == "" || strings.HasPrefix(c.Args[0], "-") {
		return "", errors.New("no program")
	}
	var p strings.Builder
	if c.Dir != "" {
		if !strings.HasPrefix(c.Dir, "/") {
			return "", fmt.Errorf("the directory %q is not absolute", c.Dir)
		}
		fmt.Fprintf(&p, "cd %[1]s || { [ -d %[1]s ] && exit 126; exit 127; }\n", quote(c.Dir))
	}
	if strings.Contains(c.Args[0], "/") {
		// The shell of macOS says otherwise that the user may not run it.
		fmt.Fprintf(&p, "[ -e %s ] || exit 127\n", quote(c.Args[0]))
	}
	p.WriteString("(exec")
	for _, arg := range c.Args {
		p.WriteString(" " + quote(arg))
	}
	p.WriteString(")\nexit $?")
	if strings.ContainsRune(p.String(), 0) {
		return "", errors.New("an argument holds a zero byte")
	}
	if len(shellLine(p.String())) > maxCommandLine {
		return "", errors.New("the arguments are too long")
	}
	return p.String(), nil
}

// shellLine is the line for the shell of the user, whichever that is, that runs script in the standard shell. It has no
// character that any shell reads in another way within single quotes; the script in it goes through printf.
func shellLine(script string) string {
	return `exec /bin/sh -c 'eval "$(printf %b "$1")"' sh '` + encode(script) + "'"
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// encode writes every byte but the harmless ones the way printf %b reads it.
func encode(s string) string {
	var out strings.Builder
	for _, b := range []byte(s) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.IndexByte(" ./_-=:,+@", b) >= 0 {
			out.WriteByte(b)
		} else {
			fmt.Fprintf(&out, `\0%03o`, b)
		}
	}
	return out.String()
}

// start reads the line with the mark off the output and passes on what follows.
type start struct {
	mark string
	to   io.Writer

	head []byte
	// named closes once group is known.
	named chan struct{}
	mu    sync.Mutex
	group int
}

// maxNoise bounds what may come before the mark.
const maxNoise = 64 << 10

func (s *start) Write(p []byte) (int, error) {
	rest := p
	if !s.found() {
		s.head = append(s.head, p...)
		at := bytes.Index(s.head, []byte(s.mark+" "))
		end := -1
		if at >= 0 {
			end = bytes.IndexByte(s.head[at:], '\n')
		}
		if end < 0 {
			if len(s.head) > maxNoise {
				return 0, errors.New("the start files of the user write too much")
			}
			return len(p), nil
		}
		pid, err := strconv.Atoi(strings.TrimSpace(string(s.head[at+len(s.mark) : at+end])))
		if err != nil || pid <= 1 {
			return 0, errors.New("the host names no process")
		}
		rest = s.head[at+end+1:]
		s.mu.Lock()
		s.group, s.head = pid, nil
		s.mu.Unlock()
		close(s.named)
	}
	if len(rest) == 0 || s.to == nil {
		return len(p), nil
	}
	if _, err := s.to.Write(rest); err != nil {
		return 0, err
	}
	return len(p), nil
}

func (s *start) pid() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.group
}

func (s *start) found() bool { return s.pid() > 0 }
