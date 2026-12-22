package tui

import (
	"image"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Pictured holds a picture a tab draws. Drop releases it once a drawing goes without it.
type Pictured interface{ Drop() }

// pictures is the one area of the screen for a picture. Only the active tab is drawn, so one is enough.
type pictures struct {
	area *kit.ImageView
	// holder drew at the last drawing, and now draws at this one.
	holder, now Pictured
	filled      bool
	// later are the commands a drawing asks for.
	later []tea.Cmd
}

// ShowsPictures reports whether the terminal draws pictures and the person wants them.
func (s *Shell) ShowsPictures() bool { return s.pics.area.Available() }

// Picture is the area of width by height cells for img, which may be nil while it loads. Only a Draw calls it, and
// each drawing that does keeps holder.
func (s *Shell) Picture(holder Pictured, img image.Image, width, height int) string {
	s.pics.now, s.pics.filled = holder, img != nil
	s.pics.area.Set(img)
	text, cmd := s.pics.area.View(width, height)
	s.Later(cmd)
	return text
}

// Later runs cmd after the drawing that asked for it.
func (s *Shell) Later(cmd tea.Cmd) {
	if cmd != nil {
		s.pics.later = append(s.pics.later, cmd)
	}
}

// begin starts a drawing, and the function it returns ends it: what was not drawn is released.
func (p *pictures) begin() func() {
	p.now, p.filled = nil, false
	return func() {
		if p.holder != nil && p.holder != p.now {
			p.holder.Drop()
		}
		p.holder = p.now
		if !p.filled {
			p.area.Set(nil)
		}
	}
}

// take returns what the drawings have asked for.
func (p *pictures) take() tea.Cmd {
	cmds := p.later
	p.later = nil
	return tea.Batch(cmds...)
}
