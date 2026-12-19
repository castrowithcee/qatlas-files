package folder

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// step says how a move changes the way back.
type step uint8

const (
	stepNew step = iota
	stepBack
	stepForward
	// stepStay is the same folder again.
	stepStay
)

// pane shows one folder.
type pane struct {
	tab *Tab
	// wanted is the place as it was asked for, shown until the host has answered.
	wanted fsys.Location
	// browser, files and at are set once the first folder is found; before, err may say why there is none.
	browser *kit.FileBrowser
	files   fsys.FS
	me      user
	at      place
	err     error

	asked int
	// opening ends the search for a place, nil while none runs, and loading the list of the folder.
	opening, loading context.CancelFunc
	load             kit.FileLoad
	// reads counts the lists read; only parts of the last one are of use. whole says that it came to its end.
	reads int
	whole bool
	// listed says that all parts came, looking that around is still due, and unmarked that entries went to the list
	// before it came.
	listed, looking, unmarked bool
	around                    around
	// visited is the folder Visit heard of last.
	visited fsys.Location
	// infos are the entries of the folder by their shown names.
	infos map[string]fsys.Info
	// lost is the entry that should have the mark while it is not listed; the list then marks another one, which nobody
	// meant. entered says that the folder was not shown before, so the first entry will do where lost never comes.
	lost    string
	entered bool
	// again says that the folder is read once more while what shows stays. news are the entries read by now, and failed
	// is why there are none. due says that they wait for renew, and target is an entry that gets the mark with them.
	again, due bool
	news       map[string]fsys.Info
	failed     error
	target     string
	// height is that of the list as it was drawn last.
	height        int
	back, forward []place
	// opened are the archives on the host that were open here.
	opened []string
	picked picked
	// sec is set on a host with Windows, which has no permissions of Unix.
	sec *secure
}

// picked sums up the selected entries.
type picked struct {
	// files holds the size of each selected file, folders the other selected entries, by path.
	files   map[string]int64
	folders map[string]bool
	size    int64
}

func (p *pane) close() {
	p.forget()
	p.stopOpening()
	if p.loading != nil {
		p.loading()
	}
}

func (p *pane) stopOpening() {
	if p.opening != nil {
		p.opening()
		p.opening = nil
	}
}

// open goes to a place that may need a connection, a look at its kind or both. Until it is found the pane shows
// what it has.
func (p *pane) open(loc fsys.Location, how step) tea.Cmd { return p.openMarked(loc, "", how) }

// openMarked is open with an entry to mark in the folder loc.
func (p *pane) openMarked(loc fsys.Location, mark string, how step) tea.Cmd {
	p.stopOpening()
	ctx, stop := context.WithCancel(context.Background())
	p.opening, p.err = stop, nil
	p.asked++
	if p.browser == nil {
		p.wanted = loc
	}
	asked, connect := p.asked, p.tab.opts.Connect
	return p.run(func() tea.Msg {
		at, files, me, err := resolve(ctx, connect, loc)
		if at.mark == "" {
			at.mark = mark
		}
		return arrived{pane: p, asked: asked, loc: loc, place: at, how: how, files: files, me: me, err: err}
	})
}

// run brings the messages of cmd back to the tab of p.
func (p *pane) run(cmd tea.Cmd) tea.Cmd { return p.tab.shell.For(p.tab, cmd) }

func (p *pane) arrive(msg arrived) tea.Cmd {
	if msg.asked != p.asked || p.opening == nil {
		return nil
	}
	p.stopOpening()
	if msg.err != nil {
		if p.browser == nil {
			p.err = msg.err
		} else {
			p.tab.complain(msg.err)
		}
		if errors.Is(msg.err, fsys.ErrNotExist) && p.tab.opts.Missing != nil {
			return p.tab.opts.Missing(msg.loc)
		}
		return nil
	}
	view := p.tab.view
	if p.browser != nil {
		view = viewOf(p.browser, view)
		p.remember(p.spot(), msg.how)
	}
	// The list knows no hosts: on another one it would keep the name and a selection that is not there.
	if p.browser == nil || p.at.host != msg.place.host {
		if err := p.build(msg.place.host, view); err != nil {
			p.err = err
			return nil
		}
		p.picked, p.opened = picked{}, nil
	}
	p.files, p.me, p.at = msg.files, msg.me, msg.place
	switch {
	case !msg.files.Can(fsys.CanSecurity):
		p.forget()
		p.sec = nil
	case p.sec == nil:
		p.sec = newSecure()
	}
	return p.show(msg.place.dir, msg.place.mark)
}

// spot is where the pane is now, with the marked entry.
func (p *pane) spot() place {
	at := p.at
	if p.browser != nil {
		if e, ok := p.browser.Selected(); p.lost != "" {
			at.mark = p.lost
		} else if ok {
			at.mark = nameReal.Replace(e.Name)
		}
	}
	return at
}

// remember keeps was for the way back, or forward after a step back.
func (p *pane) remember(was place, how step) {
	switch how {
	case stepNew:
		p.back, p.forward = append(p.back, was), nil
	case stepBack:
		p.back, p.forward = p.back[:len(p.back)-1], append(p.forward, was)
	case stepForward:
		p.back, p.forward = append(p.back, was), p.forward[:len(p.forward)-1]
	}
}

// turn goes one step back or forward.
func (p *pane) turn(how step) tea.Cmd {
	way, none := p.back, textNoBack
	if how == stepForward {
		way, none = p.forward, textNoForward
	}
	if p.browser == nil || len(way) == 0 {
		p.tab.shell.Notify(kit.MessageStatus, p.tab.text(none))
		return nil
	}
	to := way[len(way)-1]
	if to.host != p.at.host {
		return p.openMarked(to.location(), to.mark, how)
	}
	p.stopOpening()
	p.remember(p.spot(), how)
	p.at.archive = to.archive
	return p.show(to.dir, to.mark)
}

// parent goes one folder up and marks the one it came from.
func (p *pane) parent() tea.Cmd {
	if p.browser == nil || p.at.dir == "/" {
		p.tab.shell.Notify(kit.MessageStatus, p.tab.text(textNoParent))
		return nil
	}
	return p.enter(path.Dir(p.at.dir), path.Base(p.at.dir))
}

// enter goes to a folder of the same host.
func (p *pane) enter(dir, mark string) tea.Cmd {
	p.stopOpening()
	p.remember(p.spot(), stepNew)
	return p.show(dir, mark)
}

// show loads dir, an absolute path on the host of the pane, and marks an entry once it comes.
func (p *pane) show(dir, mark string) tea.Cmd {
	cmd := p.start(loadMarked(p.browser, dir, mark))
	p.lost = mark
	return cmd
}

// start answers a request of the list.
func (p *pane) start(load kit.FileLoad) tea.Cmd {
	p.load, p.infos, p.whole = load, map[string]fsys.Info{}, false
	p.lost, p.entered, p.again, p.due, p.target = "", true, false, false, ""
	p.around = around{}
	p.at.dir, p.at.mark = join(load.Dir), ""
	if p.sec != nil {
		p.sec.stop()
		p.sec = newSecure()
	}
	if p.at.archive != "" && !within(p.at.dir, p.at.archive) {
		p.at.archive = ""
	}
	if p.at.archive != "" && !slices.Contains(p.opened, p.at.archive) {
		p.opened = append(p.opened, p.at.archive)
	}
	return p.read()
}

// read reads the folder of the pane.
func (p *pane) read() tea.Cmd {
	if p.loading != nil {
		p.loading()
	}
	ctx, stop := context.WithCancel(context.Background())
	p.loading, p.listed, p.looking, p.unmarked = stop, false, true, false
	p.forget()
	p.reads++
	around := looked{pane: p, read: p.reads}
	surround := look(ctx, p.files, p.at.dir, around)
	if p.at.archive != "" { // where git cannot run
		surround = func() tea.Msg { return around }
	}
	return p.run(tea.Batch(take(list(ctx, p.files, p.at.dir, part{pane: p, read: p.reads})), surround))
}

func (p *pane) receive(msg part) tea.Cmd {
	if msg.read != p.reads {
		return nil
	}
	if p.again {
		return p.collect(msg)
	}
	entries := make([]kit.FileEntry, len(msg.infos))
	for i, info := range msg.infos {
		entries[i] = p.entry(info)
		p.infos[entries[i].Name] = info
	}
	current, err := p.browser.AddEntries(p.load, entries)
	switch {
	case !current || err != nil:
		p.loading()
		return nil
	case msg.err != nil:
		p.browser.SetError(p.load, errors.New(p.tab.brief(msg.err)))
		return nil
	}
	p.found(msg.done)
	if msg.done {
		p.listed = true
		if !p.looking {
			return p.finish()
		}
		return nil
	}
	return p.run(take(msg.more))
}

// collect keeps a part of a folder that is read again until all came.
func (p *pane) collect(msg part) tea.Cmd {
	for _, info := range msg.infos {
		p.news[nameShown.Replace(info.Name)] = info
	}
	if msg.err != nil {
		p.failed = errors.New(p.tab.brief(msg.err))
	} else if !msg.done {
		return p.run(take(msg.more))
	}
	p.listed = true
	return p.renew()
}

// finish ends the list. The list takes marks only until then, so it stays open while git still works.
func (p *pane) finish() tea.Cmd {
	if p.sec != nil && p.sec.dirty {
		p.sec.dirty, p.unmarked = false, true
	}
	if p.unmarked {
		p.fill(p.spot().mark)
	} else {
		p.browser.EndEntries(p.load)
	}
	p.whole = true
	p.sum()
	return p.visit()
}

// visit tells of a folder that shows for the first time.
func (p *pane) visit() tea.Cmd {
	if now := p.at.location(); now != p.visited && p.tab.opts.Visit != nil {
		p.visited = now
		return p.tab.opts.Visit(now)
	}
	return nil
}

// stop ends what still runs and reports whether there was something.
func (p *pane) stop() bool {
	switch {
	case p.opening != nil:
		p.stopOpening()
		if p.browser == nil {
			p.err = errors.New(p.tab.text(textStopped))
		}
	case p.rereading():
		p.loading()
		p.looking = false
		if p.listed {
			p.renew()
			return true
		}
		p.again, p.target = false, ""
		if p.browser.Loading() {
			p.browser.SetError(p.load, errors.New(p.tab.text(textStopped)))
		}
		p.tab.shell.Notify(kit.MessageStatus, p.tab.text(textStopped))
	case p.browser != nil && p.browser.Loading():
		p.loading()
		p.looking = false
		if p.listed {
			p.finish()
			return true
		}
		p.browser.SetError(p.load, errors.New(p.tab.text(textStopped)))
	default:
		return false
	}
	return true
}

// busy reports whether the pane waits for its host.
func (p *pane) busy() bool {
	return p.opening != nil || p.rereading() || p.browser != nil && p.browser.Loading()
}

// rereading reports whether the host still works on a folder that is read again.
func (p *pane) rereading() bool { return p.again && (!p.listed || p.looking) }

// act runs an action of the list.
func (p *pane) act(id kit.ActionID) tea.Cmd {
	if p.browser == nil {
		if id == kit.ActionReload {
			return p.open(p.wanted, stepStay)
		}
		return nil
	}
	if id == kit.ActionReload {
		return p.reload("")
	}
	return p.do(id, func(b *kit.FileBrowser) (kit.FileResult, bool) { return b.Act(id) })
}

// do lets the list read an event that stands for the action id, "" for none of marking and using, and does what it
// asks for.
func (p *pane) do(id kit.ActionID, event func(*kit.FileBrowser) (kit.FileResult, bool)) tea.Cmd {
	if p.browser == nil || p.refuses(id) {
		return nil
	}
	was := p.spot()
	count := p.browser.SelectionCount()
	res, _ := event(p.browser)
	if res.Load == nil && slices.Contains(marking, id) {
		p.settle()
	}
	cmd := p.answer(res, was, count)
	if p.due {
		cmd = tea.Batch(cmd, p.renew())
	}
	return cmd
}

// answer does what the list asks for after an event. was and count are the place and the selection before it.
func (p *pane) answer(res kit.FileResult, was place, count int) tea.Cmd {
	if p.browser.SelectionCount() != count {
		p.sum()
	}
	p.tab.keepView(p.browser)
	switch {
	case res.Load != nil:
		return p.move(*res.Load, was)
	case res.Search != nil:
		p.browser.SetSearchError(*res.Search, errors.New(p.tab.text(textNoSearch)))
	case res.Action != nil && res.Action.HasEntry:
		return p.enterEntry(res.Action.Entry)
	}
	return nil
}

// move follows the list into the folder it already shows.
func (p *pane) move(load kit.FileLoad, was place) tea.Cmd {
	p.stopOpening()
	dir := join(load.Dir)
	if dir == was.dir {
		return p.start(load)
	}
	p.remember(was, stepNew)
	// Up the path, the folder it came from gets the mark.
	if below, ok := strings.CutPrefix(was.dir, strings.TrimSuffix(dir, "/")+"/"); ok {
		mark, _, _ := strings.Cut(below, "/")
		return p.show(dir, mark)
	}
	return p.start(load)
}

// marked is the marked entry with its path, none while the one that should have the mark is not listed.
func (p *pane) marked() (fsys.Location, fsys.Info, bool) {
	if p.browser == nil {
		return fsys.Location{}, fsys.Info{}, false
	}
	e, ok := p.browser.Selected()
	if !ok || p.lost != "" {
		return fsys.Location{}, fsys.Info{}, false
	}
	info := p.infos[e.Name]
	return fsys.Location{Host: p.at.host, Path: path.Join(p.at.dir, info.Name)}, info, true
}

// sum counts the selection. An entry of another folder keeps the size it had when it was selected.
func (p *pane) sum() {
	old := p.picked
	p.picked = picked{files: map[string]int64{}, folders: map[string]bool{}}
	here := parts(p.at.dir)
	for _, names := range p.browser.Selection() {
		at := join(names)
		size, isFile := old.files[at]
		last := len(names) - 1
		if info, ok := p.infos[names[last]]; ok && slices.Equal(names[:last], here) {
			size, isFile = info.Size, info.Mode.IsRegular()
		}
		if !isFile {
			p.picked.folders[at] = true
			continue
		}
		p.picked.files[at] = size
		p.picked.size += size
	}
}

// complain shows err in the one line for messages.
func (t *Tab) complain(err error) {
	t.shell.Notify(kit.MessageError, t.brief(err))
}

// brief is reason in one line.
func (t *Tab) brief(err error) string { return strings.Join(strings.Fields(t.reason(err)), " ") }

// reason is err as a sentence.
func (t *Tab) reason(err error) string { return fileinfo.Reason(t.shell.Text(), t.shell.Hosts(), err) }
