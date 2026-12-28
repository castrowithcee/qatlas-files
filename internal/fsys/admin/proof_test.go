package admin

import (
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
)

func TestProof(t *testing.T) {
	right, wrong := bytes.Repeat([]byte{1}, secretSize), bytes.Repeat([]byte{2}, secretSize)
	for name, c := range map[string]struct {
		asker, server         func(io.ReadWriter, []byte) error
		askerHas, serverHas   []byte
		askerWant, serverWant error
	}{
		"both know it":           {proveAsAsker, proveAsServer, right, right, nil, nil},
		"the server does not":    {proveAsAsker, proveAsServer, right, wrong, io.EOF, errSecret},
		"it proves too early":    {proveAsAsker, eager, right, wrong, errSecret, nil},
		"the answer comes back":  {mirror, proveAsServer, nil, right, nil, errSecret},
		"the one that asks lies": {proveAsAsker, proveAsServer, wrong, right, io.EOF, errSecret},
	} {
		t.Run(name, func(t *testing.T) {
			here, there := net.Pipe()
			served := make(chan error, 1)
			go func() { served <- c.server(there, c.serverHas); _ = there.Close() }()
			err := c.asker(here, c.askerHas)
			_ = here.Close()
			if got := <-served; !errors.Is(err, c.askerWant) || !errors.Is(got, c.serverWant) {
				t.Errorf("the one that asks got %v, want %v, and the server %v, want %v", err, c.askerWant, got, c.serverWant)
			}
		})
	}
}

// eager goes on without a look at the proof of the other end.
func eager(conn io.ReadWriter, secret []byte) error {
	own := make([]byte, nonceSize)
	_, _ = conn.Write(own)
	answer := make([]byte, nonceSize+secretSize)
	_, _ = io.ReadFull(conn, answer)
	_, err := conn.Write(proofOf(secret, proofServer, own, answer[:nonceSize]))
	return err
}

// mirror sends back what it gets, and gives the nonce of the server as its own.
func mirror(conn io.ReadWriter, _ []byte) error {
	nonce := make([]byte, nonceSize)
	_, _ = io.ReadFull(conn, nonce)
	_, err := conn.Write(append(nonce, nonce...))
	return err
}
