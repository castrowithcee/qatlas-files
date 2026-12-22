package folder_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// The library cannot write WebP, so this is an image of one pixel.
const tinyWebP = "UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA=="

func encoded(t *testing.T, format string, width, height int) string {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, width, height), color.Palette{color.Black, color.White})
	var b bytes.Buffer
	switch format {
	case "png":
		must(t, png.Encode(&b, img))
	case "jpeg":
		must(t, jpeg.Encode(&b, img, nil))
	case "gif":
		must(t, gif.Encode(&b, img, nil))
	default:
		data, err := base64.StdEncoding.DecodeString(tinyWebP)
		must(t, err)
		b.Write(data)
	}
	return b.String()
}

// turnedJPEG is a JPEG that says to be shown turned by a quarter.
func turnedJPEG(t *testing.T, width, height int) string {
	data := encoded(t, "jpeg", width, height)
	exif := "Exif\x00\x00II*\x00\x08\x00\x00\x00\x01\x00\x12\x01\x03\x00\x01\x00\x00\x00\x06\x00\x00\x00\x00\x00\x00\x00"
	size := binary.BigEndian.AppendUint16(nil, uint16(len(exif)+2))
	return data[:2] + "\xff\xe1" + string(size) + exif + data[2:]
}

// hugePNG claims a size no one may decode.
func hugePNG() string {
	head := []byte("IHDR")
	head = binary.BigEndian.AppendUint32(head, 100_000)
	head = binary.BigEndian.AppendUint32(head, 100_000)
	head = append(head, 8, 2, 0, 0, 0)
	out := append([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0d"), head...)
	return string(binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(head)))
}

func pictures(t *testing.T, name, content string) *memfs.FS {
	t.Helper()
	f := memfs.New()
	must(t, f.Mkdir(t.Context(), "/pics", 0o755))
	must(t, f.Create(t.Context(), "/pics/"+name, 0o644, strings.NewReader(content)))
	return f
}

// opens counts how often the file at path is opened.
func opens(f *memfs.FS, path string) *atomic.Int32 {
	var n atomic.Int32
	f.Before = func(_ context.Context, op fsys.Op, p string) error {
		if op == fsys.OpOpen && p == path {
			n.Add(1)
		}
		return nil
	}
	return &n
}

func kitty(s screen) { s.Send(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty}) }

var pics = tui.Target{Path: "/pics"}

func TestPicturePreviewAndView(t *testing.T) {
	for name, content := range map[string]string{
		"a.png": encoded(t, "png", 200, 100), "a.jpg": encoded(t, "jpeg", 200, 100), "a.gif": encoded(t, "gif", 200, 100),
		"a.webp": encoded(t, "webp", 1, 1), "wrong.txt": encoded(t, "png", 200, 100),
	} {
		s := start(t, hosts{"": pictures(t, name, content)}, 120, 24, pics)
		kitty(s)
		if len(s.Photos()) != 1 {
			t.Errorf("%s: the preview shows %d pictures:\n%s", name, len(s.Photos()), s.Text())
		}
		s.Press("W")
		if len(s.Photos()) != 1 {
			t.Errorf("%s: the view shows %d pictures:\n%s", name, len(s.Photos()), s.Text())
		}
		s.Press("H")
		if len(s.Photos()) != 0 {
			t.Errorf("%s: a picture stays over the bytes", name)
		}
		s.Has("00000000 ")
		s.Press("H")
		if len(s.Photos()) != 1 {
			t.Errorf("%s: the picture does not come back:\n%s", name, s.Text())
		}
	}
}

func TestPictureLeavesWithItsTab(t *testing.T) {
	s := start(t, hosts{"": pictures(t, "a.png", encoded(t, "png", 200, 100))}, 80, 24, tui.Target{Kind: "viewer", Path: "/pics/a.png"})
	kitty(s)
	if len(s.Photos()) != 1 {
		t.Fatalf("no picture:\n%s", s.Text())
	}
	s.ClickArea("Settings")
	if len(s.Photos()) != 0 {
		t.Error("the picture stays over the page")
	}
}

// TestPictureAsksOnce looks at what a way with more rights asks by: one operation for the file with its picture, and
// nothing for a picture that comes back to the screen.
func TestPictureAsksOnce(t *testing.T) {
	f := pictures(t, "a.png", encoded(t, "png", 200, 100))
	var calls []*fsys.Operation
	f.Before = func(ctx context.Context, op fsys.Op, path string) error {
		if op != fsys.OpOpen || path != "/pics/a.png" {
			return nil
		}
		if fsys.IsQuiet(ctx) {
			return &fsys.Error{Op: op, Path: path, Kind: fsys.ErrPermission}
		}
		calls = append(calls, fsys.OperationOf(ctx))
		return nil
	}
	s := start(t, hosts{"": f}, 80, 24, pics)
	kitty(s)
	once := func(after string, reads int) {
		t.Helper()
		if len(calls) != reads || calls[0] == nil || calls[0] != calls[reads-1] || len(s.Photos()) != 1 {
			t.Errorf("%s: %d reads, %d pictures:\n%s", after, len(calls), len(s.Photos()), s.Text())
		}
		calls = nil
	}
	s.Press("W")
	once("opening", 2)
	s.ClickArea("Settings")
	s.ClickArea("Files")
	if len(calls) != 0 || len(s.Photos()) != 0 {
		t.Errorf("coming back asks %d times", len(calls))
	}
	s.Has("Reload the file")
	s.Press("R")
	once("reloading", 2)
	s.Press("H", "H")
	once("back from the bytes", 1)
}

func TestPictureCaption(t *testing.T) {
	for name, want := range map[string]struct {
		content, caption string
		shows            int
	}{
		"turned.jpg": {turnedJPEG(t, 200, 100), "JPEG, 100 x 200", 1},
		"huge.png":   {hugePNG(), "This picture is too large to show.", 0},
		"big.png":    {encoded(t, "png", 200, 100) + strings.Repeat("\x00", 32<<20), "This picture is too large to show.", 0},
		"broken.png": {encoded(t, "png", 200, 100)[:60], "This picture cannot be shown.", 0},
	} {
		s := start(t, hosts{"": pictures(t, name, want.content)}, 120, 24, pics)
		kitty(s)
		s.Has(want.caption)
		s.Press("W")
		s.Has(want.caption)
		if len(s.Photos()) != want.shows {
			t.Errorf("%s: %d pictures:\n%s", name, len(s.Photos()), s.Text())
		}
	}
}

func TestPictureWithoutPictures(t *testing.T) {
	off := tuitest.Store(t, t.TempDir())
	no := false
	must(t, off.Appearance.Update(func(a *store.Appearance) error { a.Pictures = &no; return nil }))
	for name, files := range map[string]*store.Store{"terminal": tuitest.Store(t, t.TempDir()), "settings": off} {
		f := pictures(t, "a.png", encoded(t, "png", 200, 100))
		n := opens(f, "/pics/a.png")
		s := startIn(t, hosts{"": f}, files, 120, 24, pics)
		if name == "settings" {
			kitty(s)
		}
		s.Has("PNG, 200 x 100", "00000000")
		if len(s.Photos()) != 0 || n.Load() != 1 {
			t.Errorf("%s: %d pictures after %d reads", name, len(s.Photos()), n.Load())
		}
		s.Press("W")
		s.Has("PNG, 200 x 100", "00000000")
	}
}

func TestPictureOnAnotherHost(t *testing.T) {
	large := encoded(t, "png", 200, 100) + strings.Repeat("\x00", 2<<20)
	f := pictures(t, "a.png", large)
	s := start(t, hosts{"web": f}, 120, 24, tui.Target{Host: "web", Path: "/pics"})
	kitty(s)
	s.Has("PNG, 200 x 100", "Open the file")
	if len(s.Photos()) != 0 {
		t.Error("a large picture loads by itself")
	}
	s.Press("W")
	if len(s.Photos()) != 1 {
		t.Errorf("the view does not load it:\n%s", s.Text())
	}
}

func TestPictureInAnArchive(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	in, err := w.Create("a.png")
	must(t, err)
	_, err = in.Write([]byte(encoded(t, "png", 200, 100)))
	must(t, err)
	must(t, w.Close())
	s := start(t, hosts{"": pictures(t, "p.zip", b.String())}, 80, 24, tui.Target{Kind: "viewer", Path: "/pics/p.zip/a.png"})
	kitty(s)
	if len(s.Photos()) != 1 {
		t.Errorf("no picture out of the archive:\n%s", s.Text())
	}
}

// decoding takes messages until the picture is being read to be decoded.
func decoding(t *testing.T, s screen, started <-chan struct{}) {
	t.Helper()
	for end := time.Now().Add(testwait.Scaled(10 * time.Second)); ; s.Drain() {
		select {
		case <-started:
			return
		default:
		}
		if time.Now().After(end) {
			t.Fatalf("the picture never loads:\n%s", s.Text())
		}
	}
}

func cancelled(t *testing.T, ended <-chan error, after string) {
	t.Helper()
	select {
	case err := <-ended:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("%s ends with %v", after, err)
		}
	case <-time.After(testwait.Scaled(10 * time.Second)):
		t.Fatalf("%s does not end the loading", after)
	}
}

// TestPictureLoadEnds moves on, and stops, while a slow host still reads the picture.
func TestPictureLoadEnds(t *testing.T) {
	f := pictures(t, "a.png", encoded(t, "png", 200, 100))
	must(t, f.Create(t.Context(), "/pics/b.txt", 0o644, strings.NewReader("second")))
	var reads atomic.Int32
	started, ended := make(chan struct{}, 4), make(chan error, 4)
	f.Before = func(ctx context.Context, op fsys.Op, path string) error {
		// The first read looks at the start, the next one decodes.
		if op != fsys.OpOpen || path != "/pics/a.png" || reads.Add(1) == 1 {
			return nil
		}
		started <- struct{}{}
		<-ctx.Done()
		ended <- ctx.Err()
		return ctx.Err()
	}
	files := tuitest.Store(t, t.TempDir())
	s := screen{Screen: tuitest.NewAsync(t, tuitest.Plain, 120, 24, optionsFor(hosts{"": f}, files, pics))}
	s.Send(tea.ImageSupportMsg{Protocol: tea.ImageProtocolKitty})
	decoding(t, s, started)
	s.Has("Loading…")
	s.Press("down")
	cancelled(t, ended, "moving on")
	s.WaitFor("second")
	if len(s.Photos()) != 0 {
		t.Error("the picture of another entry shows")
	}
	reads.Store(0)
	s.Press("up")
	decoding(t, s, started)
	reads.Store(0)
	s.Press("W")
	cancelled(t, ended, "opening the file")
	decoding(t, s, started)
	s.Has("Loading…")
	s.Press("esc")
	cancelled(t, ended, "esc")
	s.Has("Stopped.", "00000000")
}
