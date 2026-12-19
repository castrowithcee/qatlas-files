package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// catalog is the directory of one state of an archive. Only the targets of links change once it is there.
type catalog struct {
	path    string
	archive fsys.Info
	format  format
	root    *node
	entries int

	links sync.Mutex
	// zips guards via, which the entries of a zip archive read through.
	zips sync.Mutex
	via  *switchable
}

type format uint8

const (
	none format = iota
	zipped
	plainTar
	gzipTar
	zstdTar
)

var endings = []struct {
	ending string
	format format
}{
	{".zip", zipped}, {".tar", plainTar}, {".tar.gz", gzipTar}, {".tgz", gzipTar}, {".tar.zst", zstdTar}, {".tzst", zstdTar},
}

// load reads the directory of the archive that file has open, or returns errNone.
func load(ctx context.Context, name string, file fsys.File, info fsys.Info) (*catalog, error) {
	cat := &catalog{path: name, archive: info}
	src := newSource(ctx, file, info.Size)
	var err error
	if cat.format, err = detect(src); err != nil {
		return nil, src.fail(fsys.OpList, name, err)
	}
	if cat.format == none {
		return nil, errNone
	}
	b := newBuilder(info)
	if cat.format == zipped {
		cat.via, err = readZip(src, b)
	} else {
		src.reports = true
		err = readTar(newTarStream(cat, src), b)
	}
	if err != nil {
		return nil, src.fail(fsys.OpList, name, err)
	}
	cat.root = b.finish()
	cat.entries = b.entries
	return cat, nil
}

const blockSize = 512

// detect tells the format by the content. Only where that says nothing, as for an empty or damaged archive, the ending
// of the name counts.
func detect(src *source) (format, error) {
	head, err := start(src)
	if err != nil {
		return none, err
	}
	info, err := src.file.Stat(src.ctx)
	if err != nil {
		return none, err
	}
	found, named := recognize(head), byEnding(info.Name)
	switch found {
	case none:
		return named, nil
	case zipped, plainTar:
		return found, nil
	}
	_, _ = src.Seek(0, io.SeekStart)
	if r, err := unpack(found, src); err == nil {
		if head, err = start(r); err == nil && isTar(head) {
			return found, nil
		}
	}
	if src.err != nil {
		return none, src.err
	}
	if named == none || named == zipped {
		return none, nil
	}
	return found, nil
}

// recognize looks at the first block of a file. A packed one still has to turn out to be a tar archive.
func recognize(head []byte) format {
	switch {
	case bytes.HasPrefix(head, []byte("PK\x03\x04")), bytes.HasPrefix(head, []byte("PK\x05\x06")):
		return zipped
	case isTar(head):
		return plainTar
	case bytes.HasPrefix(head, []byte("\x1f\x8b")):
		return gzipTar
	case isZstd(head):
		return zstdTar
	}
	return none
}

func byEnding(name string) format {
	for _, e := range endings {
		if strings.HasSuffix(strings.ToLower(name), e.ending) {
			return e.format
		}
	}
	return none
}

// start reads the first block or what there is of it.
func start(r io.Reader) ([]byte, error) {
	head := make([]byte, blockSize)
	n, err := io.ReadFull(r, head)
	if err == io.EOF || err == io.ErrUnexpectedEOF {
		err = nil
	}
	return head[:n], err
}

// isTar checks the sum in the header, which every kind of tar has.
func isTar(head []byte) bool {
	if len(head) < blockSize {
		return false
	}
	want, err := strconv.ParseInt(strings.Trim(string(head[148:156]), " \x00"), 8, 32)
	if err != nil {
		return false
	}
	var unsigned, signed int64
	for i, c := range head {
		if i >= 148 && i < 156 {
			c = ' '
		}
		unsigned += int64(c)
		signed += int64(int8(c))
	}
	return want == unsigned || want == signed
}

// isZstd also takes a frame to skip, which some programs put first.
func isZstd(head []byte) bool {
	if len(head) < 4 {
		return false
	}
	magic := binary.LittleEndian.Uint32(head)
	return magic == 0xFD2FB528 || magic&0xFFFFFFF0 == 0x184D2A50
}

// maxWindow is what the program zstd takes without being asked for more.
const maxWindow = 128 << 20

func unpack(f format, src io.Reader) (io.Reader, error) {
	switch f {
	case gzipTar:
		return gzip.NewReader(src)
	case zstdTar:
		// One at a time means without goroutines, so a reader needs no Close.
		return zstd.NewReader(src, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(maxWindow))
	}
	return src, nil
}

// tarStream reads the entries of a tar archive in order.
type tarStream struct {
	cat *catalog
	src *source
	// in is the archive unpacked.
	in   io.Reader
	tar  *tar.Reader
	next int
}

// newTarStream starts at the beginning of the packed file. What is wrong with that comes up at the first header.
func newTarStream(cat *catalog, src *source) *tarStream {
	_, _ = src.Seek(0, io.SeekStart)
	t := &tarStream{cat: cat, src: src}
	in, err := unpack(cat.format, src)
	if err != nil {
		in = failing{err}
	}
	if cat.format != plainTar {
		in = checked{src, in}
	}
	t.in, t.tar = in, tar.NewReader(in)
	return t
}

type failing struct{ err error }

func (f failing) Read([]byte) (int, error) { return 0, f.err }

// checked looks at the context before every step.
type checked struct {
	src *source
	in  io.Reader
}

func (c checked) Read(p []byte) (int, error) {
	if err := c.src.check(); err != nil {
		return 0, err
	}
	return c.in.Read(p)
}

func (t *tarStream) header() (*tar.Header, error) {
	if err := t.src.check(); err != nil {
		return nil, err
	}
	h, err := t.tar.Next()
	if h != nil && errors.Is(err, tar.ErrInsecurePath) {
		err = nil
	}
	if err == nil {
		t.next++
	}
	return h, err
}

func readTar(t *tarStream, b *builder) error {
	for {
		h, err := t.header()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Typeflag == tar.TypeXGlobalHeader || h.Typeflag == 'V' { // the name of a volume
			if err := b.take(""); err != nil {
				return err
			}
			continue
		}
		n := &node{info: tarInfo(h), index: t.next - 1, data: -1}
		if t.cat.format == plainTar && !sparse(h) {
			n.data = t.src.pos
		}
		if h.Typeflag == tar.TypeLink {
			n = hardLink(b, h, n)
		}
		if err := b.add(strings.Clone(h.Name), n); err != nil {
			return err
		}
	}
	// The rest holds the checksum of the packed data.
	_, err := io.Copy(io.Discard, t.in)
	if errors.Is(err, gzip.ErrHeader) || errors.Is(err, zstd.ErrMagicMismatch) {
		return nil // something else after the archive, which the programs ignore as well
	}
	return err
}

// hardLink is the entry that h names again, or n as an unsafe one when that is missing.
func hardLink(b *builder, h *tar.Header, n *node) *node {
	to := b.lookup(h.Linkname)
	if to == nil || to.info.Mode.IsDir() {
		n.info.Mode |= fs.ModeIrregular
		n.unsafe = true
		return n
	}
	same := *to
	return &same
}

func sparse(h *tar.Header) bool {
	if h.Typeflag == tar.TypeGNUSparse {
		return true
	}
	for key := range h.PAXRecords {
		if strings.HasPrefix(key, "GNU.sparse.") {
			return true
		}
	}
	return false
}

func tarInfo(h *tar.Header) fsys.Info {
	info := fsys.Info{
		Size: h.Size, Mode: fs.FileMode(h.Mode).Perm(), ModTime: h.ModTime, UID: h.Uid, GID: h.Gid,
		User: strings.Clone(h.Uname), Group: strings.Clone(h.Gname),
	}
	if h.Mode&0o4000 != 0 {
		info.Mode |= fs.ModeSetuid
	}
	if h.Mode&0o2000 != 0 {
		info.Mode |= fs.ModeSetgid
	}
	if h.Mode&0o1000 != 0 {
		info.Mode |= fs.ModeSticky
	}
	switch h.Typeflag {
	case tar.TypeDir:
		info.Mode |= fs.ModeDir
	case tar.TypeSymlink:
		info.Mode |= fs.ModeSymlink
		info.Link = strings.Clone(h.Linkname)
	case tar.TypeChar:
		info.Mode |= fs.ModeDevice | fs.ModeCharDevice
	case tar.TypeBlock:
		info.Mode |= fs.ModeDevice
	case tar.TypeFifo:
		info.Mode |= fs.ModeNamedPipe
	}
	return info
}

// maxZipDirectory limits the part of a zip file that names its entries.
const maxZipDirectory = 64 << 20

// switchable is what a zip.Reader reads from, so that its entries can be read through another open file later.
type switchable struct {
	src *source
	// left is how much may still be read while the directory is.
	left int
}

func (s *switchable) ReadAt(p []byte, off int64) (int, error) {
	if s.left -= len(p); s.left < 0 {
		return 0, ErrTooLarge
	}
	n, err := s.src.ReadAt(p, off)
	// archive/zip reserves memory for as many entries as this record claims.
	const recordLen, count = 56, 32
	if n == recordLen && bytes.HasPrefix(p, []byte("PK\x06\x06")) && binary.LittleEndian.Uint64(p[count:]) > maxEntries {
		return 0, ErrTooLarge
	}
	return n, err
}

func readZip(src *source, b *builder) (*switchable, error) {
	via := &switchable{src: src, left: maxZipDirectory}
	r, err := zip.NewReader(via, src.size)
	if err != nil && (r == nil || !errors.Is(err, zip.ErrInsecurePath)) {
		return nil, err
	}
	for i, f := range r.File {
		n := &node{info: zipInfo(f, b.archive), zip: f, index: i}
		if f.UncompressedSize64 > math.MaxInt64 || f.CompressedSize64 > math.MaxInt64 {
			return nil, errors.New("impossible size")
		}
		if err := b.add(f.Name, n); err != nil {
			return nil, err
		}
	}
	via.src = nil
	return via, nil
}

// zipInfo takes the owner from the archive, since a zip file names none.
func zipInfo(f *zip.File, archive fsys.Info) fsys.Info {
	info := archive
	info.Name, info.Size, info.Mode, info.ModTime = "", int64(f.UncompressedSize64), f.Mode(), f.Modified
	info.Disk = fsys.Disk{}
	folder := strings.HasSuffix(f.Name, "/")
	if folder {
		info.Mode = info.Mode&^fs.ModeType | fs.ModeDir
	}
	if f.ExternalAttrs == 0 {
		info.Mode |= 0o644
		if folder {
			info.Mode |= 0o755
		}
	}
	return info
}
