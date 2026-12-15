package ssh

import (
	"bufio"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Limits for a configuration that includes itself or something that is none.
const (
	maxConfigFiles = 256
	maxConfigDepth = 16
	maxConfigSize  = 4 << 20
)

// Hosts returns the names in the SSH configuration of the user in their order, without patterns. No configuration
// is no error. With an error it still returns the names of the files it could read.
func (p *Pool) Hosts() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	return hostsIn(filepath.Join(home, ".ssh", "config"), home)
}

func hostsIn(config, home string) ([]string, error) {
	r := &configReader{home: home, dir: filepath.Dir(config)}
	r.file(config, 0)
	return r.names, errors.Join(r.errs...)
}

// configReader collects names. ssh itself decides which values apply to a name.
type configReader struct {
	home, dir string
	files     int
	names     []string
	errs      []error
}

func (r *configReader) file(name string, depth int) {
	if r.files++; r.files > maxConfigFiles || depth > maxConfigDepth {
		return
	}
	// Opening anything but a regular file could block.
	st, err := os.Stat(name)
	if err == nil && !st.Mode().IsRegular() {
		err = &fs.PathError{Op: "read", Path: name, Err: errors.New("not a regular file")}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	var f *os.File
	if err == nil {
		f, err = os.Open(name)
	}
	if err != nil {
		r.errs = append(r.errs, err)
		return
	}
	defer f.Close()
	lines := bufio.NewScanner(io.LimitReader(f, maxConfigSize))
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		r.line(lines.Text(), depth)
	}
	if err := lines.Err(); err != nil {
		r.errs = append(r.errs, err)
	}
}

func (r *configReader) line(line string, depth int) {
	words := splitLine(line)
	if len(words) < 2 {
		return
	}
	switch strings.ToLower(words[0]) {
	case "host":
		for _, name := range words[1:] {
			if !strings.ContainsAny(name, "*?!") && CheckHost(name) == nil && !slices.Contains(r.names, name) {
				r.names = append(r.names, name)
			}
		}
	case "include":
		for _, pattern := range words[1:] {
			if rest, ok := strings.CutPrefix(pattern, "~/"); ok {
				pattern = filepath.Join(r.home, rest)
			} else if !filepath.IsAbs(pattern) {
				pattern = filepath.Join(r.dir, pattern)
			}
			files, _ := filepath.Glob(pattern)
			for _, f := range files {
				r.file(f, depth+1)
			}
		}
	}
}

// splitLine returns the keyword and the arguments of a line: separated by blanks, the keyword also by one "=",
// arguments with blanks in double quotes, and "#" before a word starts a comment.
func splitLine(line string) []string {
	var words []string
	for rest := strings.TrimSpace(line); rest != "" && rest[0] != '#'; {
		var word string
		if len(words) > 0 && rest[0] == '"' {
			word, rest, _ = strings.Cut(rest[1:], `"`)
		} else {
			ends := " \t"
			if len(words) == 0 {
				ends += "="
			}
			end := strings.IndexAny(rest, ends)
			if end < 0 {
				end = len(rest)
			}
			word, rest = rest[:end], rest[end:]
		}
		words = append(words, word)
		rest = strings.TrimLeft(rest, " \t")
		if len(words) == 1 {
			rest = strings.TrimLeft(strings.TrimPrefix(rest, "="), " \t")
		}
	}
	return words
}
