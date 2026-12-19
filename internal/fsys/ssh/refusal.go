package ssh

import (
	"context"
	"errors"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// Where every session logs in itself, an operation can need several logins, also ones nobody has asked for.

// refusal is an operation in which a login to a host came to nothing.
type refusal struct {
	operation *fsys.Operation
	host      string
}

// hopeless returns why a login for ctx needs no try: the person or the host said no in the same operation, or nobody may
// be asked for a host that wants an answer. Another try would only look like an attack there. The lock of the Pool
// covers it.
func (p *Pool) hopeless(ctx context.Context, host string) error {
	if err := p.refusals[refusal{fsys.OperationOf(ctx), host}]; err != nil {
		return err
	}
	if p.ownLogins && fsys.IsQuiet(ctx) && p.asking[host] {
		return &Error{Host: host, Kind: fsys.ErrUnasked}
	}
	return nil
}

// remember keeps what the end of a login says about the next ones. asked says that ssh wanted an answer for it.
func (p *Pool) remember(ctx context.Context, host string, asked bool, err error) {
	if !p.ownLogins {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if asked || errors.Is(err, fsys.ErrUnasked) {
		p.asking[host] = true
	} else if err == nil && !fsys.IsQuiet(ctx) {
		delete(p.asking, host)
	}
	key := refusal{fsys.OperationOf(ctx), host}
	if key.operation == nil || p.refusals[key] != nil || !errors.Is(err, ErrDeclined) && !errors.Is(err, ErrLogin) {
		return
	}
	p.refusals[key] = err
	key.operation.After(func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.refusals, key)
	})
}

// unasked turns the failure of a login for a call of fsys.Quiet into fsys.ErrUnasked where a person might have helped.
func unasked(ctx context.Context, err error) error {
	var e *Error
	if fsys.IsQuiet(ctx) && errors.As(err, &e) && e.Kind == ErrLogin {
		return &Error{Host: e.Host, Kind: fsys.ErrUnasked}
	}
	return err
}
