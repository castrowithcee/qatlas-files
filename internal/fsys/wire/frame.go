// Package wire carries the calls of fsys.FS to another process of this device and back.
//
// Serve answers the calls that arrive on a connection with a way to files, and a Client is an fsys.FS that sends them.
// There is no call for Runner.Run: nothing that arrives can start a program. The connection must be safe already. This
// package knows nothing of who is at its other end.
//
// Both ends run the same program, so there is one version of the format and no change to agree on. Every message has its
// length before it. One that is too long, that does not read as what it says it is, or that comes out of turn ends the
// connection and with it every call; nothing is guessed. Content goes over in blocks, and the end that writes a file asks
// for each of them, so no end ever holds more than a block of a file.
package wire

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"sync"
)

// The limits each end keeps to and expects of the other one.
const (
	// maxFrame bounds a message without its length.
	maxFrame = 1 << 20
	// blockSize bounds the content in a message.
	blockSize = 256 << 10
	// maxPart bounds roughly what a message says about the entries of a directory.
	maxPart = maxFrame / 2
	// maxCalls bounds the calls that run at the same time, and maxOpen the open files and directories.
	maxCalls = 1024
	maxOpen  = 1024
)

type kind uint8

const (
	// kindBegin is the first message of the client, and kindReady the answer.
	kindBegin kind = iota + 1
	kindReady
	// kindCall starts a call, and kindCancel ends its context.
	kindCall
	kindCancel
	// kindWant asks the client for a block of the content of a call, and kindBlock is that block.
	kindWant
	kindBlock
	// kindReply ends a call.
	kindReply
)

// headSize is the size of what comes before the body of a message: its length, its kind and the number of its call.
const (
	lengthSize = 4
	headSize   = lengthSize + 1 + 8
)

var (
	// ErrMessage means that a message was no valid one, which ends the connection.
	ErrMessage = errors.New("invalid message")
	errTooLong = errors.New("too much for one message")
)

type message struct {
	kind kind
	id   uint64
	body []byte
}

// link sends and receives whole messages. Any number of calls may send, only one may receive.
type link struct {
	conn    io.ReadWriteCloser
	sending sync.Mutex
}

// send is errTooLong without any effect where body does not fit.
func (l *link) send(k kind, id uint64, body any) error {
	frame := appendValue(make([]byte, headSize, 256), body)
	if len(frame)-lengthSize > maxFrame {
		return errTooLong
	}
	binary.BigEndian.PutUint32(frame, uint32(len(frame)-lengthSize))
	frame[lengthSize] = byte(k)
	binary.BigEndian.PutUint64(frame[lengthSize+1:], id)
	l.sending.Lock()
	defer l.sending.Unlock()
	_, err := l.conn.Write(frame)
	return err
}

func (l *link) receive() (message, error) {
	var length [lengthSize]byte
	if _, err := io.ReadFull(l.conn, length[:]); err != nil {
		return message{}, err
	}
	size := binary.BigEndian.Uint32(length[:])
	if size > maxFrame || size < headSize-lengthSize {
		return message{}, fmt.Errorf("%w: %d bytes", ErrMessage, size)
	}
	frame := make([]byte, size)
	if _, err := io.ReadFull(l.conn, frame); err != nil {
		return message{}, err
	}
	return message{kind: kind(frame[0]), id: binary.BigEndian.Uint64(frame[1:]), body: frame[headSize-lengthSize:]}, nil
}
