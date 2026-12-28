package viewer

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	// previewSize and previewEntries are the most a preview reads of a file and of a folder.
	previewSize    = 64 << 10
	previewEntries = 1000
	// previewPause is how long a preview waits after one that had not come yet, so that going through a list on a
	// slow host does not ask for everything on the way.
	previewPause = 150 * time.Millisecond
)

// Preview shows the start of one entry beside a list. The zero value is empty.
type Preview struct {
	shown   subject
	asked   int
	stop    context.CancelFunc
	content content
	gate    chan struct{}
}

// subject tells what a preview shows; a changed entry is another one.
type subject struct {
	host, path string
	size       int64
	modified   time.Time
	match      excerpt.Span
}

// content is what was read: a part of a file, or the entries of a folder.
type content struct {
	page    pager
	folder  bool
	entries []fsys.Info
	// more says that the folder holds more than entries.
	more bool
	err  error
	// picture is set where the file is one.
	picture *shot
}

// Previewed is the answer to Preview.Show, which Take reads.
type Previewed struct {
	asked   int
	content content
}

// Clear drops what shows and ends what still loads. It reports whether something did.
func (p *Preview) Clear() bool {
	loading := p.stop != nil
	if loading {
		p.stop()
	}
	if pic := p.content.picture; pic != nil {
		loading = loading || pic.loading != nil
		pic.Drop()
	}
	p.stop, p.shown, p.content = nil, subject{}, content{}
	return loading
}

// Show returns the command that reads the entry info at the place loc, or nil where it shows already. Its message is
// a Previewed. What is neither a file nor a folder is never opened.
func (p *Preview) Show(files fsys.FS, loc fsys.Location, info fsys.Info) tea.Cmd {
	return p.ShowMatch(files, loc, info, excerpt.Span{})
}

// ShowMatch is Show for the part of a file around m.
func (p *Preview) ShowMatch(files fsys.FS, loc fsys.Location, info fsys.Info, m excerpt.Span) tea.Cmd {
	now := subject{loc.Host, loc.Path, info.Size, info.ModTime, m}
	if now == p.shown {
		return nil
	}
	hurry := p.Clear()
	p.shown = now
	if kind := info.Mode.Type(); kind&^(fs.ModeDir|fs.ModeSymlink) != 0 {
		return nil
	}
	ctx, stop := context.WithCancel(fsys.Quiet(context.Background()))
	p.stop = stop
	p.asked++
	asked := p.asked
	return func() tea.Msg {
		if hurry {
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(previewPause):
			}
		}
		out := peek(ctx, files, loc.Path, info.Mode, m)
		if pic := out.picture; pic != nil {
			pic.held = loc.Host != "" && pic.size > remoteAuto
		}
		return Previewed{asked, out}
	}
}

// Take shows what a command of Show brought, unless another entry has been asked for since.
func (p *Preview) Take(msg Previewed) {
	if msg.asked == p.asked && p.stop != nil {
		p.stop()
		p.stop, p.content = nil, msg.content
		if pic := p.content.picture; pic != nil {
			if p.gate == nil {
				p.gate = make(chan struct{}, 1)
			}
			pic.ctx, pic.gate = fsys.Quiet(context.Background()), p.gate
		}
	}
}

// peek reads the start of what name leads to, or the part around m.
func peek(ctx context.Context, files fsys.FS, name string, mode fs.FileMode, m excerpt.Span) content {
	if mode.Type() == fs.ModeSymlink {
		info, err := files.Stat(ctx, name)
		if err != nil {
			return content{err: err}
		}
		mode = info.Mode
	}
	switch {
	case mode.IsDir():
		return peekFolder(ctx, files, name)
	case !mode.IsRegular():
		return content{}
	}
	source := excerpt.Source{Files: files, Path: name}
	read := func() (*excerpt.Excerpt, error) { return source.Head(ctx, previewSize) }
	if m.Start > 0 {
		read = func() (*excerpt.Excerpt, error) { return source.Around(ctx, m.Start) }
	}
	ex, err := read()
	if err != nil {
		return content{err: err}
	}
	page := pager{ex: ex, hex: excerpt.Binary(ex.Data)}
	if !page.hex {
		page.colors = colors.Highlight(name, string(ex.Data))
	}
	if page.holds(m.Start) && m != (excerpt.Span{}) {
		page.toMatch(m)
	}
	return content{page: page, picture: identify(ctx, files, name, ex)}
}

// peekFolder reads some entries and puts folders first, as the list does. A folder with more than previewEntries is
// not read to its end.
func peekFolder(ctx context.Context, files fsys.FS, name string) content {
	listing, err := files.List(ctx, name)
	if err != nil {
		return content{err: err}
	}
	defer func() { _ = listing.Close() }()
	out := content{folder: true}
	for len(out.entries) <= previewEntries {
		part, err := listing.Next(ctx)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return content{err: err}
		}
		out.entries = append(out.entries, part...)
	}
	if out.more = len(out.entries) > previewEntries; out.more {
		out.entries = out.entries[:previewEntries]
	}
	slices.SortFunc(out.entries, func(a, b fsys.Info) int {
		if a.Mode.IsDir() != b.Mode.IsDir() {
			if a.Mode.IsDir() {
				return -1
			}
			return 1
		}
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Name, b.Name))
	})
	return out
}

// Draw returns at most height lines of at most width cells. shell may be nil, which shows no pictures.
func (p *Preview) Draw(shell *tui.Shell, styles kit.Styles, text kit.Translator, hosts tui.Hosts, width, height int) []string {
	if width < 1 || height < 1 {
		return nil
	}
	c := &p.content
	hint := func(say string) []string {
		lines := fileinfo.Wrap(say, width)
		for i := range lines {
			lines[i] = styles.Render(kit.StyleHint, lines[i])
		}
		return lines[:min(len(lines), height)]
	}
	switch {
	case p.stop != nil:
		return hint(text.Lookup(textLoading))
	case c.err != nil:
		return hint(fileinfo.Reason(text, hosts, c.err))
	case c.folder:
		count := text.Lookup(textEntries, len(c.entries))
		if c.more {
			count = text.Lookup(textMoreEntries, len(c.entries))
		}
		lines := hint(count)
		for _, e := range c.entries[:min(len(c.entries), height-len(lines))] {
			name := e.Name
			if e.Mode.IsDir() {
				name += "/"
			}
			lines = append(lines, styles.Truncate(kit.Escape(name), width))
		}
		return lines
	case c.page.ex == nil:
		return nil
	case c.page.ex.Info.Size == 0:
		return hint(text.Lookup(textEmpty))
	}
	var above []string
	if c.picture != nil {
		lines, full := c.picture.draw(shell, styles, text, hosts, width, height)
		if full || len(lines) >= height {
			return lines
		}
		above = lines
	}
	c.page.resize(width, height-len(above))
	return append(above, c.page.draw(styles)...)
}
