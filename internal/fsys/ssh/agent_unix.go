//go:build unix

package ssh

import (
	"context"
	"io"
	"net"
	"os"

	"github.com/castrowithcee/qatlas-kit/localipc"
)

// ownAgent is the ssh-agent that ssh uses by itself, empty for none.
func ownAgent() string { return os.Getenv("SSH_AUTH_SOCK") }

// agentPath is where the agent of the login base listens.
func agentPath(base string) string { return base + ".k" }

func listenAgent(path string) (net.Listener, error) { return net.Listen("unix", path) }

// DialAgent connects to an ssh-agent.
func DialAgent(ctx context.Context, path string) (io.ReadWriteCloser, error) {
	return (&net.Dialer{}).DialContext(ctx, "unix", path)
}

func ours(conn net.Conn) bool { return sameUser(conn, os.Getuid()) }

// sameUser reports whether the process at the other end runs as uid. The folder of the socket is private as well, but
// that alone is no proof.
func sameUser(conn net.Conn, uid int) bool {
	peer, err := localipc.PeerUID(conn)
	return err == nil && int64(peer) == int64(uid)
}
