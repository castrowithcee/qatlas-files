package sudo

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// opener gives the rights without sudo, as a process of qfiles that the system has let have them.
type opener struct {
	Device
	err    error
	limits []time.Duration
	last   *wire.Client
}

func (o *opener) Open(ctx context.Context, limit time.Duration) (Service, error) {
	o.limits = append(o.limits, limit)
	if o.err != nil {
		return nil, o.err
	}
	here, there := net.Pipe()
	go func() { _ = wire.Serve(context.Background(), there, memfs.New()) }()
	var err error
	o.last, err = wire.New(ctx, here, limit)
	return o.last, err
}

// opened is a host without rights for the user whose rights of root come from an opener.
type opened struct {
	*testing.T
	with   opener
	keeper *Keeper
	files  fsys.FS
	length time.Duration
	answer error
	asked  []Question
}

func newOpened(t *testing.T) *opened {
	o := &opened{T: t, length: UntilClose}
	plain := memfs.New()
	plain.Before = func(context.Context, fsys.Op, string) error { return fsys.ErrPermission }
	o.keeper = New(func() time.Duration { return o.length })
	o.keeper.Attach(func(_ context.Context, q Question) ([]byte, error) {
		o.asked = append(o.asked, q)
		return nil, o.answer
	}, func() {})
	o.files = o.keeper.FS("", plain, &o.with)
	t.Cleanup(o.keeper.Close)
	return o
}

func (o *opened) look() error {
	_, err := o.files.Stat(o.Context(), memfs.HomeDir)
	return err
}

func (o *opened) ok(err error) {
	o.Helper()
	if err != nil {
		o.Fatal(err)
	}
}

func TestOpener(t *testing.T) {
	o := newOpened(t)
	o.length = OneOperation
	o.ok(o.look())
	<-o.with.last.Done()
	testwait.Until(t, 10*time.Second, "the service to end with its operation", func() bool { return !o.keeper.Open() })
	o.length = UntilClose
	o.ok(o.look())
	o.ok(o.look())
	// A service that ends by itself is gone for the very next call.
	_ = o.with.last.Close()
	<-o.with.last.Done()
	o.length = time.Hour
	o.ok(o.look())
	if want := []time.Duration{0, 0, time.Hour}; !slices.Equal(o.with.limits, want) {
		t.Errorf("the limits are %v, want %v", o.with.limits, want)
	}
	if len(o.asked) != 3 || o.asked[2] != (Question{Path: memfs.HomeDir, Length: time.Hour}) {
		t.Errorf("asked %+v", o.asked)
	}
	o.keeper.End("")
	<-o.with.last.Done()
}

func TestOpenerFails(t *testing.T) {
	o := newOpened(t)
	o.with.err = &Error{Kind: ErrNotAllowed}
	if err := o.look(); !errors.Is(err, fsys.ErrPermission) || !errors.Is(err, ErrNotAllowed) {
		t.Errorf("got %v", err)
	}
	o.answer = errors.New("no")
	if err := o.look(); !errors.Is(err, fsys.ErrPermission) || errors.Is(err, ErrNotAllowed) || len(o.with.limits) != 1 {
		t.Errorf("got %v after %v", err, o.with.limits)
	}
}
