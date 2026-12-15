package ssh

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"github.com/castrowithcee/qatlas-kit/localipc"
)

// The variables that make this program the one that ssh starts to ask something. They name the channel and the
// secret of one login, never an answer.
const (
	channelEnv = "QFILES_ASKPASS"
	secretEnv  = "QFILES_ASKPASS_KEY"
	// hintEnv is set by ssh: "confirm" for a yes or no, "none" for a notice.
	hintEnv = "SSH_ASKPASS_PROMPT"
)

// maxMessage bounds a question and an answer on the channel.
const maxMessage = 64 << 10

type request struct{ Hint, Text string }

type reply struct{ Text string }

// Helping reports whether ssh started this process to ask something. Such a process only calls Help.
func Helping() bool { return os.Getenv(channelEnv) != "" }

// Help passes the question of ssh to the running qfiles, writes the answer to out and returns the exit code. It
// shows nothing itself.
func Help(args []string, out io.Writer) int {
	secret, err := hex.DecodeString(os.Getenv(secretEnv))
	if err != nil || len(args) == 0 {
		return 1
	}
	conn, err := channel(os.Getenv(channelEnv)).DialWith(context.Background(),
		localipc.DialOptions{CrossVersion: &localipc.CrossVersion{Secret: secret}})
	if err != nil {
		return 1
	}
	defer conn.Close()
	if json.NewEncoder(conn).Encode(request{Hint: os.Getenv(hintEnv), Text: args[0]}) != nil {
		return 1
	}
	var got reply
	if json.NewDecoder(io.LimitReader(conn, maxMessage)).Decode(&got) != nil {
		return 1
	}
	if _, err := io.WriteString(out, got.Text+"\n"); err != nil {
		return 1
	}
	return 0
}

// channel is the endpoint for the questions of one login. Its path is the private folder of the Pool and the name of
// the login.
func channel(path string) localipc.Endpoint {
	return localipc.Endpoint{RuntimeRoot: filepath.Dir(path), RuntimeDirName: "ask", SocketBase: filepath.Base(path),
		PipePrefix: "qfiles-ask", ErrorName: "questions of ssh"}
}
