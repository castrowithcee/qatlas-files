package ssh

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sftp"
)

var nothing = fsys.Command{Args: []string{"true"}}

// visitWithPassword returns a pool whose person gives the password as long as yes holds.
func visitWithPassword(t *testing.T, yes *bool) (*counterpart, *client) {
	t.Helper()
	if !ownWay {
		t.Skip("a shared connection asks once")
	}
	c := newCounterpart(t)
	c.know()
	return c, c.visit(c.use("Host *\nPreferredAuthentications password\n"), func(context.Context, Question) ([]byte, error) {
		if !*yes {
			return nil, errors.New("no")
		}
		return []byte(c.password), nil
	})
}

func (c *client) wantQuestions(n int) {
	c.Helper()
	if got := c.questions(); len(got) != n {
		c.Errorf("asked %d times, want %d: %+v", len(got), n, got)
	}
}

// TestRealQuiet asks nothing for calls that nobody has asked for, and for others right after them.
func TestRealQuiet(t *testing.T) {
	yes := true
	c, v := visitWithPassword(t, &yes)
	h := v.pool.Host("web")
	files := sftp.New(h)
	defer files.Close()
	quiet := fsys.Quiet(t.Context())

	v.is(v.pool.Connect(quiet, "web"), fsys.ErrUnasked)
	if _, err := files.Stat(quiet, "/"); !errors.Is(err, fsys.ErrUnasked) {
		t.Errorf("error %v", err)
	}
	v.wantQuestions(0)
	if _, err := files.Stat(t.Context(), "/"); err != nil {
		t.Error(err)
	}
	v.wantQuestions(1)

	// The files are there, and a command needs another login. The host does not hear of those that would ask.
	tries := c.connections()
	if info, err := files.Stat(t.Context(), "/"); err != nil || info.User != "" {
		t.Errorf("%+v, %v", info, err)
	}
	_, err := h.Run(quiet, nothing)
	v.is(err, fsys.ErrUnasked)
	if errors.Is(err, fsys.ErrDisconnected) {
		t.Errorf("error %v", err)
	}
	v.wantQuestions(1)
	if got := c.connections(); got != tries {
		t.Errorf("%d vain logins", got-tries)
	}
	for _, ctx := range []context.Context{t.Context(), quiet} {
		if _, err := h.Run(ctx, nothing); err != nil {
			t.Error(err)
		}
		v.wantQuestions(2)
	}
	if info, err := files.Stat(t.Context(), "/"); err != nil || c.files == nil && info.User == "" {
		t.Errorf("%+v, %v", info, err)
	}
}

// TestRealQuietWithANewHost covers the question that comes before any password, and a key that nobody is asked for.
func TestRealQuietWithANewHost(t *testing.T) {
	if !ownWay {
		t.Skip("a shared connection asks once")
	}
	c := newCounterpart(t)
	v := c.visit(c.use(""), func(context.Context, Question) ([]byte, error) { return nil, nil })
	quiet := fsys.Quiet(t.Context())
	v.is(v.pool.Connect(quiet, "web"), fsys.ErrUnasked)
	v.wantQuestions(0)
	if err := v.pool.Connect(t.Context(), "web"); err != nil {
		t.Error(err)
	}
	v.wantQuestions(1)
	if _, err := v.pool.Host("web").Run(quiet, nothing); err != nil {
		t.Errorf("a key needs no question: %v", err)
	}
}

// TestRealNoCountsForTheOperation says no once for all commands of one operation.
func TestRealNoCountsForTheOperation(t *testing.T) {
	yes := false
	_, v := visitWithPassword(t, &yes)
	h := v.pool.Host("web")
	one, end := fsys.AsOne(t.Context())
	for range 2 {
		v.is(v.pool.Connect(one, "web"), ErrDeclined)
	}
	v.wantQuestions(1)
	yes = true
	if err := v.pool.Connect(t.Context(), "web"); err != nil {
		t.Fatal(err)
	}
	v.wantQuestions(2)
	end()

	yes = false
	one, end = fsys.AsOne(t.Context())
	var all sync.WaitGroup
	for range 3 {
		all.Go(func() {
			_, err := h.Run(one, nothing)
			v.is(err, ErrDeclined)
		})
	}
	all.Wait()
	v.wantQuestions(3)
	end()
	yes = true
	one, end = fsys.AsOne(t.Context())
	defer end()
	if _, err := h.Run(one, nothing); err != nil {
		t.Error(err)
	}
	v.wantQuestions(4)
}

// seen notes the operation each login for keys belongs to.
type seen struct {
	ring
	operations chan *fsys.Operation
}

func (s seen) For(ctx context.Context, hosts []string, own string) Login {
	s.operations <- fsys.OperationOf(ctx)
	return s.ring.For(ctx, hosts, own)
}

// TestRealKeysKnowTheOperation covers the login that connects and one for a command.
func TestRealKeysKnowTheOperation(t *testing.T) {
	if !ownWay {
		t.Skip("a shared connection logs in once")
	}
	c := newCounterpart(t)
	c.know()
	v := c.visit(c.use(""), nil)
	s := seen{c.ring(), make(chan *fsys.Operation, 2)}
	v.pool.AttachKeys(s)
	one, end := fsys.AsOne(t.Context())
	defer end()
	if _, err := v.pool.Host("web").Run(one, nothing); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if got := <-s.operations; got == nil || got != fsys.OperationOf(one) {
			t.Errorf("login for the operation %p, want %p", got, fsys.OperationOf(one))
		}
	}
}
