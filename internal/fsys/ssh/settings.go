package ssh

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Settings are the values ssh uses for a host.
type Settings struct {
	User, HostName, Port string
	// Jump names the hosts in between, empty for none.
	Jump string

	// strict is how ssh treats the key of a host.
	strict string
	// alive and timeout say whether the configuration itself looks for a dead connection and limits the wait.
	alive, timeout bool
	// agent forwards the ssh-agent, and forward is the value that says so or names its socket.
	agent   bool
	forward string
	// identityAgent names the ssh-agent, empty for the one in the environment.
	identityAgent string
	// onlyFiles keeps ssh to the keys in files.
	onlyFiles bool
	files     []string
}

// Settings asks ssh for the values of host without connecting.
func (p *Pool) Settings(ctx context.Context, host string) (Settings, error) {
	program, err := p.lookUp(host)
	if err != nil {
		return Settings{}, err
	}
	return settings(ctx, program, host, p.configured()...)
}

func settings(ctx context.Context, program, host string, config ...string) (Settings, error) {
	cmd := exec.CommandContext(ctx, program, slices.Concat([]string{"-G"}, config, destination(host))...)
	// Without a terminal nothing the configuration runs can write into the interface.
	cmd.SysProcAttr = ownSession()
	cmd.WaitDelay = time.Second
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		if ctx.Err() != nil {
			return Settings{}, context.Cause(ctx)
		}
		return Settings{}, &Error{Host: host, Kind: ErrConnect, Detail: lastLines(errOut.String())}
	}
	return parseSettings(out.String()), nil
}

func parseSettings(out string) Settings {
	var s Settings
	for line := range strings.Lines(out) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), " ")
		switch key {
		case "user":
			s.User = value
		case "hostname":
			s.HostName = value
		case "port":
			s.Port = value
		case "proxyjump":
			if value != "none" {
				s.Jump = value
			}
		case "forwardagent":
			s.agent, s.forward = value != "no", value
		case "identityagent":
			s.identityAgent = value
		case "identitiesonly":
			s.onlyFiles = value == "yes"
		case "identityfile":
			s.files = append(s.files, value)
		case "stricthostkeychecking":
			s.strict = value
		case "serveraliveinterval":
			s.alive = value != "0"
		case "connecttimeout":
			s.timeout = value != "none" && value != "0"
		}
	}
	return s
}

// options are what qfiles adds to the configuration for the connection itself.
func (s Settings) options() []string {
	out := []string{
		// The reason for a failure comes from what ssh prints at this level.
		"-o", "LogLevel=INFO",
		// A forwarding would take the port from the shell session of the person.
		"-o", "ClearAllForwardings=yes",
		"-o", "RemoteCommand=none",
	}
	if !s.alive {
		out = append(out, "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=3")
	}
	if !s.timeout {
		out = append(out, "-o", "ConnectTimeout=30")
	}
	switch s.strict {
	case "no", "off", "false":
		// The same for a new host, but never a connection to one whose key has changed.
		out = append(out, "-o", "StrictHostKeyChecking=accept-new")
	}
	return out
}

// destination is host as arguments of ssh. A port follows the only colon; an IPv6 address has several.
func destination(host string) []string {
	if name, port, ok := strings.Cut(host, ":"); ok && name != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err == nil {
			return []string{"-p", port, "--", name}
		}
	}
	return []string{"--", host}
}
