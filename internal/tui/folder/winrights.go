package folder

import (
	"context"
	"maps"
	"path"
	"strconv"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// secure is what a pane knows of the rights of its entries on a host with Windows. It reads them only for the rows on
// the screen, and never while the person waits.
type secure struct {
	// have are the rights read by shown name, and asked the names whose answer is due or in.
	have  map[string]fileops.Described
	asked map[string]bool
	// names are the accounts by SID.
	names map[string]string
	// dirty says that entries went to the list before rights came for them.
	dirty bool
	// ctx is for all that is asked while the folder is as it was read last, and stop ends it.
	ctx  context.Context
	stop context.CancelFunc
}

func newSecure() *secure {
	s := &secure{have: map[string]fileops.Described{}, names: map[string]string{}}
	s.renew()
	return s
}

func (s *secure) renew() {
	s.asked = map[string]bool{}
	s.ctx, s.stop = context.WithCancel(context.Background())
}

// described is the answer to pane.askRights.
type described struct {
	pane  *pane
	read  int
	names []string
	out   []fileops.Described
	who   map[string]string
	err   error
}

// sees reports whether the pane shows the rights of Windows.
func (p *pane) sees() bool { return p.sec != nil && p.at.archive == "" }

// forget lets the rights be asked for again, as for a folder that is read once more. The ones known stay on show until
// the new ones come.
func (p *pane) forget() {
	if p.sec == nil {
		return
	}
	p.sec.stop()
	p.sec.renew()
}

// rightsCells gives e what Windows says of the entry info in place of the permissions and the owner.
func (p *pane) rightsCells(e *kit.FileEntry, info fsys.Info) {
	if !p.sees() || info.NameOnly {
		return
	}
	d := p.sec.of(info.Name)
	e.Rights, e.Owner = fileinfo.RightsCell(p.tab.shell.Text(), info, d), fileinfo.OwnerCell(d, p.sec.names)
}

func (s *secure) of(name string) *fileops.Described {
	if d, ok := s.have[nameShown.Replace(name)]; ok {
		return &d
	}
	return nil
}

// rightsLine is what the line under the list says of the permissions and owner of info, nothing where there are none.
func (p *pane) rightsLine(info fsys.Info) []string {
	switch {
	case fileinfo.HasRights(info):
		return []string{fileinfo.Rights(info.Mode) + " " + fileinfo.Owner(info) + ":" + fileinfo.Group(info)}
	case !p.sees():
		return nil
	}
	d := p.sec.of(info.Name)
	text := fileinfo.RightsCell(p.tab.shell.Text(), info, d)
	if owner := fileinfo.OwnerCell(d, p.sec.names); owner != "" {
		text += " " + owner
	}
	return []string{text}
}

// rightsFacts are the details of the marked entry on Windows.
func (p *pane) rightsFacts(info fsys.Info) []fileinfo.Fact {
	if !p.sees() || info.NameOnly {
		return nil
	}
	return fileinfo.Details(p.tab.shell.Text(), info, p.sec.of(info.Name), p.sec.names)
}

// shown are the names of the rows the list shows now.
func (p *pane) shown() []string {
	_, targets := p.browser.View(kit.Styles{}, stateWidth, max(p.height, 12))
	var out []string
	for _, t := range targets {
		if name, err := strconv.Unquote(t.Item); err == nil && t.Rect.Height == 1 && t.Rect.Y > 0 {
			out = append(out, name)
		}
	}
	return out
}

// seeRights asks for the rights of the rows on the screen that are not asked for yet.
func (t *Tab) seeRights() tea.Cmd {
	var cmds []tea.Cmd
	for _, p := range t.panes {
		if p.browser != nil && p.sees() {
			cmds = append(cmds, p.askRights())
		}
	}
	return tea.Batch(cmds...)
}

func (p *pane) askRights() tea.Cmd {
	var names []string
	for _, n := range p.shown() {
		if info, ok := p.infos[n]; ok && !info.NameOnly && !p.sec.asked[n] {
			p.sec.asked[n] = true
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return nil
	}
	ctx, files, dir, read := p.sec.ctx, p.files, p.at.dir, p.reads
	paths := make([]string, len(names))
	for i, n := range names {
		paths[i] = path.Join(dir, nameReal.Replace(n))
	}
	return p.run(func() tea.Msg {
		out, who, err := fileops.Describe(ctx, files, paths)
		return described{pane: p, read: read, names: names, out: out, who: who, err: err}
	})
}

// described takes the rights that came. An answer for a folder that is read again since is of no use.
func (p *pane) described(msg described) tea.Cmd {
	if !p.sees() || msg.read != p.reads {
		return nil
	}
	for i, n := range msg.names {
		d := fileops.Described{Err: msg.err}
		if i < len(msg.out) {
			d = msg.out[i]
		}
		if d.Err == nil && msg.err != nil && len(msg.out) == 0 {
			d.Err = msg.err
		}
		p.sec.have[n] = d
	}
	maps.Copy(p.sec.names, msg.who)
	if p.again {
		return nil // the new entries are built with them
	}
	if !p.whole {
		p.sec.dirty = true
		return nil
	}
	// All entries at once replace the list while the mark stays where it is, as when the folder is read again.
	p.again, p.news, p.listed, p.looking = true, maps.Clone(p.infos), true, false
	return p.renew()
}
