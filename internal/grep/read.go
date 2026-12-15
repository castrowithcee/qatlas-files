package grep

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"path"
	"sync"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

const (
	// readers is how many files are read at once.
	readers = 8
	// blockSize is how much is read in one go, and what decides whether a file is text.
	blockSize = 64 << 10
)

// readFiles searches the files of this device here.
func (s *Search) readFiles(ctx context.Context, t Tree, names []string) error {
	var all sync.WaitGroup
	next := make(chan string)
	for range readers {
		all.Go(func() {
			for name := range next {
				found, long, err := s.readFile(ctx, t, name)
				if s.add(found...) != nil || ctx.Err() != nil {
					continue
				}
				s.update(func(st *Status) {
					st.LongLines += long
					if err != nil {
						st.Unreadable++
					}
				})
			}
		})
	}
	for _, name := range names {
		select {
		case next <- name:
		case <-ctx.Done():
		}
	}
	close(next)
	all.Wait()
	return context.Cause(ctx)
}

// readFile returns the matches of one file and how many lines are too long. A file with a zero byte is none of text.
func (s *Search) readFile(ctx context.Context, t Tree, name string) (found []Match, long int, err error) {
	f, err := t.Files.Open(ctx, path.Join(t.Root, name))
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = f.Close() }()
	in := bufio.NewReaderSize(io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, math.MaxInt64), blockSize)
	if head, err := in.Peek(blockSize); bytes.IndexByte(head, 0) >= 0 || err != nil && !errors.Is(err, io.EOF) {
		if errors.Is(err, io.EOF) {
			err = nil
		}
		return nil, 0, err
	}
	l := splitter{longest: maxLine, take: func(number, off int64, line []byte) error {
		if bytes.IndexByte(line, 0) >= 0 {
			return io.EOF
		}
		if s.hits.first(line, 0) != nil {
			if found = append(found, s.hits.match(name, number, off, line)); len(found) > maxMatches {
				return io.EOF
			}
		}
		return nil
	}}
	_, err = in.WriteTo(&l)
	if err == nil {
		err = l.end()
	}
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return found, l.long, err
}

// splitter hands over what is written to it line by line, without the line break. A line longer than longest is only
// counted.
type splitter struct {
	take    func(number, off int64, line []byte) error
	longest int
	long    int

	rest []byte
	// number and off are those of the line that rest begins, and dropped what its beginning without rest takes.
	number, off, dropped int64
}

func (l *splitter) Write(p []byte) (int, error) {
	n := len(p)
	for {
		cut := bytes.IndexByte(p, '\n')
		if cut < 0 {
			l.keep(p)
			return n, nil
		}
		line := p[:cut]
		if len(l.rest) > 0 || l.dropped > 0 {
			l.keep(line)
			line = l.rest
		}
		if err := l.give(line, 1); err != nil {
			return 0, err
		}
		p = p[cut+1:]
	}
}

func (l *splitter) keep(p []byte) {
	if l.dropped == 0 && len(l.rest)+len(p) <= l.longest {
		l.rest = append(l.rest, p...)
		return
	}
	l.dropped += int64(len(l.rest) + len(p))
	l.rest = l.rest[:0]
}

// give hands over a line that ends with end more bytes.
func (l *splitter) give(line []byte, end int64) error {
	number, off := l.number+1, l.off
	l.number, l.off = number, off+int64(len(line))+l.dropped+end
	whole := l.dropped == 0 && len(line) <= l.longest
	l.rest, l.dropped = l.rest[:0], 0
	if !whole {
		l.long++
		return nil
	}
	return l.take(number, off, bytes.TrimSuffix(line, []byte{'\r'}))
}

// end hands over a last line without a line break.
func (l *splitter) end() error {
	if len(l.rest) == 0 && l.dropped == 0 {
		return nil
	}
	return l.give(l.rest, 0)
}
