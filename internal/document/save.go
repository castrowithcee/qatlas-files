package document

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// maxTries bounds how often Save looks again because something changed the file just then.
const maxTries = 3

// Conflict is the error of a Save that would lose what someone else did. The file is as it was.
type Conflict struct {
	// Err says what keeps the file from being read: fsys.ErrNotExist where it is gone, ErrTooLarge or ErrSpecial. Nil
	// means that it holds something else now.
	Err error
	// Broken says that this Save has written a part before it met the change.
	Broken bool

	now  state
	mine string
}

func (c *Conflict) Error() string {
	if c.Err != nil {
		return "changed meanwhile: " + c.Err.Error()
	}
	return "changed meanwhile"
}

func (c *Conflict) Unwrap() error { return c.Err }

// Over is the document for a Save that may replace what c has found, but nothing that comes after it.
func (d *Document) Over(c *Conflict) *Document {
	out := *d
	out.raw, out.Exists, out.from = c.now.raw, c.Err == nil, nil
	return &out
}

// Found is the document as c has found it. The error is that of Open.
func (d *Document) Found(c *Conflict) (*Document, error) {
	if c.Err != nil {
		return nil, c.Err
	}
	return d.with(c.now)
}

// Save writes text to the file, or makes the file, and returns the document as it is then. Where the file does not hold
// what it held when d was read, it returns a *Conflict. A file that holds text already counts as saved, also when an
// earlier Save broke off at the very end. Only an error that is fsys.ErrIncomplete leaves the file changed.
//
// Once the first byte is on its way, the end of ctx does not stop the write any more.
func (d *Document) Save(ctx context.Context, text string) (*Document, error) {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	next := *d
	next.Text, next.raw, next.Exists, next.from = text, text, true, nil
	if d.BOM {
		next.raw = bom + text
	}
	broken := false
	for try := 1; ; try++ {
		info, again, err := d.attempt(ctx, next.raw)
		if err == nil {
			next.Info = info
			return &next, nil
		}
		broken = broken || errors.Is(err, fsys.ErrIncomplete)
		if c := (*Conflict)(nil); errors.As(err, &c) {
			c.Broken = broken
		}
		if !again || try == maxTries {
			return nil, err
		}
	}
}

// attempt looks at the file and writes raw if it may. With again, something changed the file between the two.
func (d *Document) attempt(ctx context.Context, raw string) (info fsys.Info, again bool, err error) {
	now, err := read(ctx, d.Files, d.Path)
	gone := errors.Is(err, fsys.ErrNotExist)
	switch {
	case gone && !d.Exists && d.from == nil:
		return d.create(ctx, raw)
	case gone, errors.Is(err, ErrTooLarge), errors.Is(err, ErrSpecial):
		return info, false, &Conflict{Err: err, mine: raw}
	case err != nil:
		return info, false, err
	case now.raw == raw:
		return now.info, false, nil
	case !d.Exists || d.from != nil || now.raw != d.raw:
		return info, false, &Conflict{now: now, mine: raw}
	}
	info, err = replace(ctx, d.Files, d.Path, raw, now.info.Version())
	return info, errors.Is(err, fsys.ErrChanged), err
}

func (d *Document) create(ctx context.Context, raw string) (info fsys.Info, again bool, err error) {
	perm := d.Info.Mode.Perm()
	if perm == 0 {
		perm = 0o666
	}
	if err := d.Files.Create(ctx, d.Path, perm, strings.NewReader(raw)); err != nil {
		return info, errors.Is(err, fsys.ErrExist), err
	}
	// The file is there, whatever the host says now. Only the permissions are of use later on.
	if info, err = d.Files.Stat(ctx, d.Path); err != nil {
		info = d.Info
	}
	return info, false, nil
}

// replace stops with ctx only until it reads the first byte of raw. The tab that asked for it may close at any time,
// which must not leave half a file.
func replace(ctx context.Context, files fsys.FS, name, raw string, expected fsys.Version) (fsys.Info, error) {
	write, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	content := &started{Content: strings.NewReader(raw), ctx: ctx, begin: sync.OnceValue(context.AfterFunc(ctx, cancel))}
	return files.Replace(write, name, content, expected)
}

// started calls begin before its first byte is read, and has none to give where that returns false.
type started struct {
	fsys.Content
	ctx   context.Context
	begin func() bool
}

func (s *started) ReadAt(p []byte, off int64) (int, error) {
	if !s.begin() {
		return 0, context.Cause(s.ctx)
	}
	return s.Content.ReadAt(p, off)
}
