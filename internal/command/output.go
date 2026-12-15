package command

import (
	"bytes"
	"strings"
	"sync"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// The bounds of what waits to be taken. A command that writes faster than anyone can read loses its oldest lines.
const (
	maxWaiting = 10_000
	maxLine    = 16 << 10
	tabWidth   = 8
)

// Output collects what a command writes as lines without control characters. It is safe for concurrent use.
type Output struct {
	mu    sync.Mutex
	open  []byte
	lines []string
	// more holds a value while something waits or the command has ended.
	more chan struct{}
	done bool
}

// NewOutput returns an empty Output.
func NewOutput() *Output { return &Output{more: make(chan struct{}, 1)} }

// Write implements io.Writer. It never fails and never waits.
func (o *Output) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := len(p)
	for {
		line, rest, found := bytes.Cut(p, []byte("\n"))
		room := maxLine - len(o.open)
		if len(line) > room {
			o.open = append(o.open, line[:room]...)
			o.close()
			p = p[room:]
			continue
		}
		o.open = append(o.open, line...)
		if !found {
			break
		}
		o.close()
		p = rest
	}
	o.wake()
	return n, nil
}

func (o *Output) close() {
	o.lines = append(o.lines, Clean(string(o.open)))
	o.open = o.open[:0]
	if len(o.lines) > maxWaiting {
		o.lines = append([]string(nil), o.lines[len(o.lines)-maxWaiting/2:]...)
	}
}

func (o *Output) wake() {
	select {
	case o.more <- struct{}{}:
	default:
	}
}

// End says that nothing more comes.
func (o *Output) End() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if len(o.open) > 0 {
		o.close()
	}
	o.done = true
	o.wake()
}

// Take waits for new lines and returns them. more is false once nothing follows.
func (o *Output) Take() (lines []string, more bool) {
	lines, more, _ = o.TakeUntil(nil)
	return lines, more
}

// TakeUntil is Take that gives up with ok false once stop is closed and nothing waits.
func (o *Output) TakeUntil(stop <-chan struct{}) (lines []string, more, ok bool) {
	select {
	case <-o.more:
	case <-stop:
		return nil, false, false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	lines, o.lines = o.lines, nil
	return lines, !o.done, true
}

// Clean is a line as a terminal would leave it, without colours and any other control character. Of a progress line
// that writes over itself the last state stays.
func Clean(line string) string {
	line = ansi.Strip(strings.TrimRight(line, "\r"))
	line = line[strings.LastIndexByte(line, '\r')+1:]
	var out strings.Builder
	at := 0
	for _, r := range line {
		switch {
		case r == '\t':
			gap := tabWidth - at%tabWidth
			out.WriteString(strings.Repeat(" ", gap))
			at += gap
		case !unicode.IsControl(r):
			out.WriteRune(r)
			at++
		}
	}
	return out.String()
}
