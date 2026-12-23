package editor

import (
	"cmp"
	"context"
	"errors"
	"path"
	"path/filepath"
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/exteditor"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/document"
	"github.com/castrowithcee/qatlas-files/internal/external"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/recovery"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const actOpenWith kit.ActionID = "openwith"

const (
	pickOwn      kit.ItemID = "own"
	pickExternal kit.ItemID = "external"
	pickSystem   kit.ItemID = "system"
)

// atOnce is how soon a program ends that has only handed the file to another one, which may still show it.
const atOnce = 2 * time.Second

// program is what a file opens in outside of qfiles.
type program struct {
	name   string
	editor exteditor.Editor
	// terminal says that it takes the terminal, and view that nothing is written back.
	terminal, view bool
	// system says that it is the default program of the system, which has no command and no end to wait for.
	system bool
	// standard says that the person has not chosen it for this file, so the editor of qfiles can stand in.
	standard bool
}

// run is one file open in a program. The program has a copy, and only Save of doc reaches the file.
type run struct {
	*area
	program
	at        tui.Target
	home      string
	doc       *document.Document
	protected bool
	room      *external.Room
	copy      string
	// text is what the program has made of the file.
	text string
	done func()
}

// outside opens at in the external editor where that is the standard.
func (a *area) outside(at tui.Target) (tea.Cmd, bool) {
	if a.opts.Copies == nil {
		return nil, false
	}
	c, _, _ := a.opts.Config.Load()
	if c.Standard != store.External {
		return nil, false
	}
	p, err := externalEditor(c)
	if err != nil {
		a.shell.Notify(kit.MessageWarning, a.say(textNoProgram, a.why(err)))
		return nil, false
	}
	p.standard = true
	return a.run(at, p), true
}

// why says in one line why a program does not start.
func (a *area) why(err error) string {
	if errors.Is(err, external.ErrScript) {
		return a.say(textScript)
	}
	return oneLine(err.Error())
}

// externalEditor is the external editor of c.
func externalEditor(c store.Config) (program, error) {
	e, err := external.Resolve(c.Editor, nil)
	return program{name: filepath.Base(e.Path), editor: e, terminal: external.InTerminal(e)}, err
}

func configured(p store.Program) (program, error) {
	e, err := external.Resolve(p.Command, func(string) string { return "" })
	return program{name: p.Name, editor: e, terminal: p.Terminal, view: p.ViewOnly}, err
}

// filer is a tab with a marked file.
type filer interface {
	File() (fsys.Location, bool)
}

func fileOf(t tui.Tab) (tui.Target, bool) {
	at := t.Info().Target
	if f, ok := t.(filer); ok {
		loc, ok := f.File()
		return tui.Target{Kind: Kind, Host: loc.Host, Path: loc.Path}, ok
	}
	at.Kind = Kind
	return at, true
}

// openWith offers everything the file can open in.
func (a *area) openWith(t tui.Tab) tea.Cmd {
	at, _ := fileOf(t)
	c, _, err := a.opts.Config.Load()
	if err != nil {
		a.shell.Notify(kit.MessageError, err.Error())
		return nil
	}
	command := c.Editor
	if p, err := externalEditor(c); err == nil {
		command = cmp.Or(command, p.name)
	}
	name := path.Base(at.Path)
	items := []kit.ListItem{{ID: pickOwn, Group: name, Cells: []string{a.say(textOwnEditor), ""}},
		{ID: pickExternal, Group: name, Cells: []string{a.say(textExternalEditor), command}}}
	for i, p := range c.Programs {
		if p.Takes(name) {
			items = append(items, kit.ListItem{ID: kit.ItemID(strconv.Itoa(i)), Group: name, Cells: []string{p.Name, p.Command}})
		}
	}
	if external.SystemDefault {
		items = append(items, kit.ListItem{ID: pickSystem, Group: name, Cells: []string{a.say(textSystemProgram), ""}})
	}
	return a.shell.Pick(tui.Pick{Screen: "editor/openwith", Title: textOpenWith, Empty: textNothing, Columns: []kit.Column{{Title: textColumnProgram}, {Title: textColumnCommand, Flex: true, Dimmed: true}},
		Items: items,
		Open: func(id kit.ItemID) tea.Cmd {
			var p program
			switch id {
			case pickOwn:
				return a.shell.OpenTab(at, tui.InNewTab)
			case pickExternal:
				p, err = externalEditor(c)
			case pickSystem:
				p = program{name: a.say(textSystemProgram), system: true}
			default:
				i, _ := strconv.Atoi(string(id))
				p, err = configured(c.Programs[i])
			}
			if err != nil {
				a.shell.Notify(kit.MessageError, a.say(textNoProgram, a.why(err)))
				return nil
			}
			return a.run(at, p)
		}})
}

// run opens at in p.
func (a *area) run(at tui.Target, p program) tea.Cmd {
	if !p.view {
		if there := a.shell.Find(at); there != nil && there.Info().Changed {
			a.shell.Notify(kit.MessageWarning, a.say(textOpenChanged))
			return nil
		}
		if a.running[at] {
			a.shell.Notify(kit.MessageWarning, a.say(textRunsAlready))
			return nil
		}
		a.running[at] = true
	}
	r := &run{area: a, program: p, at: at}
	idle := a.busy(a.say(textRuns, p.name, fsys.Location{Host: at.Host, Path: at.Path}.String()))
	r.done = func() {
		idle()
		if !p.view {
			delete(a.running, at)
		}
		r.leave()
	}
	var err error
	return a.shell.Background(func() { err = r.prepare(context.Background()) }, func() tea.Cmd {
		if err != nil {
			return r.refuse(err)
		}
		tell := a.opts.Visit
		if !r.doc.Exists {
			tell = a.opts.Missing
		}
		if tell == nil {
			return r.start()
		}
		return tea.Batch(tell(fsys.Location{Host: r.at.Host, Path: r.at.Path}), r.start())
	})
}

// leave removes the copy.
func (r *run) leave() {
	if r.room != nil {
		if err := r.room.Close(); err != nil {
			r.shell.Notify(kit.MessageError, r.say(textCopyLeft, kit.Escape(fsys.Native("", r.room.Dir)), oneLine(err.Error())))
		}
		r.room = nil
	}
}

// prepare reads the file and makes a folder for its copy.
func (r *run) prepare(ctx context.Context) error {
	ctx, end := fsys.AsOne(ctx)
	defer end()
	files, err := r.opts.Connect(ctx, r.at.Host)
	if err != nil {
		return err
	}
	r.home, err = files.Home(ctx)
	if !path.IsAbs(r.at.Path) {
		if err != nil {
			return err
		}
		r.at.Path = fsys.ExpandHome(r.home, r.at.Path)
	}
	if r.doc, err = document.OpenAny(ctx, files, r.at.Path); err != nil {
		return err
	}
	r.protected = protected(ctx, files, r.at.Path)
	r.room, err = r.opts.Copies.Room(r.protected)
	return err
}

// refuse says why the program does not start.
func (r *run) refuse(err error) tea.Cmd {
	r.done()
	if errors.Is(err, fsys.ErrDeclined) || errors.Is(err, tui.ErrDeclined) {
		return nil
	}
	why := oneLine(fileinfo.Reason(r.shell.Text(), r.shell.Hosts(), err))
	switch {
	case errors.Is(err, external.ErrNoMemory):
		why = r.say(textNoMemory)
	case errors.Is(err, document.ErrTooLarge):
		why = r.say(textTooMuch)
	case errors.Is(err, document.ErrSpecial):
		why = r.say(textSpecial, path.Base(r.at.Path))
	case errors.Is(err, external.ErrRuns):
		why = r.say(textWouldRun, path.Base(r.at.Path))
	}
	if !r.standard {
		r.shell.Notify(kit.MessageError, r.say(textNotOpened, kit.Escape(r.name), why))
		return nil
	}
	// The tab gives the reason itself where it cannot open the file either.
	cmd := r.shell.OpenTab(r.at, tui.InNewTab)
	if errors.Is(err, external.ErrNoMemory) {
		r.shell.Notify(kit.MessageWarning, why)
	}
	return cmd
}

// start hands the copy to the program.
func (r *run) start() tea.Cmd {
	name := path.Base(r.at.Path)
	if r.terminal && !r.view {
		cmd, err := r.opts.Edit(exteditor.Request{Editor: r.editor, Dir: r.room.Dir, Name: name, Text: []byte(r.doc.Text), MaxSize: document.MaxBytes})
		if err == nil {
			return r.shell.HandOver(cmd, r.edited)
		}
		if !leftToUs(err) {
			return r.refuse(err)
		}
	}
	var err error
	if r.copy, err = r.room.Put(name, []byte(r.doc.Text)); err != nil {
		return r.refuse(err)
	}
	if r.system {
		return r.shell.Background(func() { err = r.room.Open(r.copy) }, func() tea.Cmd {
			if err != nil {
				return r.refuse(err)
			}
			return r.ended(nil, true)
		})
	}
	command := r.room.Command(r.editor, r.copy)
	if r.terminal {
		return r.opts.Exec(command, func(err error) tea.Msg {
			return r.shell.Background(func() {}, func() tea.Cmd { return r.ended(err, false) })()
		})
	}
	quick := false
	return r.shell.Background(func() {
		began := time.Now()
		err = command.Run()
		quick = time.Since(began) < atOnce
	}, func() tea.Cmd { return r.ended(err, quick) })
}

// leftToUs reports whether the kit refuses a file that a program may still have: it takes nothing but text, it does not
// know that whoever is logged in as root wants to work as root, and it does nothing on Windows.
func leftToUs(err error) bool {
	for _, kind := range []error{exteditor.ErrRoot, exteditor.ErrBinary, exteditor.ErrNotUTF8, exteditor.ErrTooLarge, exteditor.ErrInvalidRequest, exteditor.ErrUnsupported} {
		if errors.Is(err, kind) {
			return true
		}
	}
	return false
}

// edited takes the result of the kit.
func (r *run) edited(result tea.Msg) tea.Cmd {
	switch result := result.(type) {
	case exteditor.ChangedMsg:
		return r.take(string(result.Text))
	case exteditor.FailedMsg:
		return r.fail(result.Err)
	}
	return r.take(r.doc.Text)
}

// ended looks at the copy once the program is gone. With quick another program may still show it.
func (r *run) ended(err error, quick bool) tea.Cmd {
	if r.view {
		if err != nil {
			return r.fail(err)
		}
		if quick {
			r.room = nil // qfiles removes the copy when it ends
		}
		r.done()
		return nil
	}
	content, unread := r.room.Take(r.copy, document.MaxAny)
	changed := unread == nil && string(content) != r.doc.Text
	switch {
	// An editor in the terminal has a way to say that the changes are not meant. Any other program may just have crashed.
	case err != nil && (r.terminal || !changed):
		return r.fail(err)
	case unread != nil:
		return r.fail(unread)
	case quick && !changed:
		return r.askDone()
	}
	return r.take(string(content))
}

func (r *run) fail(err error) tea.Cmd {
	r.done()
	r.shell.Notify(kit.MessageError, r.say(textProgramFailed, kit.Escape(r.name), kit.Escape(path.Base(r.at.Path)), oneLine(err.Error())))
	return nil
}

// askDone waits until the person is done in the program that shows the copy now.
func (r *run) askDone() tea.Cmd {
	question := textStillOpen
	if r.system {
		question = textHandedOver
	}
	var err error
	return r.shell.Background(func() {
		_, err = r.shell.Ask(context.Background(), tui.Prompt{Screen: "editor/stillopen", Title: textOpenWith, Question: r.say(question, r.name, path.Base(r.at.Path)),
			Consequence: r.say(textStillOpenThen), Yes: textTakeOver})
	}, func() tea.Cmd {
		if err != nil {
			r.done()
			return nil
		}
		return r.ended(nil, false)
	})
}

// take saves what the program has made of the file.
func (r *run) take(text string) tea.Cmd {
	r.leave()
	if text == r.doc.Text {
		r.done()
		r.shell.Notify(kit.MessageStatus, r.say(textUnchanged, kit.Escape(path.Base(r.at.Path))))
		return nil
	}
	r.text = text
	return r.save()
}

func (r *run) save() tea.Cmd {
	var err error
	return r.shell.Background(func() { _, err = r.doc.Save(context.Background(), r.text) }, func() tea.Cmd { return r.saved(err) })
}

func (r *run) saved(err error) tea.Cmd {
	there, _ := r.shell.Find(r.at).(*Tab)
	open := there != nil && there.text != nil
	switch {
	case err != nil && document.Check(r.text) == nil && (there == nil || open && !there.text.Modified()):
		return r.toTab(err)
	case err != nil:
		return r.askAgain(err)
	}
	r.done()
	r.shell.Notify(kit.MessageStatus, r.say(textSaved, kit.Escape(path.Base(r.at.Path))))
	cmd := r.shell.Tell(tui.FoldersChanged{Places: map[fsys.Location]bool{{Host: r.at.Host, Path: path.Dir(r.at.Path)}: true}})
	if open && !there.text.Modified() {
		cmd = tea.Batch(cmd, there.reload())
	}
	if t := r.shell.Active(); t != nil && t.Info().Target == (tui.Target{Kind: viewer.Kind, Host: r.at.Host, Path: r.at.Path}) {
		cmd = tea.Batch(cmd, r.shell.Do(kit.ActionReload))
	}
	return cmd
}

// toTab goes on in the editor of qfiles, which holds the text until it is saved.
func (r *run) toTab(err error) tea.Cmd {
	r.done()
	cmd := r.shell.OpenTab(r.at, tui.InNewTab)
	// A page with unsaved changes may still show until the person answers.
	t, ok := r.shell.Find(r.at).(*Tab)
	if !ok {
		return cmd
	}
	one := left{Change: recovery.Change{Host: r.at.Host, Path: r.at.Path, Protected: r.protected}, origin: r.doc.Origin(), text: r.text, unsaved: err}
	if t.text != nil {
		return tea.Batch(cmd, t.restore(one))
	}
	// The file is known, and reading it again may fail just like saving has.
	t.waiting = &one
	return tea.Batch(cmd, t.show(opened{job: t.begin(textOpening), path: r.at.Path, home: r.home, files: r.doc.Files, doc: r.doc.AsText(), protected: r.protected}), t.keepSoon())
}

// askAgain is for what the editor of qfiles cannot hold.
func (r *run) askAgain(err error) tea.Cmd {
	name := path.Base(r.at.Path)
	p := tui.Prompt{Screen: "editor/notsaved", Title: kit.TextKeySave, Question: r.say(textSaveFailed, oneLine(fileinfo.Reason(r.shell.Text(), r.shell.Hosts(), err))), Consequence: r.say(textElseLost), Yes: textSaveAgain}
	var c *document.Conflict
	if errors.As(err, &c) {
		p.Question, p.Consequence, p.Yes, p.Danger = r.say(textChanged, name), r.say(textOverElseLost), textOver, true
	}
	return r.shell.Background(func() { _, err = r.shell.Ask(context.Background(), p) }, func() tea.Cmd {
		if err != nil {
			r.done()
			r.shell.Notify(kit.MessageWarning, r.say(textNotSaved))
			return nil
		}
		if c != nil {
			r.doc = r.doc.Over(c)
		}
		return r.save()
	})
}
