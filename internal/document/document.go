// Package document reads a text file as a whole and saves it again without touching a byte that nobody has edited, and
// without replacing what someone else has written meanwhile.
package document

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	// MaxAny is the longest content that OpenAny takes.
	MaxAny = 64 << 20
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
	// any says that the content need not be a text. Text is then all of it, byte for byte.
	any bool
	// raw is the content of the file, byte for byte.
	raw string
	// from is the other state of the file that the text comes from, nil where that is raw. Save then has to ask
	// whatever it finds.
	from *Origin
}

// Origin tells one state of a file from another without its content.
type Origin struct {
	Exists bool   `json:"exists"`
	BOM    bool   `json:"bom,omitempty"`
	Sum    string `json:"sum,omitempty"`
}

// Origin is what the text was made from.
func (d *Document) Origin() Origin {
	if d.from != nil {
		return *d.from
	}
	o := Origin{Exists: d.Exists, BOM: d.BOM}
	if d.Exists {
		sum := sha256.Sum256([]byte(d.raw))
		o.Sum = hex.EncodeToString(sum[:])
	}
	return o
}

// From is the document for a text that was made from o. Where the file is another one by now, Save asks before it
// replaces that.
func (d *Document) From(o Origin) *Document {
	out := *d
	out.BOM, out.from = o.BOM, &o
	if now := d.Origin(); d.from == nil && now.Exists == o.Exists && now.Sum == o.Sum {
		out.from = nil
	}
	return &out
}

// AsText is the document for the editor, which takes only text.
func (d *Document) AsText() *Document {
	out := *d
	out.any = false
	return &out
}

// Unread is a document for a file that Open cannot take, so that a text can still be saved elsewhere.
func Unread(files fsys.FS, name string) *Document {
	return &Document{Files: files, Path: name, from: &Origin{Exists: true}}
}

// Open reads the file at name. Where nothing has that name, it returns an empty document that does not exist yet. Beside
// the errors of files it returns those of this package.
func Open(ctx context.Context, files fsys.FS, name string) (*Document, error) {
	return open(ctx, &Document{Files: files, Path: name})
}

// OpenAny is Open for a program that also takes what is no text, up to MaxAny.
func OpenAny(ctx context.Context, files fsys.FS, name string) (*Document, error) {
	return open(ctx, &Document{Files: files, Path: name, any: true})
}

func open(ctx context.Context, d *Document) (*Document, error) {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	files, name := d.Files, d.Path
	now, err := d.read(ctx)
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
	out.Path, out.Exists, out.raw, out.from = name, false, "", nil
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
	out.Info, out.Exists, out.raw, out.from = s.info, true, s.raw, nil
	out.Text, out.BOM = strings.CutPrefix(s.raw, bom)
	if err := Check(s.raw); err != nil {
		if !d.any {
			return nil, err
		}
		out.Text, out.BOM = s.raw, false
	}
	return &out, nil
}

// Check says why the editor cannot take content, or nil.
func Check(content string) error {
	switch {
	case strings.HasPrefix(content, "\xff\xfe"), strings.HasPrefix(content, "\xfe\xff"):
		return ErrEncoding // UTF-16 says so at its start
	case strings.ContainsRune(content, 0), excerpt.Binary([]byte(content[:min(len(content), 64<<10)])):
		return ErrBinary
	case !utf8.ValidString(content):
		return ErrEncoding
	case len(strings.TrimPrefix(content, bom)) > MaxBytes:
		return ErrTooLarge
	}
	return nil
}

// read reads the whole file. The state comes from before the content, so a change in between can only make the two look
// older than they are.
func (d *Document) read(ctx context.Context) (state, error) {
	files, name, limit := d.Files, d.Path, maxRaw
	if d.any {
		limit = MaxAny
	}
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
	if info.Size > int64(limit) {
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
		case n > limit:
			return state{}, ErrTooLarge
		}
		data = append(data, make([]byte, len(data))...)
	}
}
