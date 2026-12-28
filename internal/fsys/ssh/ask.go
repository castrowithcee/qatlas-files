package ssh

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-kit/localipc"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// questions takes what one login asks and puts it to the Asker.
type questions struct {
	host   string
	ask    Asker
	listen net.Listener
	env    []string
	// decline ends the login.
	decline func(error)
	ctx     context.Context
	stop    context.CancelFunc
	serving sync.WaitGroup

	mu   sync.Mutex
	seen map[string]bool
}

// newQuestions opens the channel at path. A login that ends calls close only after ssh has ended: until then the
// channel stays open, because ssh would send an empty password once its helper ends.
func newQuestions(path, host string, ask Asker, decline func(error)) (*questions, error) {
	secret := make([]byte, localipc.MinSecretSize)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	l, err := channel(path).ListenWith(localipc.ListenOptions{CrossVersion: &localipc.CrossVersion{Secret: secret}})
	if err != nil {
		return nil, err
	}
	q := &questions{host: host, ask: ask, listen: l, decline: decline, seen: map[string]bool{},
		env: []string{channelEnv + "=" + path, secretEnv + "=" + hex.EncodeToString(secret)}}
	q.ctx, q.stop = context.WithCancel(context.Background())
	q.serving.Go(q.accept)
	return q, nil
}

// close ends the channel and every open question.
func (q *questions) close() {
	if q == nil {
		return
	}
	q.stop()
	_ = q.listen.Close()
	q.serving.Wait()
}

func (q *questions) accept() {
	for {
		conn, err := q.listen.Accept()
		if err == nil {
			q.serving.Go(func() { q.serve(conn) })
			continue
		}
		// A refused peer is no reason to stop listening.
		var refused *localipc.PeerError
		if !errors.As(err, &refused) || q.ctx.Err() != nil {
			return
		}
	}
}

func (q *questions) serve(conn net.Conn) {
	ctx, cancel := context.WithCancel(q.ctx)
	defer cancel()
	defer context.AfterFunc(ctx, func() { _ = conn.Close() })()
	defer conn.Close()
	in := json.NewDecoder(io.LimitReader(conn, maxMessage))
	var req request
	if in.Decode(&req) != nil {
		return
	}
	// The helper sends nothing more, so the next read ends with it: ssh no longer waits.
	q.serving.Go(func() {
		_, _ = io.Copy(io.Discard, conn)
		cancel()
	})
	question := q.question(req)
	text, err := q.ask(ctx, question)
	defer func() { clear(text) }()
	switch {
	case ctx.Err() != nil:
		return
	case errors.Is(err, fsys.ErrUnasked) && question.Kind != Confirm:
		q.decline(&Error{Host: q.host, Kind: fsys.ErrUnasked})
		return
	case question.Kind == Notice:
		// ssh ends the helper itself once the person has done what the notice says.
		<-ctx.Done()
		return
	case err != nil && question.Kind != Confirm:
		// Without an answer ssh would send an empty password and ask again.
		q.decline(&Error{Host: q.host, Kind: ErrDeclined})
		return
	case err != nil:
		text = []byte("no")
	case question.Kind != Secret:
		text = []byte("yes")
	}
	_ = sendAnswer(conn, text)
}

func (q *questions) question(req request) Question {
	out := Question{Host: q.host, Text: strings.TrimSpace(req.Text)}
	switch {
	case req.Hint == "none":
		out.Kind = Notice
	case strings.HasPrefix(out.Text, "The authenticity of host ") && strings.Contains(out.Text, "(yes/no"):
		out.Kind = Trust
	case req.Hint == "confirm" || strings.HasSuffix(out.Text, "(yes/no):"):
		out.Kind = Confirm
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	out.Again = q.seen[out.Text] && out.Kind == Secret
	q.seen[out.Text] = true
	return out
}
