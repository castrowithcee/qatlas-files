package folder

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	actPin       kit.ActionID = "folder.pin"
	actRenamePin kit.ActionID = "folder.pin.rename"

	// scanTime bounds the search for the repositories of a project. After it the prompt comes without them.
	scanTime = 20 * time.Second

	fieldProject kit.FieldID = "project"
	fieldRoot    kit.FieldID = "root"
	// fieldRepo is followed by the number of the repository.
	fieldRepo = "repo"
)

// around is what surrounds the folder of a pane: its project and the state git gives its entries.
type around struct {
	project projects.Found
	found   bool
	status  git.Status
	// err is why a working tree has no state.
	err error
}

// looked is the answer to pane.look.
type looked struct {
	pane *pane
	read int
	around
}

// look asks for what surrounds dir. The list is usable meanwhile.
func look(ctx context.Context, files fsys.FS, dir string, answer looked) tea.Cmd {
	ctx = fsys.Quiet(fsys.OwnRights(ctx))
	return func() tea.Msg {
		answer.project, answer.found = projects.Find(ctx, files, dir)
		if answer.project.Git {
			answer.status, answer.err = git.Read(ctx, files, answer.project.Root, dir)
		}
		return answer
	}
}

// surround takes what look found. The entries that are listed already get their marks with the last part.
func (p *pane) surround(msg looked) tea.Cmd {
	if msg.read != p.reads || !p.looking {
		return nil
	}
	p.looking, p.around, p.unmarked = false, msg.around, len(p.infos) > 0
	var visit tea.Cmd
	switch {
	case p.listed && p.again:
		visit = p.renew()
	case p.listed:
		visit = p.finish()
	}
	if p.tab.shell.Active() == tui.Tab(p.tab) && !p.reportGit() {
		p.suggest()
	}
	return visit
}

// reportGit says once for each working tree why it shows no state.
func (p *pane) reportGit() bool {
	if p.around.err == nil || errors.Is(p.around.err, git.ErrOutside) || errors.Is(p.around.err, context.Canceled) {
		return false
	}
	text, about := p.tab.text(textGitFailed, p.tab.brief(p.around.err)), p.around.project.Root
	if errors.Is(p.around.err, git.ErrMissing) {
		text, about = p.tab.text(textGitMissing, p.tab.shell.HostName(p.at.host)), ""
	}
	place := fsys.Location{Host: p.at.host, Path: about}
	if p.tab.told[place] {
		return false
	}
	p.tab.told[place] = true
	p.tab.shell.Notify(kit.MessageWarning, text)
	return true
}

func (p *pane) suggest() {
	if !p.around.found {
		return
	}
	root := p.place(p.around.project.Root)
	if yes, err := p.tab.opts.Projects.Suggest(root); err == nil && yes {
		p.tab.shell.Notify(kit.MessageStatus, p.tab.text(textSuggest, path.Base(root.Path)))
	}
}

func (p *pane) place(dir string) store.Place {
	return store.Place{Host: p.at.host, Home: p.me.home, Path: dir}
}

// gitState is the state of an entry and the sign and word for it.
func (p *pane) gitState(name string) (kit.FileMark, kit.TextID) {
	switch p.around.status.State(name) {
	case git.Conflict:
		return kit.FileMark{Sign: "!", Style: kit.StyleFail}, textGitConflict
	case git.Changed:
		return kit.FileMark{Sign: "M", Style: kit.StyleWarn}, textGitChanged
	case git.New:
		return kit.FileMark{Sign: "+", Style: kit.StyleOK}, textGitNew
	case git.Ignored:
		return kit.FileMark{Sign: "i", Style: kit.StyleHint}, textGitIgnored
	}
	return kit.FileMark{}, ""
}

// entry is info as the list shows it. What git says goes before a missing right to write, except for an ignored one.
func (p *pane) entry(info fsys.Info) kit.FileEntry {
	if p.at.archive != "" {
		e := entry(info, user{}) // whose rights count for nothing there
		if info.Mode&fs.ModeIrregular != 0 {
			e.Mark = kit.FileMark{Sign: "!", Style: kit.StyleFail}
		}
		return e
	}
	e := entry(info, p.me)
	p.rightsCells(&e, info)
	if mark, word := p.gitState(info.Name); word != "" && (word != textGitIgnored || e.Mark.Sign == "") {
		e.Mark = mark
	}
	return e
}

// branch is the working tree of the folder.
func (p *pane) branch() tui.Branch {
	return tui.Branch{Name: p.around.status.Branch, Failed: p.around.err != nil && !errors.Is(p.around.err, git.ErrOutside)}
}

// projectSeen brings what the prompt for a pin shows.
type projectSeen struct {
	pane  *pane
	read  int
	root  string
	repos []string
}

// askPin looks for the repositories in the project at root and asks for its name. An empty root is the project of the
// shown folder, or without one the folder itself.
func (p *pane) askPin(root string) tea.Cmd {
	files, seen, find := p.files, projectSeen{pane: p, read: p.reads, root: root}, root == ""
	if find {
		seen.root = p.at.dir
	}
	return p.run(func() tea.Msg {
		ctx, stop := context.WithTimeout(fsys.OwnRights(context.Background()), scanTime)
		defer stop()
		if found, ok := projects.Find(ctx, files, seen.root); ok && find {
			seen.root = found.Root
		}
		seen.repos, _ = projects.Repos(ctx, files, seen.root)
		return seen
	})
}

func (p *pane) showPin(msg projectSeen) tea.Cmd {
	if msg.read != p.reads {
		return nil
	}
	at, title, yes, name := p.place(msg.root), textPinTitle, textPinYes, path.Base(msg.root)
	pinned, there := p.tab.opts.Projects.At(at)
	if there {
		title, yes, name = textRenameTitle, textRenameYes, projects.Name(pinned)
	}
	fields := []kit.FormField{
		{ID: fieldProject, Kind: kit.FieldText, Label: textProjectName, Value: kit.FormValue{Text: name}},
		{ID: fieldRoot, Kind: kit.FieldReadOnly, Label: fileinfo.TextFolder, Value: kit.FormValue{Text: kit.Escape(msg.root)}},
	}
	for i, repo := range msg.repos {
		rel := strings.TrimPrefix(strings.TrimPrefix(repo, msg.root), "/")
		if rel == "" {
			rel = "."
		}
		fields = append(fields, kit.FormField{ID: kit.FieldID(fieldRepo + strconv.Itoa(i)), Kind: kit.FieldReadOnly, Label: textRepo,
			Value: kit.FormValue{Text: kit.Escape(rel)}})
	}
	return p.tab.shell.AskForm(tui.FormPrompt{Screen: "folder/pin", Edits: there, Title: title, Yes: yes, Fields: fields, Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
		if err := p.tab.opts.Projects.Pin(at, values[fieldProject].Text); err != nil {
			p.tab.shell.Notify(kit.MessageError, err.Error())
			return nil
		}
		p.tab.shell.Notify(kit.MessageResult, p.tab.text(textPinned, path.Base(at.Path)))
		return nil
	}})
}

// renamePin asks for another name of the pinned project around the shown folder.
func (p *pane) renamePin() tea.Cmd {
	if p.browser == nil {
		return nil
	}
	_, at, ok := p.tab.opts.Projects.Around(p.place(p.at.dir))
	if !ok {
		p.tab.shell.Notify(kit.MessageStatus, p.tab.text(textNotPinned))
		return nil
	}
	return p.askPin(at.Path)
}

// togglePin pins the project of the shown folder, or asks before it removes the pin around it.
func (p *pane) togglePin() tea.Cmd {
	if p.browser == nil {
		return nil
	}
	pinned, at, ok := p.tab.opts.Projects.Around(p.place(p.at.dir))
	if !ok {
		return p.askPin("")
	}
	return p.tab.shell.Confirm(tui.Prompt{Screen: "folder/unpin", Title: textUnpinTitle, Question: p.tab.text(textUnpin, projects.Name(pinned)),
		Consequence: p.tab.text(textUnpinThen), Details: []string{at.Path}, Yes: textUnpinYes}, func() tea.Cmd {
		if err := p.tab.opts.Projects.Unpin(at); err != nil {
			p.tab.shell.Notify(kit.MessageError, err.Error())
		}
		return nil
	})
}
