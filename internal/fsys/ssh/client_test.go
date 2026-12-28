package ssh

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

const patience = 10 * time.Second

// client is a pool that writes down what it is asked and how its hosts change.
type client struct {
	*testing.T
	pool *Pool
	log  string

	mu     sync.Mutex
	asked  []Question
	states []State
}

// attach takes pool. answer may be nil for a no to every question.
func (c *client) attach(pool *Pool, answer func(context.Context, Question) ([]byte, error)) {
	c.pool = pool
	c.pool.ownLogins = ownWay
	c.pool.Attach(func(ctx context.Context, q Question) ([]byte, error) {
		c.mu.Lock()
		c.asked = append(c.asked, q)
		c.mu.Unlock()
		if answer == nil {
			return nil, errors.New("no")
		}
		return answer(ctx, q)
	}, func(host string) {
		s, _ := c.pool.State(host)
		c.mu.Lock()
		defer c.mu.Unlock()
		c.states = append(c.states, s)
	})
}

func (c *client) connect(host string) error {
	ctx, cancel := context.WithTimeout(c.Context(), testwait.Scaled(patience))
	defer cancel()
	return c.pool.Connect(ctx, host)
}

func (c *client) questions() []Question {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.asked)
}

// is checks the kind of an error.
func (c *client) is(err, want error) {
	c.Helper()
	var e *Error
	if !errors.Is(err, want) || !errors.As(err, &e) {
		c.Errorf("error %v, want an *Error that is %v", err, want)
	}
}

func (c *client) waitState(host string, want State) {
	c.Helper()
	testwait.Until(c, patience, "the state", func() bool { s, _ := c.pool.State(host); return s == want })
}
