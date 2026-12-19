package sudo

import (
	"bufio"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"strings"
	"sync"
	"time"
)

// servers are the places of the SFTP service: Debian and Ubuntu, RHEL, SUSE and Arch, macOS.
const servers = "/usr/lib/openssh/sftp-server /usr/libexec/openssh/sftp-server /usr/lib/ssh/sftp-server /usr/libexec/sftp-server"

// The words the script says after its mark.
const (
	wordRoot     = "root"     // the user is root
	wordNoSudo   = "nosudo"   // there is no sudo
	wordAsk      = "ask"      // sudo wants no password; the script waits for a line
	wordReady    = "ready"    // what follows is the SFTP service with the rights of root
	wordNoServer = "noserver" // there is no such service
	wordPassword = "password" // the prompt of sudo, on the error output
)

// script starts the service. mark is new for every start, so nothing else can look like a word of it.
//
// With -k, sudo neither uses nor keeps a ticket: how long the rights last is up to the Keeper. The list of -l tells
// without any use of the rights whether sudo wants a password.
func script(mark string) string {
	return `LC_ALL=C; export LC_ALL
if [ "$(id -u)" = 0 ]; then echo "` + mark + " " + wordRoot + `"; exit; fi
command -v sudo >/dev/null 2>&1 || { echo "` + mark + " " + wordNoSudo + `"; exit; }
if sudo -n -l </dev/null >/dev/null 2>&1; then echo "` + mark + " " + wordAsk + `"; read -r go || exit; fi
exec sudo -k -S -p '` + mark + " " + wordPassword + `' -u root -- /bin/sh -c 'for s in ` + servers + `; do
if [ -x "$s" ]; then echo "` + mark + " " + wordReady + `"; exec "$s"; fi
done; echo "` + mark + " " + wordNoServer + `"'`
}

// patience is how long sudo may say nothing this package knows. Some hosts wait for something else first, such as a
// touch of a key.
const patience = time.Minute

// launch is one start of the service.
type launch struct {
	starter Starter
	// ask returns the password, or only agrees where none is wanted. Its context also ends with the script.
	ask func(ctx context.Context, password, again bool) ([]byte, error)
	// patience replaces the constant in tests.
	patience time.Duration

	stream io.ReadWriteCloser
	// agreed says that the person wants sudo, and tries counts the passwords sent.
	agreed bool
	tries  int
}

// run returns the service once it is ready for the first packet. The password goes only to a prompt with the mark.
func (l *launch) run(ctx context.Context) (io.ReadWriteCloser, error) {
	mark := rand.Text()
	said := &prompts{prompt: mark + " " + wordPassword, seen: make(chan struct{}, 16)}
	stream, err := l.starter.Start(ctx, script(mark), said)
	if err != nil {
		return nil, err
	}
	l.stream = stream
	out := bufio.NewReader(stream)
	words, ended := make(chan string, 4), make(chan struct{})
	go listen(out, mark, words, ended)
	wait := l.patience
	if wait == 0 {
		wait = patience
	}
	for err == nil {
		select {
		case <-ctx.Done():
			err = context.Cause(ctx)
		case <-time.After(wait):
			err = &Error{Kind: ErrFailed, Detail: said.last()}
		case <-said.seen:
			err = l.answer(ctx, ended, true)
		case word := <-words:
			var ready bool
			if ready, err = l.hear(ctx, ended, word); ready {
				return &begun{stream, out}, nil
			}
		case <-ended:
			if len(words) == 0 {
				err = said.reason()
			}
		}
	}
	_ = stream.Close()
	return nil, err
}

// hear acts on a word of the script.
func (l *launch) hear(ctx context.Context, ended <-chan struct{}, word string) (ready bool, err error) {
	switch word {
	case wordRoot:
		return false, ErrRoot
	case wordNoSudo:
		return false, &Error{Kind: ErrNoSudo}
	case wordNoServer:
		return false, &Error{Kind: ErrNoServer}
	case wordAsk:
		return false, l.answer(ctx, ended, false)
	case wordReady:
		// sudo asked for nothing although its list said otherwise. The service does nothing before the first packet.
		if !l.agreed {
			if _, err := l.ask(ctx, false, false); err != nil {
				return false, ErrDeclined
			}
		}
		return true, nil
	}
	return false, nil
}

// answer puts the question to the person and sends the answer. Where the script ends first, run hears of that.
func (l *launch) answer(ctx context.Context, ended <-chan struct{}, password bool) error {
	select {
	case <-ended:
		return nil
	default:
	}
	asking, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		select {
		case <-ended:
			stop()
		case <-asking.Done():
		}
	}()
	text, err := l.ask(asking, password, l.tries > 0)
	defer func() { clear(text) }()
	switch {
	case ctx.Err() != nil:
		return context.Cause(ctx)
	case err != nil && asking.Err() != nil:
		return nil
	case err != nil:
		return ErrDeclined
	}
	l.agreed = true
	if !password {
		_, _ = io.WriteString(l.stream, "\n")
		return nil
	}
	l.tries++
	line := make([]byte, len(text)+1)
	copy(line, text)
	line[len(text)] = '\n'
	_, _ = l.stream.Write(line)
	clear(line)
	return nil
}

// maxNoise bounds what may come before the last word, such as the text of a start file.
const maxNoise = 64 << 10

// listen passes on the words of the script. It stops after one that ends the script or begins the protocol, so that
// nothing of that is lost.
func listen(out *bufio.Reader, mark string, words chan<- string, ended chan<- struct{}) {
	defer close(ended)
	for noise := 0; noise < maxNoise; {
		line, err := out.ReadSlice('\n')
		noise += len(line)
		if word, ok := strings.CutPrefix(strings.TrimSpace(string(line)), mark+" "); ok {
			words <- word
			if word != wordAsk {
				return
			}
		}
		if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
			return
		}
	}
}

// begun is the service behind the words of the script.
type begun struct {
	io.ReadWriteCloser
	out *bufio.Reader
}

func (b *begun) Read(p []byte) (int, error) { return b.out.Read(p) }

// prompts takes what sudo says and tells about each of its prompts.
type prompts struct {
	prompt string
	seen   chan struct{}

	mu   sync.Mutex
	text string
	// counted is how many prompts text held when it was looked at last.
	counted int
}

// maxSaid bounds what is kept.
const maxSaid = 64 << 10

func (p *prompts) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.text)+len(b) > maxSaid {
		return len(b), nil
	}
	p.text += string(b)
	for now := strings.Count(p.text, p.prompt); p.counted < now; p.counted++ {
		select {
		case p.seen <- struct{}{}:
		default:
		}
	}
	return len(b), nil
}

// last is the end of what sudo said, without the prompts.
func (p *prompts) last() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var lines []string
	for line := range strings.Lines(strings.ReplaceAll(p.text, p.prompt, "\n")) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines[max(len(lines)-2, 0):], "\n")
}

// reasons are the words of sudo and of sudo-rs, with LC_ALL=C.
var reasons = []struct {
	words string
	kind  error
}{
	{"incorrect password attempt", ErrWrong}, {"incorrect authentication attempt", ErrWrong},
	{"is not in the sudoers file", ErrNotAllowed}, {"may not run sudo", ErrNotAllowed}, {"is not allowed to ", ErrNotAllowed},
	{"I'm sorry ", ErrNotAllowed},
}

// reason is why sudo ended.
func (p *prompts) reason() error {
	last := p.last()
	for _, r := range reasons {
		if strings.Contains(last, r.words) {
			return &Error{Kind: r.kind}
		}
	}
	return &Error{Kind: ErrFailed, Detail: last}
}
