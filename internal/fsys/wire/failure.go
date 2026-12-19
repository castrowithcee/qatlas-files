package wire

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"slices"
	"syscall"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// errContent stands for an error of the content that the caller gave, which stays at the client.
var errContent = errors.New("the content cannot be read")

// known are the errors that errors.Is finds on the other side as well. An error goes over as its place in the list.
var known = []error{
	fsys.ErrPermission, fsys.ErrNotExist, fsys.ErrExist, fsys.ErrNotEmpty, fsys.ErrInvalid, fsys.ErrDisconnected, fsys.ErrNoSpace,
	fsys.ErrUnsupported, fsys.ErrChanged, fsys.ErrInUse, fsys.ErrNotOnWindows, fsys.ErrOnlyDrives,
	fsys.ErrNameDevice, fsys.ErrNameEnd, fsys.ErrNameCharacter, fsys.ErrNameLength,
	context.Canceled, context.DeadlineExceeded, errContent, io.ErrUnexpectedEOF, fs.ErrClosed,
}

// failure is an error on its way. The zero value is none.
type failure struct {
	Failed bool
	Op     fsys.Op
	Path   string
	// Kind is the place of the kind in known plus one.
	Kind       uint8
	Incomplete bool
	// Cause says that there is one, with its Text, its places in known plus one, and the number of the system in it.
	Cause bool
	Text  string
	Is    []uint8
	Errno uint64
}

func failureOf(op fsys.Op, path string, err error) failure {
	if err == nil {
		return failure{}
	}
	var e *fsys.Error
	if !errors.As(err, &e) {
		e = &fsys.Error{Op: op, Path: path, Err: err}
	}
	f := failure{Failed: true, Op: e.Op, Path: e.Path, Kind: uint8(slices.Index(known, e.Kind) + 1), Incomplete: e.Incomplete}
	cause := e.Err
	if f.Kind == 0 {
		cause = errors.Join(e.Kind, cause)
	}
	if cause == nil {
		return f
	}
	f.Cause, f.Text = true, cause.Error()
	for i, k := range known {
		if errors.Is(cause, k) {
			f.Is = append(f.Is, uint8(i+1))
		}
	}
	var no syscall.Errno
	if errors.As(cause, &no) {
		f.Errno = uint64(no)
	}
	return f
}

// err is the error for the caller. own is what its content failed with.
func (f failure) err(ctx context.Context, own error) error {
	if !f.Failed {
		return nil
	}
	e := &fsys.Error{Op: f.Op, Path: f.Path, Incomplete: f.Incomplete}
	if k := knownAt(f.Kind); k != nil {
		e.Kind = k
	}
	if !f.Cause {
		return e
	}
	c := &cause{text: f.Text}
	for _, n := range f.Is {
		if k := knownAt(n); k != nil {
			c.is = append(c.is, k)
		}
	}
	if f.Errno != 0 {
		c.is = append(c.is, syscall.Errno(f.Errno))
	}
	switch {
	case own != nil && errors.Is(c, errContent):
		e.Err = own
	case !errors.Is(c, context.Canceled) && !errors.Is(c, context.DeadlineExceeded):
		e.Err = c
	case ctx.Err() != nil:
		e.Err = ctx.Err()
	default:
		// The other end gave up by itself, so it is about to go.
		e.Kind = fsys.ErrDisconnected
	}
	return e
}

func knownAt(n uint8) error {
	if n == 0 || int(n) > len(known) {
		return nil
	}
	return known[n-1]
}

// cause says what an error of the other side said and is what that was.
type cause struct {
	text string
	is   []error
}

func (c *cause) Error() string   { return c.text }
func (c *cause) Unwrap() []error { return c.is }
