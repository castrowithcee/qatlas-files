// Package filediff compares two files, each on a host of its own, and changes neither.
package filediff

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
)

const (
	// MaxText is the largest file whose lines are compared. Reading holds both in memory.
	MaxText = document.MaxBytes
	// maxLines is how many lines a comparison shows.
	maxLines = 10_000

	blockSize = 256 << 10
	bom       = "\xef\xbb\xbf"
)

// Side is one of the two files.
type Side struct {
	Files fsys.FS
	Path  string
}

// Ends are the line endings of a text.
type Ends uint8

// The line endings.
const (
	// NoEnds is a text without any line break.
	NoEnds Ends = iota
	LF
	CRLF
	Mixed
)

// File is what one side turned out to be. Ends and BOM are only known of a text.
type File struct {
	Info fsys.Info
	Ends Ends
	// BOM says that the text starts with a byte order mark.
	BOM bool
}

// Result says how two files differ.
type Result struct {
	Old, New File
	// Same says that they hold the same bytes. Otherwise First is the place of the first one that differs, counted from 0.
	Same  bool
	First int64
	// Text says that both are text and small enough to compare their lines. Diff then holds what differs beside line
	// endings and the byte order mark, so it is empty where only those do.
	Text bool
	Diff git.Diff
}

// OtherEnds reports whether the line endings differ.
func (r Result) OtherEnds() bool {
	if r.Same || !r.Text || r.Old.Ends == NoEnds || r.New.Ends == NoEnds {
		return false
	}
	// Two mixed texts without another difference have their endings at other places.
	return r.Old.Ends != r.New.Ends || r.Old.Ends == Mixed && r.Old.BOM == r.New.BOM && len(r.Diff.Hunks) == 0
}

// Error says which file could not be read.
type Error struct {
	Side Side
	// New says that it is the second one.
	New bool
	Err error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

// Compare reads both files until ctx ends. progress gets the share that is read, and may be nil. A failed file gives an
// *Error.
func Compare(ctx context.Context, old, now Side, progress func(float64)) (Result, error) {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	out := Result{}
	a, err := open(ctx, old, &out.Old.Info)
	if err != nil {
		return Result{}, &Error{Side: old, Err: err}
	}
	defer a.close()
	b, err := open(ctx, now, &out.New.Info)
	if err != nil {
		return Result{}, &Error{Side: now, New: true, Err: err}
	}
	defer b.close()
	whole, err := out.read(ctx, a, b, progress)
	switch {
	case ctx.Err() != nil:
		return Result{}, context.Cause(ctx)
	case err != nil:
		return Result{}, err
	}
	if whole && !binary(a.text) && !binary(b.text) {
		out.lines(string(a.text), string(b.text))
	}
	return out, nil
}

// reader reads one file from its start.
type reader struct {
	side Side
	file fsys.File
	buf  []byte
	// n bytes of buf are read, and done says that they are the last ones.
	n    int
	done bool
	err  error
	text []byte
}

func open(ctx context.Context, s Side, info *fsys.Info) (*reader, error) {
	// Opening a device can already have an effect.
	found, err := s.Files.Stat(ctx, s.Path)
	if err != nil {
		return nil, err
	}
	if !found.Mode.IsRegular() {
		return nil, document.ErrSpecial
	}
	f, err := s.Files.Open(ctx, s.Path)
	if err != nil {
		return nil, err
	}
	if *info, err = f.Stat(ctx); err != nil {
		_ = f.Close()
		return nil, err
	}
	return &reader{side: s, file: f, buf: make([]byte, blockSize)}, nil
}

func (r *reader) close() { _ = r.file.Close() }

func (r *reader) read(ctx context.Context, off int64) {
	r.n, r.err = 0, nil
	if r.done {
		return
	}
	r.n, r.err = r.file.ReadAt(ctx, r.buf, off)
	if errors.Is(r.err, io.EOF) {
		r.done, r.err = true, nil
	}
}

// read finds the first difference and keeps both texts. Where they are too large, it stops there and returns false.
func (r *Result) read(ctx context.Context, a, b *reader, progress func(float64)) (whole bool, err error) {
	size := max(r.Old.Info.Size, r.New.Info.Size)
	whole, r.Same = size <= MaxText, true
	for off := int64(0); ; off += blockSize {
		var both sync.WaitGroup
		both.Go(func() { a.read(ctx, off) })
		both.Go(func() { b.read(ctx, off) })
		both.Wait()
		for _, one := range []*reader{a, b} {
			if one.err != nil {
				return false, &Error{Side: one.side, New: one == b, Err: one.err}
			}
		}
		x, y := a.buf[:a.n], b.buf[:b.n]
		if r.Same && !bytes.Equal(x, y) {
			r.Same, r.First = false, off+first(x, y)
		}
		if whole {
			a.text, b.text = append(a.text, x...), append(b.text, y...)
			// Some files, such as those in /proc, hold more than their size says.
			whole = max(len(a.text), len(b.text)) <= MaxText
		}
		if a.done && b.done || !whole && !r.Same {
			return whole, nil
		}
		if progress != nil && size > 0 {
			progress(min(float64(off+blockSize)/float64(size), 1))
		}
	}
}

func first(a, b []byte) int64 {
	n := min(len(a), len(b))
	for i := range n {
		if a[i] != b[i] {
			return int64(i)
		}
	}
	return int64(n)
}

func binary(text []byte) bool { return bytes.IndexByte(text, 0) >= 0 || excerpt.Binary(text) }

// lines compares two texts.
func (r *Result) lines(a, b string) {
	r.Text = true
	a, b = r.Old.plain(a), r.New.plain(b)
	if a != b {
		found, more := document.Compare(a, b, maxLines)
		r.Diff = git.Diff{Hunks: hunks(found), Cut: more}
	}
}

// plain notes and takes away what lines do not show: the byte order mark and the kind of line endings.
func (f *File) plain(text string) string {
	text, f.BOM = strings.CutPrefix(text, bom)
	all, windows := strings.Count(text, "\n"), strings.Count(text, "\r\n")
	switch {
	case all == 0:
		f.Ends = NoEnds
	case windows == 0:
		f.Ends = LF
	case windows == all:
		f.Ends = CRLF
	default:
		f.Ends = Mixed
	}
	return strings.ReplaceAll(text, "\r\n", "\n")
}

// hunks puts the lines between two gaps together. A line of both texts has only its number in the new one, and ahead is
// how many lines that has more so far.
func hunks(lines []document.Line) []git.Hunk {
	var out []git.Hunk
	ahead, fresh := 0, true
	for _, l := range lines {
		if l.Op == document.Gap {
			fresh = true
			continue
		}
		if fresh {
			h := git.Hunk{OldStart: l.Number - ahead, NewStart: l.Number}
			if l.Op == document.Theirs {
				h.OldStart, h.NewStart = l.Number, l.Number+ahead
			}
			out, fresh = append(out, h), false
		}
		h := &out[len(out)-1]
		one := git.Line{Sign: ' ', Text: l.Text, NoBreak: l.Open}
		switch l.Op {
		case document.Theirs:
			one.Sign = '-'
			h.OldLines++
			ahead--
		case document.Mine:
			one.Sign = '+'
			h.NewLines++
			ahead++
		default:
			h.OldLines++
			h.NewLines++
		}
		h.Lines = append(h.Lines, one)
	}
	return out
}
