package viewer

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/picture"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	// headMost is the most read of a file to find the size of a picture, as large metadata may come before it.
	headMost = 1 << 20
	// remoteAuto is the largest picture a preview fetches from another host by itself. It is over in a moment on an
	// ordinary connection and holds icons and most pictures of web pages.
	remoteAuto = 1 << 20
)

// keep takes over what the start of the file says.
func (t *Tab) keep(p *shot) {
	if t.picture != nil {
		t.picture.Drop()
	}
	if p != nil {
		p.ctx, p.gate = t.ctx, t.gate
	}
	t.picture = p
}

// finish ends the operation of an answered request, with the picture where that comes with it. So a file that needs more
// rights asks once.
func (t *Tab) finish() {
	// The answer may have led to another request.
	if t.loading != nil || t.over == nil {
		return
	}
	over := t.over
	t.over = nil
	if t.pictured() && t.shell.Active() == tui.Tab(t) {
		t.picture.load(t.one, t.shell, over)
		return
	}
	over()
}

// see follows a new part of the file, which may tell that the file has changed.
func (t *Tab) see(ex *excerpt.Excerpt) {
	if ex.Start == 0 && (t.picture == nil || !t.picture.is(ex.Info)) {
		t.keep(facts(t.files, t.at.Path, ex))
	}
}

// forget makes the next part of the file tell about the picture again.
func (t *Tab) forget() {
	if t.picture != nil {
		t.picture.Drop()
		t.picture.modified = time.Time{}
	}
}

// pictured reports whether the picture shows in place of the content.
func (t *Tab) pictured() bool {
	return t.picture != nil && !t.bytes && t.picture.drawable(t.shell)
}

// idle reports whether id has nothing to act on: no content, or a picture over it, which only the search leaves.
func (t *Tab) idle(id kit.ActionID) bool {
	return t.page.ex == nil || t.pictured() && id != kit.ActionSearch
}

// leavePicture turns to the bytes, where a place in them is asked for.
func (t *Tab) leavePicture() {
	if t.picture != nil {
		t.bytes = true
	}
}

// toggleHex changes between text and bytes, and for a picture that can show between it and its bytes.
func (t *Tab) toggleHex() tea.Cmd {
	switch {
	case t.pictured():
		t.bytes = true
		t.page.hex = true
	case t.bytes && t.picture != nil && t.picture.drawable(t.shell):
		t.bytes = false
		one, over := fsys.AsOne(t.ctx)
		t.picture.load(one, t.shell, over)
	default:
		t.page.toggle(&t.page.hex)
	}
	return t.fill()
}

// shot is the picture of one file on one surface: what its start says and, while it is drawn, the image.
type shot struct {
	files    fsys.FS
	name     string
	size     int64
	modified time.Time
	info     picture.Info
	// held is not loaded by itself, and stopped was ended by the person.
	held, stopped bool

	// ctx bounds the loading, and gate lets one image of the surface decode at a time.
	ctx  context.Context
	gate chan struct{}

	img     image.Image
	err     error
	loading context.CancelFunc
	// gen counts up so that a late result is dropped.
	gen int
}

// facts is what the start of a file says, nil where it is no picture.
func facts(files fsys.FS, name string, ex *excerpt.Excerpt) *shot {
	if ex.Start != 0 {
		return nil
	}
	info, err := picture.Peek(ex.Data)
	if errors.Is(err, picture.ErrNotImage) {
		return nil
	}
	p := &shot{files: files, name: name, size: ex.Info.Size, modified: ex.Info.ModTime, info: info}
	switch {
	case p.size > picture.MaxBytes:
		p.err = picture.ErrTooLarge
	case errors.Is(err, picture.ErrDamaged) && int64(len(ex.Data)) < p.size:
		// The start ends before the size of the image.
	default:
		p.err = err
	}
	return p
}

// identify is facts, with more of the file where its start ends before the size of the image.
func identify(ctx context.Context, files fsys.FS, name string, ex *excerpt.Excerpt) *shot {
	p := facts(files, name, ex)
	if p == nil || p.info.Width > 0 || len(ex.Data) >= headMost || int64(len(ex.Data)) >= ex.Info.Size {
		return p
	}
	more, err := excerpt.Source{Files: files, Path: name}.Head(ctx, headMost)
	if err != nil {
		return p
	}
	return facts(files, name, more)
}

// is reports whether the file is still the one of p.
func (p *shot) is(info fsys.Info) bool { return p.size == info.Size && p.modified.Equal(info.ModTime) }

// Drop implements tui.Pictured: it ends the loading and lets go of the image.
func (p *shot) Drop() {
	if p.loading != nil {
		p.loading()
		p.loading = nil
	}
	p.gen++
	p.img = nil
}

// stop ends the loading for good.
func (p *shot) stop() {
	p.Drop()
	p.stopped = true
}

// drawable reports whether the picture itself can show.
func (p *shot) drawable(s *tui.Shell) bool {
	return s != nil && s.ShowsPictures() && p.err == nil && !p.held && !p.stopped
}

func (p *shot) caption() string {
	if p.info.Width == 0 {
		return string(p.info.Format)
	}
	return fmt.Sprintf("%s, %d x %d", p.info.Format, p.info.Width, p.info.Height)
}

// draw returns the picture with its caption in height lines and reports true, or where it cannot show, the lines to
// put above what shows instead.
func (p *shot) draw(s *tui.Shell, styles kit.Styles, text kit.Translator, hosts tui.Hosts, width, height int) ([]string, bool) {
	caption := styles.Render(kit.StyleHint, styles.Truncate(p.caption(), width))
	hint := func(say string) []string {
		lines := fileinfo.Wrap(say, width)
		for i := range lines {
			lines[i] = styles.Render(kit.StyleHint, lines[i])
		}
		return lines
	}
	if !p.drawable(s) || height < 2 {
		lines := []string{caption}
		switch {
		case errors.Is(p.err, picture.ErrTooLarge):
			lines = append(lines, hint(text.Lookup(textPictureLarge))...)
		case errors.Is(p.err, fsys.ErrUnasked), errors.Is(p.err, fsys.ErrPermission):
			lines = append(lines, hint(text.Lookup(textPictureAgain))...)
		case errors.Is(p.err, picture.ErrDamaged), errors.Is(p.err, picture.ErrNotImage):
			lines = append(lines, hint(text.Lookup(textPictureBroken))...)
		case p.err != nil:
			lines = append(lines, hint(fileinfo.Reason(text, hosts, p.err))...)
		case s == nil || !s.ShowsPictures():
		case p.stopped:
			lines = append(lines, hint(text.Lookup(textStopped))...)
		case p.held:
			lines = append(lines, hint(text.Lookup(textPictureOpen))...)
		}
		return lines[:min(len(lines), max(height, 0))], false
	}
	if p.img == nil {
		// Nobody has asked for a picture that only comes back to the screen.
		p.load(fsys.Quiet(p.ctx), s, func() {})
	}
	area := s.Picture(p, p.img, width, height-1)
	lines := strings.Split(area, "\n")
	if p.img == nil {
		lines = make([]string, height-1)
		lines[0] = hint(text.Lookup(textLoading))[0]
	}
	return append(lines, caption), true
}

// load reads and decodes the file off the event loop, and calls over once it is done with it.
func (p *shot) load(ctx context.Context, s *tui.Shell, over func()) {
	if p.img != nil || p.loading != nil {
		over()
		return
	}
	ctx, stop := context.WithCancel(ctx)
	p.loading = stop
	p.gen++
	gen, files, name, gate := p.gen, p.files, p.name, p.gate
	var img image.Image
	var info picture.Info
	var err error
	s.Later(s.Background(func() {
		defer over()
		img, info, err = decode(ctx, gate, files, name)
	}, func() tea.Cmd {
		if gen != p.gen {
			return nil
		}
		stop()
		p.loading, p.img, p.err = nil, img, err
		if info.Width > 0 {
			p.info = info
		}
		return nil
	}))
}

func decode(ctx context.Context, gate chan struct{}, files fsys.FS, name string) (image.Image, picture.Info, error) {
	select {
	case gate <- struct{}{}:
	case <-ctx.Done():
		return nil, picture.Info{}, ctx.Err()
	}
	defer func() { <-gate }()
	f, err := files.Open(ctx, name)
	if err != nil {
		return nil, picture.Info{}, err
	}
	defer func() { _ = f.Close() }()
	return picture.Decode(ctx, io.NewSectionReader(fsys.ReaderAt(ctx, f), 0, math.MaxInt64))
}
