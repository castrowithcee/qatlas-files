package store

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/castrowithcee/qatlas-kit/configfile"
)

// ErrChanged means that the file changed since the revision a change was based on. Nothing was written.
var ErrChanged = configfile.ErrConflict

// Revision names the exact content of a file that was read.
type Revision = configfile.Revision

// FormatError is a file qfiles cannot read. qfiles goes on with the defaults and never writes such a file.
type FormatError struct {
	Path string
	// Line is 0 where the reason names none.
	Line   int
	Reason string
}

func (e *FormatError) Error() string {
	if e.Line == 0 {
		return e.Path + ": " + e.Reason
	}
	return fmt.Sprintf("%s:%d: %s", e.Path, e.Line, e.Reason)
}

// NewerError is a file of a newer qfiles. It is never written.
type NewerError struct {
	Path         string
	Found, Known int
}

func (e *NewerError) Error() string {
	return fmt.Sprintf("%s: format version %d is newer than %d, the newest this qfiles knows", e.Path, e.Found, e.Known)
}

// format is the format of one file.
type format[T any] struct {
	defaults func() T
	check    func(T) error
	// identity are the keys that name an entry of a list, so that its comments stay with it.
	identity []string
	// migrations are the steps between versions: the first changes version 1 into 2. The newest version is one more
	// than there are steps, and a file without a version has version 1.
	migrations []func(root *yaml.Node) error
}

func (f format[T]) version() int { return len(f.migrations) + 1 }

// File is one YAML file. A change touches only the values that differ: comments, unknown keys and everything else
// stay as the person wrote them.
type File[T any] struct {
	format format[T]
	disk   *configfile.Store[[]byte]
}

func newFile[T any](path string, f format[T]) (*File[T], error) {
	same := func(b []byte) ([]byte, error) { return b, nil }
	file := &File[T]{format: f}
	disk, err := configfile.NewStore(path, configfile.Codec[[]byte]{
		Encode: same, Decode: same,
		Validate: func(b []byte) error { _, _, err := file.parse(b); return err },
	}, configfile.WithPrivateReplace())
	file.disk = disk
	return file, err
}

// Path is the place of the file.
func (f *File[T]) Path() string { return f.disk.Path() }

// Load reads the file. A missing one gives the defaults without an error. With a *FormatError or *NewerError the
// value is the defaults, so that qfiles can go on.
func (f *File[T]) Load() (T, Revision, error) {
	data, rev, err := f.disk.Snapshot()
	if errors.Is(err, fs.ErrNotExist) {
		return f.format.defaults(), configfile.RevisionAbsent, nil
	}
	if err != nil {
		return f.format.defaults(), rev, err
	}
	value, _, err := f.parse(data)
	if err != nil {
		return f.format.defaults(), rev, err
	}
	return value, rev, nil
}

// Update changes the file as it is now, so changes made meanwhile stay. It suits a change that does not depend on
// what a person saw, such as adding a favorite.
func (f *File[T]) Update(change func(*T) error) error {
	_, err := f.disk.Update(func(data []byte) ([]byte, error) { return f.apply(data, change) })
	return err
}

// UpdateFrom changes the file only while it has the revision a person saw, else it returns ErrChanged.
func (f *File[T]) UpdateFrom(seen Revision, change func(*T) error) error {
	return f.disk.Transact(seen, func(save func([]byte) (Revision, error)) error {
		data, _, err := f.disk.Snapshot()
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		next, err := f.apply(data, change)
		if err != nil {
			return err
		}
		_, err = save(next)
		return err
	})
}

// apply returns data with the change. An unreadable or newer document is refused.
func (f *File[T]) apply(data []byte, change func(*T) error) ([]byte, error) {
	value, doc, err := f.parse(data)
	if err != nil {
		return nil, err
	}
	var before, after yaml.Node
	if err := before.Encode(value); err != nil {
		return nil, err
	}
	if err := change(&value); err != nil {
		return nil, err
	}
	if f.format.check != nil {
		if err := f.format.check(value); err != nil {
			return nil, err
		}
	}
	if err := after.Encode(value); err != nil {
		return nil, err
	}
	root := doc.Content[0]
	if !equal(&before, &after) && hasAlias(root) {
		expand(root)
		dropAnchors(root)
	}
	setVersion(root, f.format.version())
	merge(root, &before, &after, f.format.identity)
	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2)
	if err := errors.Join(enc.Encode(doc), enc.Close()); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// parse reads data and brings it to the newest version. Empty data gives the defaults.
func (f *File[T]) parse(data []byte) (T, *yaml.Node, error) {
	value := f.format.defaults()
	doc := &yaml.Node{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(doc); err != nil && !errors.Is(err, io.EOF) {
		return value, nil, f.formatError(err)
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind == yaml.ScalarNode && doc.Content[0].Tag == "!!null" {
		// Comments alone stay: they hang on the document or on its empty value.
		root := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if len(doc.Content) > 0 {
			root.HeadComment, root.FootComment = doc.Content[0].HeadComment, doc.Content[0].FootComment
		} else if len(bytes.TrimSpace(data)) > 0 {
			root.HeadComment = string(bytes.TrimSpace(data))
		}
		doc.Kind, doc.Content = yaml.DocumentNode, []*yaml.Node{root}
		return value, doc, nil
	}
	if err := dec.Decode(&yaml.Node{}); !errors.Is(err, io.EOF) {
		return value, nil, &FormatError{Path: f.Path(), Reason: "holds more than one YAML document"}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return value, nil, &FormatError{Path: f.Path(), Line: root.Line, Reason: "must hold keys with values"}
	}
	if err := f.migrate(root); err != nil {
		return value, nil, err
	}
	if err := root.Decode(&value); err != nil {
		return f.format.defaults(), nil, f.formatError(err)
	}
	if f.format.check != nil {
		if err := f.format.check(value); err != nil {
			// The text begins with the key it is about.
			key, _, _ := strings.Cut(err.Error(), " ")
			if node := child(root, key); node != nil {
				err = at(node, "%w", err)
			}
			return f.format.defaults(), nil, f.formatError(err)
		}
	}
	return value, doc, nil
}

func (f *File[T]) migrate(root *yaml.Node) error {
	version := 1
	if i := keyIndex(root, "version"); i >= 0 {
		node := root.Content[i+1]
		n, err := strconv.Atoi(node.Value)
		if err != nil || n < 1 {
			return &FormatError{Path: f.Path(), Line: node.Line, Reason: "version must be a whole number from 1"}
		}
		version = n
	}
	if known := f.format.version(); version > known {
		return &NewerError{Path: f.Path(), Found: version, Known: known}
	}
	for _, step := range f.format.migrations[version-1:] {
		if err := step(root); err != nil {
			return f.formatError(err)
		}
	}
	return nil
}

var lineOf = regexp.MustCompile(`line (\d+): `)

// formatError takes the line out of the text of err, which the YAML package puts there.
func (f *File[T]) formatError(err error) error {
	var typed *yaml.TypeError
	text := err.Error()
	if errors.As(err, &typed) {
		text = typed.Errors[0]
	}
	out := &FormatError{Path: f.Path(), Reason: text}
	if at := lineOf.FindStringSubmatchIndex(text); at != nil {
		out.Line, _ = strconv.Atoi(text[at[2]:at[3]])
		out.Reason = text[at[1]:]
	}
	return out
}

// at is an error about the value of node.
func at(node *yaml.Node, format string, args ...any) error {
	return fmt.Errorf("line %d: "+format, append([]any{node.Line}, args...)...)
}
