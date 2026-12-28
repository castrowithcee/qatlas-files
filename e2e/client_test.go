package e2e

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-kit/ptytest"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// keySave is ctrl+s, which saves in the editor and answers a form.
const keySave = "\x13"

// stepTimeout bounds each wait and each helper command before scaling.
const stepTimeout = 15 * time.Second

// agentOnly is the suffix of a second configuration that names no key file. An option cannot do that, since ssh
// adds key files up.
const agentOnly = "-agent"

// client is the machine a section works on: a home of its own with its own SSH configuration and agent.
type client struct {
	home string
	env  []string // the complete environment of every program it starts
}

// newClient makes an empty home. With hosts, ssh reaches each of them under its name.
func newClient(t *testing.T, h *hosts) *client {
	t.Helper()
	// t.TempDir is too long for the path of a Unix socket.
	home, err := os.MkdirTemp("", "qf")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	bin := filepath.Join(home, "bin")
	c := &client{home: home, env: append([]string{"HOME=" + home, "SHELL=/bin/sh", "TERM=xterm-256color", "LANG=C.UTF-8", "TZ=UTC"}, systemEnv(home, bin)...)}
	if h != nil {
		c.setUpSSH(t, h, bin)
	}
	return c
}

func (c *client) setUpSSH(t *testing.T, h *hosts, bin string) {
	t.Helper()
	dir := filepath.Join(c.home, ".ssh")
	config, known := filepath.Join(dir, "config"), filepath.Join(dir, "known_hosts")
	var cfg, keys strings.Builder
	for _, host := range h.all {
		fmt.Fprintf(&cfg, "Host %s\n  HostName 127.0.0.1\n  Port %s\n", host.name, host.port)
		for _, key := range host.keys {
			fmt.Fprintf(&keys, "[127.0.0.1]:%s %s\n", host.port, key)
		}
	}
	fmt.Fprintf(&cfg, "Host *\n  User %s\n  UserKnownHostsFile %s\n"+
		"  GlobalKnownHostsFile /dev/null\n  StrictHostKeyChecking yes\n  IdentityFile ", userPassword, known)
	// ssh takes the home from the account and not from $HOME, so only -F keeps it away from the real one.
	wrapper := fmt.Sprintf("#!/bin/sh\nexec /usr/bin/ssh -F '%s' \"$@\"\n", config)
	for _, d := range []string{dir, bin} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, config, cfg.String()+h.fileKey+"\n", 0o600)
	writeFile(t, config+agentOnly, cfg.String()+"none\n", 0o600)
	writeFile(t, known, keys.String(), 0o600)
	writeFile(t, filepath.Join(bin, "ssh"), wrapper, 0o700)
	c.startAgent(t, h.agentKey)
}

// startAgent runs an ssh-agent that holds only the key.
func (c *client) startAgent(t *testing.T, key string) {
	t.Helper()
	sock := filepath.Join(c.home, "agent.sock")
	agent := exec.Command("ssh-agent", "-D", "-a", sock)
	agent.Env = c.env
	if err := agent.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = agent.Process.Kill(); _ = agent.Wait() })
	c.env = append(c.env, "SSH_AUTH_SOCK="+sock)
	testwait.Until(t, stepTimeout, "the ssh-agent", func() bool { _, err := os.Stat(sock); return err == nil })
	if out, err := c.run(t, "", "ssh-add", "-q", key); err != nil {
		t.Fatalf("ssh-add: %v\n%s", err, out)
	}
}

// run runs a program without a terminal and returns its standard output, with its standard error in err.
func (c *client) run(t *testing.T, stdin, name string, args ...string) (string, error) {
	t.Helper()
	return runCommand(t, c.env, stdin, name, args...)
}

// sh runs a script in the shell of the tests, which the runner has on Windows as well.
func (c *client) sh(t *testing.T, script string, args ...string) (string, error) {
	t.Helper()
	return c.run(t, "", shell(t), append([]string{"-c", script, "sh"}, args...)...)
}

// terminal is a program at a pseudo-terminal. Its methods fail the test instead of returning an error.
type terminal struct {
	t    *testing.T
	term *ptytest.Terminal
	// read is how much of the output waitNext has passed, and seen how many toasts waitToast has.
	read, seen int
	screen     *screen
	// before is what the screen showed when the last of these waits ended.
	before string
}

// programFile is the file of a program of this name on this system.
func programFile(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// start runs a program, given by its path or its name in the bin folder of the client, at a terminal.
func (c *client) start(t *testing.T, name string, args ...string) *terminal {
	t.Helper()
	if !filepath.IsAbs(name) {
		name = filepath.Join(c.home, "bin", name)
	}
	size := ptytest.Size{Columns: 100, Rows: 30}
	term, err := ptytest.Start(ptytest.Command{Path: name, Args: args, Env: c.env, Dir: c.home, Size: size})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = term.Close() })
	return &terminal{t: t, term: term, screen: newScreen(size.Columns, size.Rows)}
}

// wait waits for done, which gets the output after the screen has taken it.
func (p *terminal) wait(d time.Duration, done func(out string) bool) error {
	return p.term.WaitFor(testwait.Scaled(d), func(out string) bool {
		p.screen.take(out)
		return done(out)
	})
}

// need is wait for what the test cannot go on without.
func (p *terminal) need(what string, done func(out string) bool) {
	p.t.Helper()
	if err := p.wait(stepTimeout, done); err != nil {
		p.t.Fatalf("waiting for %s: %v\n%s", what, err, p.report())
	}
}

// report is what a failure tells about the terminal.
func (p *terminal) report() string {
	p.screen.take(p.term.Output())
	return fmt.Sprintf("toasts %q, screen\n%s", p.screen.toasts, p.screen.text())
}

// waitFor waits until text has come, in one piece or as parts that the screen shows together.
func (p *terminal) waitFor(text string) {
	p.t.Helper()
	p.need(strconv.Quote(text), func(out string) bool { return strings.Contains(out, text) || p.screen.shows(text) })
}

// waitNext waits until text comes after what it found last.
func (p *terminal) waitNext(text string) {
	p.t.Helper()
	p.need(strconv.Quote(text), func(out string) bool {
		if i := strings.Index(out[p.read:], text); i >= 0 {
			p.read += i + len(text)
		} else if p.screen.shows(text) && !strings.Contains(p.before, text) {
			p.read = p.screen.read
		} else {
			return false
		}
		p.before = p.screen.text()
		return true
	})
}

// waitScreen waits until the screen shows text, no matter since when.
func (p *terminal) waitScreen(text string) {
	p.t.Helper()
	p.need(strconv.Quote(text)+" on the screen", func(string) bool { return p.screen.shows(text) })
}

// until waits for what the program does beside its output.
func (p *terminal) until(what string, done func() bool) {
	p.t.Helper()
	p.need(what, func(string) bool { return done() })
}

// waitToast waits for a toast that says text and came after the last one it found.
func (p *terminal) waitToast(text string) {
	p.t.Helper()
	p.need("a toast with "+strconv.Quote(text), p.nextToast(text))
}

func (p *terminal) nextToast(text string) func(string) bool {
	return func(string) bool {
		for i, toast := range p.screen.toasts[p.seen:] {
			if last := p.seen+i == len(p.screen.toasts)-1; toast.says(text) && (p.screen.settled || !last) {
				p.seen += i + 1
				p.read, p.before = max(p.read, toast.end), p.screen.text()
				return true
			}
		}
		return false
	}
}

// answer types text once qfiles asks question. qfiles ignores keys for a moment after a question came up.
func (p *terminal) answer(question, text string) {
	p.t.Helper()
	p.waitNext(question)
	time.Sleep(time.Second)
	p.send(text)
}

// send types text; the Enter key is "\r".
func (p *terminal) send(text string) {
	p.t.Helper()
	if _, err := p.term.Write([]byte(text)); err != nil {
		p.t.Fatal(err)
	}
}

// answerSecret types a secret once the program asks for it and no longer echoes input.
func (p *terminal) answerSecret(prompt, secret string) {
	p.t.Helper()
	p.waitFor(prompt)
	testwait.Until(p.t, stepTimeout, "echo to be off", func() bool { on, err := p.term.Echo(); return err == nil && !on })
	p.send(secret + "\r")
}

// exit waits for the end of the program and fails on another exit code.
func (p *terminal) exit(code int) {
	p.t.Helper()
	if got, err := p.term.Wait(testwait.Scaled(stepTimeout)); err != nil || got != code {
		p.t.Fatalf("exit code %d, want %d, err %v\n%s", got, code, err, p.report())
	}
}

func writeFile(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

func runCommand(t *testing.T, env []string, stdin, name string, args ...string) (string, error) {
	t.Helper()
	return runWithin(t, stepTimeout, env, stdin, name, args...)
}

func runWithin(t *testing.T, d time.Duration, env []string, stdin, name string, args ...string) (string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), testwait.Scaled(d))
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env, cmd.Stdin = env, strings.NewReader(stdin)
	// A process left in the background may keep the output open.
	cmd.WaitDelay = time.Second
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}
