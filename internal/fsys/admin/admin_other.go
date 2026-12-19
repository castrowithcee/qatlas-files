//go:build !windows

package admin

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
)

// Available is never nil, because only Windows has such rights.
func Available() error { return errors.ErrUnsupported }

// Open starts nothing.
func Open(context.Context, time.Duration) (*wire.Client, error) { return nil, errors.ErrUnsupported }

// Serving is never true.
func Serving([]string) bool { return false }

// Serve does nothing.
func Serve([]string, io.Writer) int { return 1 }
