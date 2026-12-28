package ssh

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"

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

// sendAnswer writes text with its length before it. Its own copy is overwritten; an encoder would leave one behind.
func sendAnswer(w io.Writer, text []byte) error {
	message := make([]byte, lengthSize+len(text))
	defer clear(message)
	binary.BigEndian.PutUint32(message, uint32(len(text)))
	copy(message[lengthSize:], text)
	_, err := w.Write(message)
	return err
}

// lengthSize is the size of the length before an answer.
const lengthSize = 4

// passAnswer reads what sendAnswer wrote and writes it as the line ssh expects.
func passAnswer(r io.Reader, out io.Writer) error {
	var length [lengthSize]byte
	if _, err := io.ReadFull(r, length[:]); err != nil {
		return err
	}
	if length[0] == '{' {
		return passOldAnswer(io.MultiReader(bytes.NewReader(length[:]), r), out)
	}
	size := binary.BigEndian.Uint32(length[:])
	if size > maxMessage {
		return errors.New("the answer is too long")
	}
	line := make([]byte, size+1)
	defer clear(line)
	if _, err := io.ReadFull(r, line[:size]); err != nil {
		return err
	}
	line[size] = '\n'
	_, err := out.Write(line)
	return err
}

// passOldAnswer is passAnswer for a qfiles up to v0.1.0-rc.2, which goes on running after an update has replaced its
// file and so starts this helper. It sends JSON.
func passOldAnswer(r io.Reader, out io.Writer) error {
	var got struct{ Text string }
	if err := json.NewDecoder(io.LimitReader(r, maxMessage)).Decode(&got); err != nil {
		return err
	}
	_, err := io.WriteString(out, got.Text+"\n")
	return err
}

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
	if passAnswer(conn, out) != nil {
		return 1
	}
	return 0
}

// channel is the endpoint for the questions of one login. Its path is the private folder of the Pool and the name of
// the login.
func channel(path string) localipc.Endpoint {
	dir, name := filepath.Split(path)
	dir = filepath.Clean(dir)
	if runtime.GOOS == "windows" {
		// All pipes share one folder there.
		name = filepath.Base(dir) + "-" + name
	}
	return localipc.Endpoint{RuntimeRoot: dir, RuntimeDirName: "ask", SocketBase: name,
		PipePrefix: "qfiles-ask", ErrorName: "questions of ssh"}
}
