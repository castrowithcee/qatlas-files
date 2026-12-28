package ssh

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// stopDelay is how long ssh may take to end by itself.
const stopDelay = 2 * time.Second

// process is a running ssh. It has no terminal to ask at, and it ends with this program, whatever ends that.
type process struct {
	host  string
	cmd   *exec.Cmd
	said  tail
	ended chan struct{}
	tie   *tie
}

// newProcess returns an ssh that has not started, so that the caller may still connect its streams.
func newProcess(host, program string, args, env []string) *process {
	p := &process{host: host, cmd: tied(program, args), ended: make(chan struct{})}
	p.cmd.Env, p.cmd.Stderr, p.cmd.WaitDelay = env, &p.said, time.Second
	return p
}

// start runs it. after comes with its end, before anyone hears of that.
func (p *process) start(after func()) error {
	var err error
	if p.tie, err = startTied(p.cmd); err != nil {
		return err
	}
	go func() {
		_ = p.cmd.Wait()
		p.tie.release()
		after()
		close(p.ended)
	}()
	return nil
}

func (p *process) alive() bool {
	select {
	case <-p.ended:
		return false
	default:
		return true
	}
}

// stop ends ssh with everything it started and waits for that.
func (p *process) stop() {
	if !p.alive() {
		return
	}
	p.tie.quit()
	select {
	case <-p.ended:
	case <-time.After(stopDelay):
		p.tie.kill()
		<-p.ended
	}
}

// await returns once up says that the host has accepted the login. The end of ctx ends the login.
func (p *process) await(ctx context.Context, up func() bool) error {
	look := time.NewTicker(20 * time.Millisecond)
	defer look.Stop()
	for {
		select {
		case <-ctx.Done():
			p.stop()
			return context.Cause(ctx)
		case <-p.ended:
			// A declined question ends ssh as well, so both may be ready.
			if ctx.Err() != nil {
				return context.Cause(ctx)
			}
			return p.failure()
		case <-look.C:
			if up() {
				return nil
			}
		}
	}
}

// failure is why the login did not succeed.
func (p *process) failure() error {
	said := p.said.String()
	e := &Error{Host: p.host, Kind: ErrConnect, Detail: lastLines(said)}
	switch {
	case keyRefused(said) && strings.Contains(said, "HOST IDENTIFICATION HAS CHANGED"):
		e.Kind, e.Detail = ErrKeyChanged, changedKey(said)
	case strings.Contains(e.Detail, "Permission denied ("):
		e.Kind = ErrLogin
	}
	return e
}

// loss is why the connection ended.
func (p *process) loss() error {
	return &Error{Host: p.host, Kind: fsys.ErrDisconnected, Detail: lastLines(p.said.String())}
}
