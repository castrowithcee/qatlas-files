package ssh

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// maxOwnCommands is how many commands run on a host at once where each session may ask for a password.
const maxOwnCommands = 4

// direct is the connection to a host without a shared one: every session is an ssh that logs in itself. The first one
// is for files and stays open. Its end is the end of the connection.
type direct struct {
	pool          *Pool
	host, program string
	set           Settings
	config        []string

	files *session
	// fresh holds files until someone takes it.
	fresh chan *session
	// logins lets in one after another, so that the person gets one question at a time.
	logins chan struct{}

	// life ends with the connection.
	life     context.Context
	end      context.CancelCauseFunc
	mu       sync.Mutex
	sessions sync.WaitGroup

	// idle are the shells that wait for a command, and busy counts those that have one. freed closes as soon as
	// a command ends, and a new channel takes its place.
	idle  []*session
	busy  int
	freed chan struct{}

	ended chan struct{}
}

func (p *Pool) startDirect(ctx context.Context, program, name string, set Settings) (*direct, error) {
	d := &direct{pool: p, host: name, program: program, set: set, config: p.configured(), fresh: make(chan *session, 1),
		freed: make(chan struct{}), logins: make(chan struct{}, 1), ended: make(chan struct{})}
	d.life, d.end = context.WithCancelCause(context.Background())
	if err := d.separateJumps(); err != nil {
		return nil, &Error{Host: name, Kind: ErrConnect, Detail: err.Error()}
	}
	s, err := d.openFiles(ctx)
	if err != nil {
		d.end(err)
		return nil, err
	}
	d.files = s
	d.fresh <- s
	go func() {
		<-s.ended
		// No session starts after this, so the last one is known.
		d.mu.Lock()
		d.end(&Error{Host: name, Kind: fsys.ErrDisconnected})
		d.mu.Unlock()
		d.sessions.Wait()
		close(d.ended)
	}()
	return d, nil
}

func (d *direct) gone() <-chan struct{} { return d.ended }
func (d *direct) loss() error           { return d.files.loss() }
func (d *direct) alive() bool           { return d.files.alive() }

func (d *direct) stop() {
	d.files.discard()
	<-d.ended
}

// unshared keeps ssh from sharing a connection although the configuration may say so.
var unshared = []string{"ControlMaster=no", "ControlPath=none", "ControlPersist=no"}

// separateJumps does the same for the ssh to each jump host. Only its configuration reaches those.
func (d *direct) separateJumps() error {
	if d.set.Jump == "" {
		return nil
	}
	base, err := d.pool.nextPath()
	if err != nil {
		return err
	}
	path := filepath.ToSlash(base + ".conf")
	if strings.ContainsAny(path, " \t") {
		// ssh hands the path on without quotes.
		return nil
	}
	read := []string{d.pool.config}
	if d.pool.config == "" {
		system := "/etc/ssh/ssh_config"
		if runtime.GOOS == "windows" {
			system = filepath.Join(os.Getenv("ProgramData"), "ssh", "ssh_config")
		}
		read = []string{"~/.ssh/config", system}
	}
	text := "Host *\n"
	for _, option := range unshared {
		text += strings.Replace(option, "=", " ", 1) + "\n"
	}
	for _, name := range read {
		text += "Include " + quoteOption(filepath.ToSlash(name)) + "\n"
	}
	d.config = []string{"-F", path}
	return os.WriteFile(path, []byte(text), 0o600)
}

// open starts an ssh and returns it once greet has heard from the host. flags come before the host, command after it.
// The caller holds the turn for logins.
func (d *direct) open(ctx context.Context, s *session, flags []string, command string, greet func() error) error {
	if err := d.hopeless(ctx); err != nil {
		return err
	}
	err := unasked(ctx, d.logIn(ctx, s, flags, command, greet))
	d.pool.remember(ctx, d.host, s.asked, err)
	return err
}

func (d *direct) logIn(ctx context.Context, s *session, flags []string, command string, greet func() error) error {
	ctx, decline := context.WithCancelCause(ctx)
	defer decline(nil)
	defer context.AfterFunc(d.life, func() { decline(context.Cause(d.life)) })()
	g, err := d.pool.equip(ctx, d.program, d.host, d.set, d.asker(ctx, s), decline)
	if err != nil {
		return &Error{Host: d.host, Kind: ErrConnect, Detail: err.Error()}
	}
	defer g.close()
	if err := d.begin(s, newProcess(d.host, d.program, d.arguments(g, append([]string{"-T"}, flags...), command), g.env)); err != nil {
		return err
	}
	ready, odd := make(chan struct{}), make(chan error, 1)
	go func() {
		err := greet()
		if err == nil {
			close(ready)
			return
		}
		odd <- err
		if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			s.discard()
		}
	}()
	err = s.await(ctx, func() bool {
		select {
		case <-ready:
			return true
		default:
			return false
		}
	})
	if err == nil {
		return nil
	}
	// ssh has ended, and greet hears of that.
	select {
	case <-ready:
	case why := <-odd:
		if ctx.Err() == nil && !errors.Is(why, io.EOF) && !errors.Is(why, io.ErrUnexpectedEOF) {
			return &Error{Host: d.host, Kind: ErrConnect, Detail: why.Error()}
		}
	}
	return err
}

// arguments are those of an ssh that logs in itself. flags come before the host, command after it.
func (d *direct) arguments(g *gear, flags []string, command string) []string {
	args := slices.Concat(d.config, []string{"-x"}, flags)
	for _, option := range unshared {
		args = append(args, "-o", option)
	}
	return slices.Concat(args, g.options, destination(d.host), []string{command})
}

// asker puts the questions of the login of s for ctx to the person.
func (d *direct) asker(ctx context.Context, s *session) Asker {
	return func(asking context.Context, q Question) ([]byte, error) {
		// The other kinds come just once.
		if q.Kind == Secret || q.Kind == Notice {
			s.asked = true
		}
		if fsys.IsQuiet(ctx) {
			return nil, fsys.ErrUnasked
		}
		q.More = d.files != nil
		return d.pool.ask(asking, q)
	}
}

// begin runs s as a part of the connection.
func (d *direct) begin(s *session, p *process) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.life.Err() != nil {
		return context.Cause(d.life)
	}
	if err := s.start(p); err != nil {
		return &Error{Host: d.host, Kind: ErrConnect, Detail: err.Error()}
	}
	d.sessions.Go(func() {
		select {
		case <-s.ended:
		case <-d.life.Done():
			s.discard()
		}
	})
	return nil
}

// turn waits until no other login runs.
func (d *direct) turn(ctx context.Context) error {
	select {
	case d.logins <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	case <-d.life.Done():
		return context.Cause(d.life)
	}
}

// The packets that begin SFTP in version 3: what asks for it, and the kind of the answer.
var askVersion = []byte{0, 0, 0, 5, 1, 0, 0, 0, 3}

const (
	isVersion  = 2
	maxVersion = 256 << 10
)

// openFiles starts the SFTP service and asks for its version, whose answer shows that the login has succeeded.
func (d *direct) openFiles(ctx context.Context) (*session, error) {
	if err := d.turn(ctx); err != nil {
		return nil, err
	}
	defer func() { <-d.logins }()
	s := &session{}
	err := d.open(ctx, s, []string{"-s"}, "sftp", func() error {
		if _, err := s.in.Write(askVersion); err != nil {
			return io.EOF
		}
		head := make([]byte, 5)
		if _, err := io.ReadFull(s.out, head); err != nil {
			return err
		}
		size := binary.BigEndian.Uint32(head)
		if size < 1 || size > maxVersion || head[4] != isVersion {
			return errors.New("the host does not keep to the SFTP protocol")
		}
		s.version = append(head, make([]byte, size-1)...)
		_, err := io.ReadFull(s.out, s.version[len(head):])
		return err
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// serve returns the SFTP service of the connection, and another one where that is taken.
func (d *direct) serve(ctx context.Context) (io.ReadWriteCloser, error) {
	select {
	case s := <-d.fresh:
		return &greeted{session: s}, nil
	default:
	}
	s, err := d.openFiles(ctx)
	if err != nil {
		return nil, err
	}
	return &greeted{session: s}, nil
}

// greeted is an SFTP service that has told its version already. It tells that again to who takes it.
type greeted struct {
	*session
	asked, told int
}

func (g *greeted) Write(p []byte) (int, error) {
	skip := min(len(p), len(askVersion)-g.asked)
	g.asked += skip
	if skip == len(p) {
		return skip, nil
	}
	n, err := g.in.Write(p[skip:])
	return skip + n, err
}

// Read ends with what ssh says about the reason.
func (g *greeted) Read(p []byte) (int, error) {
	if g.told < len(g.version) {
		n := copy(p, g.version[g.told:])
		g.told += n
		return n, nil
	}
	n, err := g.out.Read(p)
	if err != nil {
		if said := lastLines(g.said.String()); said != "" {
			err = errors.New(said)
		}
	}
	return n, err
}

// shell returns a session for commands, one that waits where there is one. It goes to back or, for another use, to lose.
func (d *direct) shell(ctx context.Context) (*session, error) {
	for {
		s, busy, freed := d.take()
		if s != nil {
			return s, nil
		}
		logins := d.logins
		if why := d.hopeless(ctx); why != nil {
			if !busy {
				return nil, why
			}
			logins = nil
		}
		select {
		case logins <- struct{}{}:
			defer func() { <-d.logins }()
			return d.openShell(ctx)
		case <-freed:
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		case <-d.life.Done():
			return nil, context.Cause(d.life)
		}
	}
}

// take returns a shell that waits, or nil. Then busy says that others have a command, and freed closes with the next
// change of that.
func (d *direct) take() (s *session, busy bool, freed <-chan struct{}) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for len(d.idle) > 0 {
		s, d.idle = d.idle[0], d.idle[1:]
		if s.alive() {
			d.busy++
			return s, true, nil
		}
	}
	return nil, d.busy > 0, d.freed
}

func (d *direct) openShell(ctx context.Context) (*session, error) {
	s := newShell()
	err := d.open(ctx, s, nil, shellLine(s.script()), s.greet)
	if err == nil {
		d.mu.Lock()
		defer d.mu.Unlock()
		d.busy++
		return s, nil
	}
	// With 255 ssh itself has failed. Any other code comes from the host.
	var e *Error
	if errors.As(err, &e) && e.Kind == ErrConnect && s.process != nil && s.code() > 0 && s.code() != 255 {
		return nil, errNoCommands
	}
	return nil, err
}

// back takes a shell that has ended its command.
func (d *direct) back(s *session) {
	d.mu.Lock()
	keep := s.alive() && len(d.idle) < maxOwnCommands
	if keep {
		d.idle = append(d.idle, s)
	}
	d.mu.Unlock()
	d.lose()
	if !keep {
		s.discard()
	}
}

// lose is for a shell that takes no command any more.
func (d *direct) lose() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.busy--
	close(d.freed)
	d.freed = make(chan struct{})
}

func (d *direct) hopeless(ctx context.Context) error {
	d.pool.mu.Lock()
	defer d.pool.mu.Unlock()
	return d.pool.hopeless(ctx, d.host)
}
