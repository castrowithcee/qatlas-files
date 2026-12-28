package ssh

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// session is an ssh of its own with the streams of what runs on the host.
type session struct {
	*process
	in  io.WriteCloser
	out *io.PipeReader

	// asked says that its login wanted an answer of the person.
	asked bool
	// version is the first answer of an SFTP service.
	version []byte

	// The rest is for a shell.
	mark           string
	stdout, stderr *words
	mu             sync.Mutex
	// turn counts the commands, so that late input of one never reaches the next.
	turn int
}

// start connects the streams and runs p.
func (s *session) start(p *process) error {
	s.process = p
	in, err := p.cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, to := io.Pipe()
	s.in, s.out = in, out
	p.cmd.Stdout = to
	if s.mark != "" {
		p.cmd.Stdout = s.stdout
		s.stderr.to = &p.said
		p.cmd.Stderr = s.stderr
		s.stdout.later = to
	}
	// All that ssh says has come by then, so a Read that ends finds the reason.
	return p.start(func() { _ = to.Close() })
}

// discard ends ssh. What it still has to say is lost.
func (s *session) discard() {
	_ = s.in.Close()
	_ = s.out.Close()
	s.stop()
}

func (s *session) code() int { return s.cmd.ProcessState.ExitCode() }

func (s *session) Write(p []byte) (int, error) { return s.in.Write(p) }
func (s *session) Read(p []byte) (int, error)  { return s.out.Read(p) }
func (s *session) Close() error                { s.discard(); return nil }

// shellLoop is the program of a shell on the host that runs one command after another. Every line it says itself begins
// with the mark, which is new for each shell. It is told, each on a line with the mark:
//
//	run <script>    runs the script as a command. Lines with "-" follow as its input, and "." ends that.
//	group <number>  is what "pid" has said, for the end of the command.
//	kill            ends the command with everything in that process group.
//	next            comes once the command has ended.
//	become <script> runs the script in place of the shell, with the rest of the input.
//
// The first process of the pipe alone reads what it is told, so that it hears of "kill" and of the end of the
// connection at any time. It never waits for a command that does not read, because the second one says "ack" for each
// line of input passed on, and only so many are on the way. Without setsid, as on macOS, a command shares the process
// group of the shell, so "pid" says 0 and its end is the end of both.
const shellLoop = `
read -r x
echo "$m hello"; echo "$m hello" >&2
exec 3<&0 </dev/null
s=; command -v setsid >/dev/null 2>&1 && s=setsid
while IFS= read -r c <&3; do
case $c in
"$m run "*) ;;
"$m become "*) exec <&3 3<&-; echo "$m begin"; echo "$m begin" >&2; eval "$(printf %b "${c#* * }")"; exit ;;
*) exit ;;
esac
{
g=; trap '' TERM PIPE
while IFS= read -r l <&3; do
case $l in
"$m next") exit ;;
"$m group "*) g=-${l##* } ;;
"$m kill") kill -TERM "$g"; { i=0; while kill -0 "$g" && [ $i -lt 2 ]; do sleep 1; i=$((i+1)); done; kill -KILL "$g"; } 3<&- >/dev/null & ;;
*) printf '%s\n' "$l" ;;
esac
done
kill -TERM "${g:-0}"; sleep 2; kill -KILL "${g:-0}"
} 2>/dev/null | {
trap '' PIPE
while IFS= read -r l && [ "$l" != . ]; do printf %b "${l#?}" 2>/dev/null; echo "$m ack" >&2; done
} 3<&- | (
$s /bin/sh -c 'if [ "$3" ]; then echo "$1 pid $$"; else echo "$1 pid 0"; fi; eval "$(printf %b "$2")"' sh "$m" "${c#* * }" "$s"
echo "$m over $?"; echo "$m over" >&2
) 3<&-
done`

// The limits for input on its way to a command. Together, and with every byte written as five, they fit into a pipe.
const (
	inputPart  = 4 << 10
	inputParts = 3
)

// newShell returns a shell that has not started.
func newShell() *session {
	mark := rand.Text()
	return &session{mark: mark, stdout: newWords(mark, io.Discard), stderr: newWords(mark, nil)}
}

func (s *session) script() string { return "m=" + s.mark + shellLoop }

// greet waits until both streams have passed what the start files of the user write. The first line it sends means
// nothing to the shell, and ends an SFTP service that runs in place of it.
func (s *session) greet() error {
	if _, err := io.WriteString(s.in, "hello\n"); err != nil {
		return io.EOF
	}
	for _, w := range []*words{s.stdout, s.stderr} {
		select {
		case <-w.heard:
		case <-s.ended:
			return io.EOF
		}
	}
	return nil
}

// tell sends a line as long as the command turn runs.
func (s *session) tell(turn int, line string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.turn == turn {
		_, _ = io.WriteString(s.in, line+"\n")
	}
}

// become runs script in place of the shell and returns its input and output. Its error output goes to said.
func (s *session) become(script string, said io.Writer) io.ReadWriteCloser {
	s.stderr.begin(said)
	s.stdout.begin(s.stdout.later)
	s.tell(s.turn, s.mark+" become "+encode(script))
	return s
}

// endDelay is how long a command may take that has been told to end: what its host gives it, and the way there and back.
const endDelay = 2*killDelay + time.Second

// errLost means that a shell ended before its command did.
var errLost = errors.New("the session ended")

// run runs script with the streams of c and returns its exit code. An error of them, or the end of ctx, ends the
// command and is returned as it is. Without an answer the session is over.
func (s *session) run(ctx context.Context, script string, c fsys.Command) (int, error) {
	r := &shellRun{session: s, turn: s.turn, broken: make(chan error, 3), acks: make(chan struct{}, inputParts)}
	s.stdout.pass(c.Stdout, r.broken)
	s.stderr.pass(c.Stderr, r.broken)
	s.tell(r.turn, s.mark+" run "+encode(script))
	over := make(chan struct{})
	defer close(over)
	go s.feed(r.turn, c.Stdin, r.acks, over, r.broken)
	if !r.wait(ctx) {
		return 0, r.cause
	}
	s.stdout.pass(nil, nil)
	s.stderr.pass(nil, nil)
	s.tell(r.turn, s.mark+" next")
	s.mu.Lock()
	s.turn++
	s.mu.Unlock()
	if r.cause != nil {
		return 0, r.cause
	}
	return strconv.Atoi(r.code)
}

// shellRun is a command of a shell.
type shellRun struct {
	*session
	turn int
	// broken hears of the streams of the caller, and acks holds the parts of the input on their way.
	broken chan error
	acks   chan struct{}
	// group is the process group on the host, empty before it is known and 0 for that of the shell.
	group, code string
	// cause is why the command has to end, and late comes once the host has had its time for that.
	cause error
	late  <-chan time.Time
}

// wait returns once the command is over on both streams, or false for a session that is over itself.
func (r *shellRun) wait(ctx context.Context) bool {
	done := ctx.Done()
	for ended := 0; ended < 2; {
		select {
		case word := <-r.stdout.heard:
			what, value, _ := strings.Cut(word, " ")
			if what == "over" {
				r.code, ended = value, ended+1
				continue
			}
			r.found(value)
		case word := <-r.stderr.heard:
			if word == "over" {
				ended++
				continue
			}
			select {
			case <-r.acks:
			default:
			}
		case <-done:
			done = nil
			r.end(context.Cause(ctx))
		case err := <-r.broken:
			r.end(err)
		case <-r.late:
			r.discard()
			return false
		case <-r.ended:
			if len(r.stdout.heard)+len(r.stderr.heard) > 0 {
				continue
			}
			r.end(errLost)
			return false
		}
	}
	if r.cause != nil && r.group == "0" {
		r.discard()
	}
	return true
}

// found tells the shell the process group too, for the end of the connection.
func (r *shellRun) found(group string) {
	if r.group = group; group != "0" {
		r.tell(r.turn, r.mark+" group "+group)
	}
	if r.cause != nil {
		r.kill()
	}
}

// end ends the command. Only the first cause counts.
func (r *shellRun) end(cause error) {
	if r.cause == nil {
		r.cause, r.late = cause, time.After(endDelay)
		r.kill()
	}
}

func (r *shellRun) kill() {
	switch r.group {
	case "": // It starts in this moment.
	case "0":
		_ = r.in.Close()
	default:
		r.tell(r.turn, r.mark+" kill")
	}
}

// feed passes the input on until the command is over. An input that breaks must not look complete to the command.
func (s *session) feed(turn int, in io.Reader, acks chan<- struct{}, over <-chan struct{}, broken chan<- error) {
	buf := make([]byte, inputPart)
	for in != nil {
		n, err := in.Read(buf)
		if n > 0 {
			select {
			case acks <- struct{}{}:
				s.tell(turn, "-"+encode(string(buf[:n])))
			case <-over:
				return
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			select {
			case broken <- err:
			default:
			}
			return
		}
	}
	s.tell(turn, ".")
}

// words takes a stream of a shell and parts what the shell says itself from the rest.
type words struct {
	mark []byte
	// heard are the words after the mark.
	heard chan string
	// later is where the output goes once the shell becomes something else.
	later io.Writer

	mu     sync.Mutex
	to     io.Writer
	broken chan<- error
	held   []byte
	// open passes everything on.
	open bool
}

// newWords has room for all that a shell says before anyone listens.
func newWords(mark string, to io.Writer) *words {
	return &words{mark: []byte(mark + " "), heard: make(chan string, 2*inputParts+2), to: to}
}

// pass names where the rest goes, nil for nowhere, and who hears that this fails.
func (w *words) pass(to io.Writer, broken chan<- error) {
	if to == nil {
		to = io.Discard
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.to, w.broken = to, broken
}

// begin names where everything goes after the word "begin".
func (w *words) begin(to io.Writer) {
	if to == nil {
		to = io.Discard
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.later = to
}

func (w *words) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.open {
		return w.to.Write(p)
	}
	w.held = append(w.held, p...)
	for !w.open {
		at := bytes.Index(w.held, w.mark)
		if at < 0 {
			at = len(w.held) - partOf(w.held, w.mark)
			w.put(at)
			return len(p), nil
		}
		w.put(at)
		line, rest, ok := bytes.Cut(w.held[len(w.mark):], []byte("\n"))
		if !ok {
			return len(p), nil
		}
		word := string(line)
		w.held = append([]byte(nil), rest...)
		if word != "begin" {
			// No shell says more than there is room for, and a host that does must not stop anything here.
			select {
			case w.heard <- word:
			default:
			}
			continue
		}
		w.open, w.to = true, w.later
		w.put(len(w.held))
	}
	return len(p), nil
}

// put passes the first n held bytes on. A writer that fails gets nothing more.
func (w *words) put(n int) {
	if n == 0 {
		return
	}
	if _, err := w.to.Write(w.held[:n]); err != nil {
		w.to = io.Discard
		if w.broken != nil {
			select {
			case w.broken <- err:
			default:
			}
		}
	}
	w.held = w.held[:copy(w.held, w.held[n:])]
}

// partOf is how much at the end of p may be the beginning of mark.
func partOf(p, mark []byte) int {
	for n := min(len(p), len(mark)-1); n > 0; n-- {
		if bytes.HasPrefix(mark, p[len(p)-n:]) {
			return n
		}
	}
	return 0
}

// runInShell is Run where every session logs in itself.
func (h *Host) runInShell(ctx context.Context, c fsys.Command) (int, error) {
	fail := func(kind, err error) (int, error) {
		return 0, &fsys.Error{Op: fsys.OpRun, Path: c.Args[0], Kind: kind, Err: err}
	}
	script, err := commandScript(c)
	if err != nil {
		return fail(fsys.ErrInvalid, err)
	}
	d, s, err := h.shell(ctx)
	switch {
	case ctx.Err() != nil:
		if err == nil {
			d.back(s)
		}
		return fail(nil, ctx.Err())
	case errors.Is(err, errNoCommands), errors.Is(err, fsys.ErrUnasked):
		return fail(nil, err)
	case err != nil:
		return fail(fsys.ErrDisconnected, err)
	}
	code, err := s.run(ctx, script, c)
	d.back(s)
	switch {
	case ctx.Err() != nil:
		return fail(nil, ctx.Err())
	case err == errLost:
		return fail(fsys.ErrDisconnected, &Error{Host: h.name, Kind: fsys.ErrDisconnected})
	case err != nil:
		return 0, err
	}
	return code, refused(c.Args[0], code)
}
