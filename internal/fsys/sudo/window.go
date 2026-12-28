package sudo

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/admin"
)

// Window is the Opener for this device with Windows, see package admin.
type Window struct{}

// Start implements Starter. There is no sudo.
func (Window) Start(context.Context, string, io.Writer) (io.ReadWriteCloser, error) {
	return nil, &Error{Kind: fsys.ErrNotOnWindows}
}

// Available implements Opener.
func (Window) Available() error { return windowError(admin.Available()) }

// Open implements Opener.
func (Window) Open(ctx context.Context, limit time.Duration) (Service, error) {
	files, err := admin.Open(ctx, limit)
	if err != nil {
		return nil, windowError(err)
	}
	return files, nil
}

// windowError is err of package admin as an Opener returns it.
func windowError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, admin.ErrElevated):
		return ErrRoot
	case errors.Is(err, admin.ErrDeclined):
		return ErrDeclined
	}
	for _, kind := range []error{admin.ErrNotAdmin, admin.ErrNoWindow, admin.ErrNoProgram, admin.ErrTimeout} {
		if errors.Is(err, kind) {
			return &Error{Kind: kind}
		}
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	return &Error{Kind: admin.ErrFailed, Detail: err.Error()}
}
