// Package excerpt reads parts of files of any size, so that nobody ever holds a whole log in memory.
package excerpt

import (
	"bytes"
	"context"
	"errors"
	"io"
	"unicode/utf8"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

const (
	// Size is the most an Excerpt holds.
	Size = 512 << 10
	// MaxLine is the longest piece of a line. A longer line comes in several pieces.
	MaxLine = 4 << 10
	// before is how much of an excerpt lies before the place asked for.
	before = Size / 4
	// markSize is how much of the known content tells a file that grew from another one under its name.
	markSize = 1 << 10
	// probeSize is how much of a file decides whether it is text.
	probeSize = 8 << 10
)

// Source is a regular file on a host. Every call opens it anew, so a file that takes the name is read from then on.
type Source struct {
	Files fsys.FS
	Path  string
}

// Excerpt is a part of a file. It does not change.
type Excerpt struct {
	// Info describes the file when the excerpt was read.
	Info fsys.Info
	// Start is the place of Data in the file. Data begins with a line, or with a piece of one where that line is
	// longer than MaxLine.
	Start int64
	Data  []byte
	Lines []Line
	// First is the number of the line Data begins in, 0 where nobody has counted the lines before it.
	First int64

	// begins says that Data begins with a line.
	begins bool
	// limit is the most bytes it was read with.
	limit int
}

// Line is a piece of a line without its line break: Data[Start:End].
type Line struct {
	Start, End int32
	// Row counts the line breaks in Data before it, and Col the bytes of its line in Data before it.
	Row, Col int32
}

// End is the place in the file behind Data.
func (e *Excerpt) End() int64 { return e.Start + int64(len(e.Data)) }

// AtEnd reports whether the excerpt reaches the end of the file.
func (e *Excerpt) AtEnd() bool { return e.End() >= e.Info.Size }

// Number is the number of the line l begins, or 0 where l continues one or the number is not known.
func (e *Excerpt) Number(l Line) int64 {
	if e.First == 0 || l.Col > 0 || l.Row == 0 && !e.begins {
		return 0
	}
	return e.First + int64(l.Row)
}

// Binary reports whether data, the start of a file, is no text: it holds a zero byte, or more than a tenth of it is
// no UTF-8.
func Binary(data []byte) bool {
	data = data[:min(len(data), probeSize)]
	if bytes.IndexByte(data, 0) >= 0 {
		return true
	}
	bad := 0
	for rest := data; len(rest) > 0; {
		r, n := utf8.DecodeRune(rest)
		if r == utf8.RuneError && n == 1 && utf8.FullRune(rest) {
			bad++
		}
		rest = rest[n:]
	}
	return bad > len(data)/10
}

// startFor is where an excerpt around off begins before it is moved to the start of a line.
func startFor(off, size int64) int64 {
	return max(min(off-before, size-Size), 0)
}

// Suits reports whether the place off has as much of the file around it as a new excerpt would give it.
func (e *Excerpt) Suits(off int64) bool {
	const margin = Size / 8
	if (e.Start == 0 || off-e.Start >= margin) && (e.AtEnd() || e.End()-off >= margin) {
		return true
	}
	start := startFor(off, e.Info.Size)
	return e.limit == Size && start <= e.Start && e.Start <= start+MaxLine
}

// Head reads the first limit bytes.
func (s Source) Head(ctx context.Context, limit int) (*Excerpt, error) {
	return s.read(ctx, func(int64) int64 { return 0 }, limit)
}

// Around reads the part of the file around off. A place past the end is the end.
func (s Source) Around(ctx context.Context, off int64) (*Excerpt, error) {
	return s.read(ctx, func(size int64) int64 { return startFor(off, size) }, Size)
}

// Tail reads the end of the file.
func (s Source) Tail(ctx context.Context) (*Excerpt, error) {
	return s.read(ctx, func(size int64) int64 { return startFor(size, size) }, Size)
}

func (s Source) read(ctx context.Context, from func(size int64) int64, limit int) (*Excerpt, error) {
	f, info, err := s.open(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return read(ctx, f, info, from(info.Size), limit)
}

func (s Source) open(ctx context.Context) (fsys.File, fsys.Info, error) {
	f, err := s.Files.Open(ctx, s.Path)
	if err != nil {
		return nil, fsys.Info{}, err
	}
	info, err := f.Stat(ctx)
	if err != nil {
		_ = f.Close()
		return nil, fsys.Info{}, err
	}
	return f, info, nil
}

func read(ctx context.Context, f fsys.File, info fsys.Info, start int64, limit int) (*Excerpt, error) {
	// One byte more at the front shows whether the first line begins here.
	lead := min(start, 1)
	data, err := readPart(ctx, f, start-lead, min(int64(limit), info.Size-start)+lead)
	if err != nil {
		return nil, err
	}
	if int64(len(data)) < lead {
		return nil, &fsys.Error{Op: fsys.OpRead, Path: info.Name, Kind: fsys.ErrChanged}
	}
	e := &Excerpt{Info: info, Start: start, Data: data[lead:], limit: limit, begins: start == 0 || data[0] == '\n'}
	if start == 0 {
		e.First = 1
	}
	if !e.begins {
		e.cut(0)
	}
	e.split()
	return e, nil
}

// readPart reads up to n bytes; fewer come only at the end of the file.
func readPart(ctx context.Context, f fsys.File, off, n int64) ([]byte, error) {
	data := make([]byte, max(n, 0))
	got, err := f.ReadAt(ctx, data, off)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return data[:got], nil
}

// cut drops the first n bytes, and then what is left of the line they end in unless that is a long one.
func (e *Excerpt) cut(n int) {
	at := n
	if i := bytes.IndexByte(e.Data[n:min(n+MaxLine, len(e.Data))], '\n'); i >= 0 {
		at += i + 1
		e.begins = true
	} else {
		e.begins = false
		for at < len(e.Data) && at < n+utf8.UTFMax && !utf8.RuneStart(e.Data[at]) {
			at++
		}
	}
	if e.First > 0 {
		e.First += int64(bytes.Count(e.Data[:at], []byte{'\n'}))
	}
	e.Start += int64(at)
	e.Data = e.Data[at:]
}

// split finds the lines. A line break at the very end adds no empty line.
func (e *Excerpt) split() {
	e.Lines = make([]Line, 0, bytes.Count(e.Data, []byte{'\n'})+1)
	row, at := int32(0), 0
	for at < len(e.Data) {
		end, next := len(e.Data), len(e.Data)
		if i := bytes.IndexByte(e.Data[at:], '\n'); i >= 0 {
			end, next = at+i, at+i+1
			if i > 0 && e.Data[end-1] == '\r' {
				end--
			}
		}
		for begin := at; ; {
			stop := end
			if end-at > MaxLine {
				stop = at + MaxLine
				for stop > at+MaxLine-utf8.UTFMax && !utf8.RuneStart(e.Data[stop]) {
					stop--
				}
			}
			e.Lines = append(e.Lines, Line{Start: int32(at), End: int32(stop), Row: row, Col: int32(at - begin)})
			if at = stop; at == end {
				break
			}
		}
		at = next
		row++
	}
}

// NumberFrom counts on from prev, another excerpt of the same file, where the two touch. It leaves the numbers
// unknown where their common part differs, since the file has changed then.
func (e *Excerpt) NumberFrom(prev *Excerpt) {
	if e.First > 0 || prev == nil || prev.First == 0 {
		return
	}
	same := func(a, b []byte) bool { n := min(len(a), len(b)); return bytes.Equal(a[:n], b[:n]) }
	breaks := func(data []byte) int64 { return int64(bytes.Count(data, []byte{'\n'})) }
	switch {
	case e.Start >= prev.Start && e.Start <= prev.End() && same(prev.Data[e.Start-prev.Start:], e.Data):
		e.First = prev.First + breaks(prev.Data[:e.Start-prev.Start])
	case prev.Start >= e.Start && prev.Start <= e.End() && same(e.Data[prev.Start-e.Start:], prev.Data):
		e.First = prev.First - breaks(e.Data[:prev.Start-e.Start])
	}
}

// Follow looks at the file again. It returns nil where nothing has changed since e was read, and replaced where the
// file was cut or another one took its name. An excerpt that ends with the file goes on to its new end.
func (s Source) Follow(ctx context.Context, e *Excerpt) (next *Excerpt, replaced bool, err error) {
	f, info, err := s.open(ctx)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = f.Close() }()
	if info.Version().Same(e.Info.Version()) {
		return nil, false, nil
	}
	same := info.Size >= e.Info.Size
	if mark := e.Data[max(len(e.Data)-markSize, 0):]; same && len(mark) > 0 {
		now, err := readPart(ctx, f, e.End()-int64(len(mark)), int64(len(mark)))
		if err != nil {
			return nil, false, err
		}
		same = bytes.Equal(mark, now)
	}
	grown := info.Size - e.End()
	switch {
	case !same || e.AtEnd() && grown > Size/2:
		next, err = read(ctx, f, info, startFor(info.Size, info.Size), Size)
		return next, !same, err
	case !e.AtEnd():
		later := *e
		later.Info = info
		return &later, false, nil
	}
	more, err := readPart(ctx, f, e.End(), grown)
	if err != nil {
		return nil, false, err
	}
	next = &Excerpt{Info: info, Start: e.Start, First: e.First, begins: e.begins, limit: Size}
	next.Data = append(append(make([]byte, 0, len(e.Data)+len(more)), e.Data...), more...)
	if len(next.Data) > Size {
		next.cut(len(next.Data) - Size)
	}
	next.split()
	return next, false, nil
}
