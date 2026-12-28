package archive

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"strconv"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/archive"
	"github.com/klauspost/compress/zstd"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// MaxEntries limits the memory a directory takes; folders without an entry of their own count as well.
const MaxEntries = 1 << 20

// maxWindow is what the program zstd takes without being asked for more.
const maxWindow = 128 << 20

// Zstd is the compression the kit does not know itself.
var Zstd = kit.Compression{
	Format:  "tar.zst",
	Endings: []string{".tar.zst", ".tzst"},
	Match:   isZstd,
	// One at a time means without goroutines, so neither side needs a Close after an error.
	NewReader: func(in io.Reader) (io.Reader, error) {
		return zstd.NewReader(in, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(maxWindow))
	},
	Trailing: zstd.ErrMagicMismatch,
	NewWriter: func(out io.Writer) (io.WriteCloser, error) {
		return zstd.NewWriter(out, zstd.WithEncoderConcurrency(1))
	},
}

// isZstd also takes a frame to skip, which some programs put first.
func isZstd(head []byte) bool {
	if len(head) < 4 {
		return false
	}
	magic := binary.LittleEndian.Uint32(head)
	return magic == 0xFD2FB528 || magic&0xFFFFFFF0 == 0x184D2A50
}

// Options are those qfiles reads archives with: entries are limited, what they unpack to is not.
func Options() kit.Options {
	return kit.Options{Compressions: []kit.Compression{Zstd}, MaxEntries: MaxEntries, MaxBytes: math.MaxInt64}
}

// File is an open file of the file access as the kit reads it.
func File(f fsys.File) kit.File { return kitFile{f} }

type kitFile struct{ fsys.File }

func (f kitFile) Stat(ctx context.Context) (kit.Info, error) {
	info, err := f.File.Stat(ctx)
	return ToKit(info), err
}

// ToKit is info as the kit has it.
func ToKit(i fsys.Info) kit.Info {
	return kit.Info{Name: i.Name, Size: i.Size, Mode: i.Mode, ModTime: i.ModTime, UID: i.UID, GID: i.GID, User: i.User, Group: i.Group, Link: i.Link}
}

// FromKit is an info of the kit as the file access has it.
func FromKit(i kit.Info) fsys.Info {
	return fsys.Info{Name: i.Name, Size: i.Size, Mode: i.Mode, ModTime: i.ModTime, UID: i.UID, GID: i.GID, User: i.User, Group: i.Group, Link: i.Link}
}

// Named returns the entry that an error of the kit is about, if it names one.
func Named(err error) (name string, ok bool) {
	quoted, bad := strconv.QuotedPrefix(err.Error())
	if bad != nil {
		return "", false
	}
	name, bad = strconv.Unquote(quoted)
	return name, bad == nil
}

// Translate turns an error of the kit into the one of a call op about the path at. An error of the file access stays
// as it is.
func Translate(op fsys.Op, at string, err error) error {
	var done *fsys.Error
	if errors.As(err, &done) {
		return done
	}
	cause := err
	if _, ok := Named(err); ok && errors.Unwrap(err) != nil {
		cause = errors.Unwrap(err)
	}
	out := &fsys.Error{Op: op, Path: at, Err: cause}
	switch {
	case errors.Is(cause, kit.ErrTooLarge):
		out.Kind, out.Err = fsys.ErrUnsupported, ErrTooLarge
	case errors.Is(cause, ErrUnsafe), errors.Is(cause, ErrEncrypted):
		out.Kind = fsys.ErrUnsupported
	case cause == errors.ErrUnsupported:
		out.Kind, out.Err = fsys.ErrUnsupported, nil
	case errors.Is(cause, errors.ErrUnsupported):
		out.Kind, out.Err = fsys.ErrUnsupported, fmt.Errorf("%w%s", fsys.ErrUnsupported, strings.TrimPrefix(cause.Error(), errors.ErrUnsupported.Error()))
	case errors.Is(cause, fs.ErrNotExist):
		out.Kind, out.Err = fsys.ErrNotExist, nil
	case errors.Is(cause, fs.ErrInvalid):
		out.Kind, out.Err = fsys.ErrInvalid, nil
	case errors.Is(cause, kit.ErrChanged):
		out.Kind, out.Err = fsys.ErrChanged, nil
	}
	return out
}
