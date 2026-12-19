package sudo

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/admin"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/wire"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// opener gives the rights without sudo, as a process of qfiles that the system has let have them.
type opener struct {
	Device
	// lacks is what Available returns, and err fails Open.
	lacks, err error
	// opening, where not nil, runs while the window is open.
	opening func(context.Context)
	limits  []time.Duration
	last    *wire.Client
}

func (o *opener) Available() error { return o.lacks }

func (o *opener) Open(ctx context.Context, limit time.Duration) (Service, error) {
	o.limits = append(o.limits, limit)
	if o.opening != nil {
		o.opening(ctx)
	}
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

func newOpened(t *testing.T, lacks error) *opened {
	o := &opened{T: t, length: UntilClose, with: opener{lacks: lacks}}
	plain := memfs.New()
	plain.Windows = true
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
	o := newOpened(t, nil)
	if !o.files.Can(fsys.CanRoot) || !o.keeper.State("").Admin {
		t.Error("the way does not offer the rights of an administrator")
	}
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
	if len(o.asked) != 3 || o.asked[2] != (Question{Path: memfs.HomeDir, Window: true, Length: time.Hour}) {
		t.Errorf("asked %+v", o.asked)
	}
	o.keeper.End("")
	<-o.with.last.Done()
}

func TestOpenerFails(t *testing.T) {
	o := newOpened(t, nil)
	o.with.err = &Error{Kind: ErrNotAllowed}
	if err := o.look(); !errors.Is(err, fsys.ErrPermission) || !errors.Is(err, ErrNotAllowed) {
		t.Errorf("got %v", err)
	}
	o.answer = errors.New("no")
	if err := o.look(); !errors.Is(err, fsys.ErrPermission) || errors.Is(err, ErrNotAllowed) || len(o.with.limits) != 1 {
		t.Errorf("got %v after %v", err, o.with.limits)
	}
}

// TestNothingToAsk names the reason without a question where a yes would give nothing.
func TestNothingToAsk(t *testing.T) {
	for name, c := range map[string]struct {
		lacks error
		// why is the reason the caller gets, nil for none beside the missing right.
		why error
	}{
		"no administrator":         {windowError(admin.ErrNotAdmin), admin.ErrNotAdmin},
		"no window":                {windowError(admin.ErrNoWindow), admin.ErrNoWindow},
		"an administrator already": {windowError(admin.ErrElevated), nil},
	} {
		t.Run(name, func(t *testing.T) {
			o := newOpened(t, c.lacks)
			if o.files.Can(fsys.CanRoot) {
				t.Error("the way offers rights it cannot get")
			}
			ctx, end := fsys.AsOne(t.Context())
			defer end()
			for range 2 {
				_, err := o.files.Stat(ctx, memfs.HomeDir)
				var known *Error
				if !errors.Is(err, fsys.ErrPermission) || errors.As(err, &known) != (c.why != nil) || c.why != nil && !errors.Is(err, c.why) {
					t.Errorf("got %v", err)
				}
			}
			var known *Error
			if _, err := o.files.Stat(fsys.Quiet(t.Context()), memfs.HomeDir); !errors.Is(err, fsys.ErrPermission) || errors.As(err, &known) {
				t.Errorf("for a preview: %v", err)
			}
			if len(o.asked)+len(o.with.limits) != 0 {
				t.Errorf("asked %v and opened %v", o.asked, o.with.limits)
			}
		})
	}
}

// TestOtherHostWithWindows has neither sudo nor a window.
func TestOtherHostWithWindows(t *testing.T) {
	plain := memfs.New()
	plain.Windows = true
	plain.Before = func(context.Context, fsys.Op, string) error { return fsys.ErrPermission }
	k := New(func() time.Duration { return UntilClose })
	files := k.FS("pc", plain, Device{})
	if _, err := files.Stat(t.Context(), memfs.HomeDir); !errors.Is(err, fsys.ErrPermission) || !errors.Is(err, fsys.ErrNotOnWindows) {
		t.Errorf("got %v", err)
	}
	if files.Can(fsys.CanRoot) || k.State("pc").Admin {
		t.Error("it offers more rights")
	}
}

func TestWaitingForTheWindow(t *testing.T) {
	o := newOpened(t, nil)
	waiting := make(chan bool, 1)
	o.with.opening = func(context.Context) { waiting <- o.keeper.State("").Waiting }
	o.ok(o.look())
	if !<-waiting || o.keeper.State("").Waiting {
		t.Error("the state says nothing of the window, or that it is still open")
	}
	o.keeper.End("")
	// Who gives up takes the wait along, whatever the window still shows.
	ctx, giveUp := context.WithCancel(t.Context())
	o.with.opening, o.with.err = func(ctx context.Context) { giveUp(); <-ctx.Done() }, context.Canceled
	if _, err := o.files.Stat(ctx, memfs.HomeDir); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	testwait.Until(t, 10*time.Second, "the end of the wait", func() bool { return !o.keeper.State("").Waiting })
}

// TestTimeRunsOutWhileWorking gives nobody else the rights, while an operation that has them goes on to its end.
func TestTimeRunsOutWhileWorking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		o := newOpened(t, nil)
		defer o.keeper.Close()
		o.length = time.Minute
		ctx, end := fsys.AsOne(t.Context())
		look := func(ctx context.Context) { _, err := o.files.Stat(ctx, memfs.HomeDir); o.ok(err) }
		for range 63 {
			look(ctx)
			time.Sleep(time.Second)
		}
		if s := o.keeper.State(""); s.Open || !s.Ending {
			t.Errorf("after the time it is %+v", s)
		}
		look(ctx)
		first := o.with.last
		look(t.Context())
		if len(o.asked) != 2 || len(o.with.limits) != 2 {
			t.Errorf("asked %d times and opened %d times, want 2", len(o.asked), len(o.with.limits))
		}
		end()
		<-first.Done()
	})
}

func TestWindowError(t *testing.T) {
	for _, err := range []error{nil, context.Canceled} {
		if got := windowError(err); got != err {
			t.Errorf("%v became %v", err, got)
		}
	}
	for err, want := range map[error]error{admin.ErrElevated: ErrRoot, admin.ErrDeclined: ErrDeclined, admin.ErrNotAdmin: admin.ErrNotAdmin, admin.ErrNoWindow: admin.ErrNoWindow,
		admin.ErrOtherUser: admin.ErrOtherUser, admin.ErrTimeout: admin.ErrTimeout, errors.New("something else"): admin.ErrFailed} {
		if got := windowError(err); !errors.Is(got, want) {
			t.Errorf("%v became %v", err, got)
		}
	}
}
