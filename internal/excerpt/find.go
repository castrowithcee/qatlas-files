package excerpt

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"unicode/utf8"
)

// chunk is how much a search reads at once.
const chunk = 1 << 20

// Needle is a text to search for. Upper and lower case are the same.
type Needle struct {
	// lower is the text where it is plain ASCII, which is much faster to look for; else pattern finds it.
	lower   []byte
	pattern *regexp.Regexp
	reach   int
}

// NewNeedle returns nil for an empty text.
func NewNeedle(text string) *Needle {
	// An invalid byte would be no pattern, and nobody can type one.
	if text = strings.ToValidUTF8(text, ""); text == "" {
		return nil
	}
	for i := range len(text) {
		if text[i] >= utf8.RuneSelf {
			return &Needle{pattern: regexp.MustCompile("(?i)" + regexp.QuoteMeta(text)), reach: utf8.UTFMax * utf8.RuneCountInString(text)}
		}
	}
	return &Needle{lower: asciiLower([]byte(text)), reach: len(text)}
}

// Reach is the most bytes a match can take.
func (n *Needle) Reach() int {
	if n == nil {
		return 0
	}
	return n.reach
}

// Span is a match in a text or a file.
type Span struct{ Start, End int64 }

// All are the matches in data from left to right, none of which overlap.
func (n *Needle) All(data []byte) []Span {
	if n == nil {
		return nil
	}
	var out []Span
	if n.pattern != nil {
		for _, m := range n.pattern.FindAllIndex(data, -1) {
			out = append(out, Span{int64(m[0]), int64(m[1])})
		}
		return out
	}
	data = asciiLower(data)
	for at := 0; ; {
		i := bytes.Index(data[at:], n.lower)
		if i < 0 {
			return out
		}
		at += i + len(n.lower)
		out = append(out, Span{int64(at - len(n.lower)), int64(at)})
	}
}

// one is the first match that starts before limit, or the last one.
func (n *Needle) one(data []byte, limit int, last bool) (Span, bool) {
	if n.pattern != nil {
		all := n.All(data)
		for len(all) > 0 && all[len(all)-1].Start >= int64(limit) {
			all = all[:len(all)-1]
		}
		switch {
		case len(all) == 0:
			return Span{}, false
		case last:
			return all[len(all)-1], true
		}
		return all[0], true
	}
	data = asciiLower(data[:min(len(data), limit+len(n.lower)-1)])
	i := bytes.Index(data, n.lower)
	if last {
		i = bytes.LastIndex(data, n.lower)
	}
	return Span{int64(i), int64(i + len(n.lower))}, i >= 0
}

// asciiLower returns a copy, in which every byte keeps its place.
func asciiLower(data []byte) []byte {
	out := make([]byte, len(data))
	for i, c := range data {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return out
}

// Find looks for the next match at from or behind it, or with back for the last one that starts before from. At the
// end of the file it goes on at the other one. progress, which may be nil, gets the searched share of the file after
// every step.
func (s Source) Find(ctx context.Context, n *Needle, from int64, back bool, progress func(float64)) (Span, bool, error) {
	f, info, err := s.open(ctx)
	if err != nil {
		return Span{}, false, err
	}
	defer func() { _ = f.Close() }()
	from = min(max(from, 0), info.Size)
	parts := [2]Span{{from, info.Size}, {0, from}}
	if back {
		parts = [2]Span{{0, from}, {from, info.Size}}
	}
	var done int64
	for _, part := range parts {
		for part.Start < part.End {
			step := Span{part.Start, min(part.Start+chunk, part.End)}
			if back {
				step = Span{max(part.End-chunk, part.Start), part.End}
			}
			size := step.End - step.Start
			data, err := readPart(ctx, f, step.Start, min(size+int64(n.reach), info.Size-step.Start))
			if err != nil {
				return Span{}, false, err
			}
			if m, ok := n.one(data, int(size), back); ok {
				return Span{step.Start + m.Start, step.Start + m.End}, true, nil
			}
			if done += size; progress != nil {
				progress(float64(done) / float64(info.Size))
			}
			if back {
				part.End = step.Start
			} else {
				part.Start = step.End
			}
		}
	}
	return Span{}, false, nil
}
