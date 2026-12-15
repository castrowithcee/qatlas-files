// Package document reads a text file as a whole and saves it again without touching a byte that nobody has edited, and
// without replacing what someone else has written meanwhile.
package document

import (
	"context"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

const (
	// MaxBytes is the longest text. Reading and saving hold it in memory as a whole.
	MaxBytes = 8 << 20
	// bom marks the start of some UTF-8 files. It is no part of the text.
	bom = "\xef\xbb\xbf"
	// maxRaw is the most a file can hold with a text of MaxBytes.
	maxRaw = MaxBytes + len(bom)
)

// What keeps a file from being edited.
var (
	ErrTooLarge = errors.New("too large to edit")
	ErrBinary   = errors.New("no text")
	ErrEncoding = errors.New("no UTF-8")
	// ErrSpecial means a folder, a device or anything else that is no regular file. Those are never opened.
	ErrSpecial = errors.New("no regular file")
)

// Document is a text with the state its file had when it was read or saved. It does not change, so every goroutine may
// use it.
type Document struct {
	Files fsys.FS
	Path  string
	// Info describes what Path leads to. Exists is false while there is nothing, and saving then makes the file.
	Info   fsys.Info
	Exists bool
	// Text is the content without the byte order mark, which BOM stands for.
	Text string
	BOM  bool
	// raw is the content of the file, byte for byte.
	raw string
}

// Open reads the file at name. Where nothing has that name, it returns an empty document that does not exist yet. Beside
// the errors of files it returns those of this package.
func Open(ctx context.Context, files fsys.FS, name string) (*Document, error) {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	d := &Document{Files: files, Path: name}
	now, err := read(ctx, files, name)
	if errors.Is(err, fsys.ErrNotExist) {
		// A link that leads nowhere has the name, so no file could be made under it.
		_, lerr := files.Lstat(ctx, name)
		switch {
		case errors.Is(lerr, fsys.ErrNotExist):
			return d, nil
		case lerr != nil:
			return nil, lerr
		}
	}
	if err != nil {
		return nil, err
	}
	return d.with(now)
}

// At is the document with its text for another file, which Save then makes. It keeps the permissions, so that a private
// text does not become public.
func (d *Document) At(name string) *Document {
	out := *d
	out.Path, out.Exists, out.raw = name, false, ""
	return &out
}

// state is what a file held at one moment.
type state struct {
	info fsys.Info
	raw  string
}

// with is the document with the text the file holds in s.
func (d *Document) with(s state) (*Document, error) {
	out := *d
	out.Info, out.Exists, out.raw = s.info, true, s.raw
	out.Text, out.BOM = strings.CutPrefix(s.raw, bom)
	switch {
	case strings.HasPrefix(s.raw, "\xff\xfe"), strings.HasPrefix(s.raw, "\xfe\xff"):
		return nil, ErrEncoding // UTF-16 says so at its start
	case strings.ContainsRune(s.raw, 0), excerpt.Binary([]byte(s.raw[:min(len(s.raw), 64<<10)])):
		return nil, ErrBinary
	case !utf8.ValidString(s.raw):
		return nil, ErrEncoding
	case len(out.Text) > MaxBytes:
		return nil, ErrTooLarge
	}
	return &out, nil
}

// read reads the whole file. The state comes from before the content, so a change in between can only make the two look
// older than they are.
func read(ctx context.Context, files fsys.FS, name string) (state, error) {
	info, err := files.Stat(ctx, name)
	if err != nil {
		return state{}, err
	}
	if !info.Mode.IsRegular() {
		return state{}, ErrSpecial
	}
	f, err := files.Open(ctx, name)
	if err != nil {
		return state{}, err
	}
	defer func() { _ = f.Close() }()
	if info, err = f.Stat(ctx); err != nil {
		return state{}, err
	}
	if info.Size > int64(maxRaw) {
		return state{}, ErrTooLarge
	}
	// Some files, such as those in /proc, hold more than their size says.
	data := make([]byte, info.Size+4096)
	for n := 0; ; {
		m, err := f.ReadAt(ctx, data[n:], int64(n))
		n += m
		switch {
		case errors.Is(err, io.EOF):
			return state{info, string(data[:n])}, nil
		case err != nil:
			return state{}, err
		case n > maxRaw:
			return state{}, ErrTooLarge
		}
		data = append(data, make([]byte, len(data))...)
	}
}
