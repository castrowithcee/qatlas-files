package folder

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	actNewFolder kit.ActionID = "folder.new.folder"
	actNewLink   kit.ActionID = "folder.new.link"

	fieldName   kit.FieldID = "name"
	fieldTarget kit.FieldID = "target"
)

// changeTime bounds a change with the password it may need. It goes on when its tab closes, so that it never stops
// halfway for that.
const changeTime = 5 * time.Minute

// changed says that a change in the folder dir of a host has ended.
type changed struct {
	host, dir string
	// at is the path of the new entry.
	at  string
	err error
}

// changeActions are what changes the entries of a folder.
func changeActions() []tui.Action {
	ready := func(t tui.Tab) kit.TextID {
		if p := t.(*Tab).here(); p.browser == nil {
			return textNotOpen
		}
		return ""
	}
	marked := func(t tui.Tab) kit.TextID {
		p := t.(*Tab).here()
		if _, _, ok := p.marked(); !ok {
			return p.unmarkedText(textNoEntry)
		}
		return ""
	}
	toRename := func(t tui.Tab) kit.TextID {
		if t.(*Tab).here().renamesMany() {
			return ""
		}
		return marked(t)
	}
	link := func(t tui.Tab) kit.TextID {
		if reason := ready(t); reason != "" {
			return reason
		}
		if !t.(*Tab).here().files.Can(fsys.CanSymlink) {
			return textNoLinks
		}
		return ""
	}
	add := func(a kit.Action, command string, priority int, ready func(tui.Tab) kit.TextID, run func(*pane) tea.Cmd) tui.Action {
		return tui.Action{Action: a, Command: command, Does: kit.CommandDo, Priority: priority, Ready: ready,
			Run: func(t tui.Tab) tea.Cmd { return run(t.(*Tab).here()) }}
	}
	letter := func(id kit.ActionID, key string, help, explain kit.TextID) kit.Action {
		return kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}}
	}
	file, rename := tui.Standard(kit.ActionNew, Kind), tui.Standard(kit.ActionRename, Kind)
	file.Help, file.Explain = textNewFile, textExplainNewFile
	rename.Explain = textExplainRename
	edit := tui.Standard(kit.ActionEdit, Kind)
	edit.Explain = textExplainEdit
	create := add(file, "new file", 1, ready, func(p *pane) tea.Cmd { return p.askNew("folder/newfile", textNewFile, fileops.Host.CreateFile) })
	create.Short = kit.TextKeyNew
	change := add(edit, "edit", 1, needsFile, func(p *pane) tea.Cmd { return p.act(tui.ActEnter) })
	change.OnEntry = tui.OneEntry
	name := add(rename, "rename", 1, toRename, (*pane).askRename)
	name.OnEntry = func(t tui.Tab, several bool) bool { return !several || t.(*Tab).here().renamesMany() }
	return []tui.Action{
		create, change,
		add(letter(actNewFolder, "N", textNewFolder, textExplainNewFolder), "new folder", 4, ready,
			func(p *pane) tea.Cmd { return p.askNew("folder/newfolder", textNewFolder, fileops.Host.CreateFolder) }),
		add(letter(actNewLink, "l", textNewLink, textExplainNewLink), "new link", 0, link, (*pane).askLink),
		name,
	}
}

func (p *pane) host() fileops.Host {
	return fileops.Host{Name: p.at.host, Files: p.files, Journal: p.tab.opts.Journal}
}

// askNew asks for the name of a new file or folder in the shown folder.
func (p *pane) askNew(screen string, title kit.TextID, create func(fileops.Host, context.Context, string, string) error) tea.Cmd {
	dir, host := p.at.dir, p.host()
	return p.tab.shell.AskForm(tui.FormPrompt{
		Screen: screen, Title: title, Yes: textCreate,
		Fields: []kit.FormField{{ID: fieldName, Kind: kit.FieldText, Label: textNameField, Hint: textNewHint}},
		Check:  func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string { return p.checkNew(dir, values) },
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			name := values[fieldName].Text
			return p.change(host.Name, dir, path.Join(dir, name), func(ctx context.Context) error { return create(host, ctx, dir, name) })
		},
	})
}

// askLink asks for a new link, which leads to the marked entry unless something else is typed.
func (p *pane) askLink() tea.Cmd {
	dir, target := p.at.dir, ""
	if at, _, ok := p.marked(); ok {
		target = Typeable(path.Base(at.Path))
	}
	host := p.host()
	return p.tab.shell.AskForm(tui.FormPrompt{
		Screen: "folder/link", Title: textNewLink, Yes: textCreate,
		Fields: []kit.FormField{
			{ID: fieldName, Kind: kit.FieldText, Label: textNameField, Hint: textNewHint},
			{ID: fieldTarget, Kind: kit.FieldPath, Label: fileinfo.TextTarget, Hint: textTargetHint, Value: kit.FormValue{Text: target}, Path: kit.PathSpec{Kind: kit.PathFiles}},
		},
		Check: func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			wrong := p.checkNew(dir, values)
			if values[fieldTarget].Text == "" {
				wrong[fieldTarget] = p.tab.text(textNeedsTarget)
			}
			return wrong
		},
		Complete: func(ctx context.Context, load kit.PathLoad) kit.PathResult {
			// A link stores its target as it is, so neither a host nor "~" means anything here.
			cut := strings.LastIndexAny(load.Typed, fsys.Separators()) + 1
			lead := load.Typed[:cut]
			from := fsys.Typed(host.Name, lead)
			if !strings.HasPrefix(from, "/") {
				from = path.Join(dir, from)
			}
			from = path.Clean(from)
			return kit.PathResult{Token: load.Token, Entries: fileinfo.Matching(ctx, host.Files, from, lead, load.Typed[cut:])}
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			name, to := values[fieldName].Text, fsys.Typed(host.Name, values[fieldTarget].Text)
			if trimmed := strings.TrimRight(to, "/"); trimmed != "" {
				to = trimmed
			}
			return p.change(host.Name, dir, path.Join(dir, name), func(ctx context.Context) error { return host.CreateLink(ctx, dir, name, to) })
		},
	})
}

// renamesMany reports whether the names of several entries change in a list.
func (p *pane) renamesMany() bool {
	return p.browser != nil && p.browser.SelectionCount() > 1 && p.tab.opts.Rename != nil
}

func (p *pane) askRename() tea.Cmd {
	if p.renamesMany() {
		return p.tab.opts.Rename(p.at.host, p.chosen(), p.unselect)
	}
	at, info, _ := p.marked()
	host := p.host()
	old, dir := path.Base(at.Path), path.Dir(at.Path)
	shown := Typeable(old)
	stem := len(shown)
	if !info.Mode.IsDir() {
		stem = fileops.Stem(shown)
	}
	return p.tab.shell.AskForm(tui.FormPrompt{
		Screen: "folder/rename", Edits: true, Title: kit.TextKeyRename, Yes: kit.TextKeyRename, Replace: len([]rune(shown[:stem])),
		Fields: []kit.FormField{{ID: fieldName, Kind: kit.FieldText, Label: textNameField, Hint: textRenameHint, Value: kit.FormValue{Text: shown}}},
		Check: func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			name := values[fieldName].Text
			id := p.problem(fileops.CheckName, name)
			if _, taken := p.infos[nameShown.Replace(name)]; id == "" && taken && name != old && p.at.dir == dir {
				id = textTaken
			}
			return p.wrongName(id)
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			name := values[fieldName].Text
			if name == old {
				return nil
			}
			return p.change(host.Name, dir, path.Join(dir, name), func(ctx context.Context) error { return host.Rename(ctx, at.Path, name) })
		},
	})
}

// checkNew checks the name of a new entry in dir, which may name folders in between. The pane knows the names that
// are taken only while it still shows dir.
func (p *pane) checkNew(dir string, values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	name := values[fieldName].Text
	id := p.problem(fileops.CheckPath, name)
	first, _, below := strings.Cut(name, "/")
	if info, taken := p.infos[nameShown.Replace(first)]; id == "" && taken && p.at.dir == dir {
		switch {
		case !below:
			id = textTaken
		case fileinfo.Kind(info.Mode) == kit.FileRegular:
			id = textNoFolder
		}
	}
	return p.wrongName(id)
}

func (p *pane) wrongName(id kit.TextID) map[kit.FieldID]string {
	if id == "" {
		return map[kit.FieldID]string{}
	}
	return map[kit.FieldID]string{fieldName: p.tab.text(id)}
}

// problem is what check or the system of the host has against name, which may name folders in between.
func (p *pane) problem(check func(string) fileops.Problem, name string) kit.TextID {
	if id := ProblemText(check(name)); id != "" || p.files == nil || !p.files.Can(fsys.WindowsNames) {
		return id
	}
	for one := range strings.SplitSeq(name, "/") {
		if err := fsys.WindowsName(one); err != nil {
			return fileinfo.NameText(err)
		}
	}
	return ""
}

// ProblemText says why a name cannot be used. It has no text for fileops.Twice.
func ProblemText(problem fileops.Problem) kit.TextID {
	switch problem {
	case fileops.OK:
		return ""
	case fileops.Empty:
		return textNeedsName
	case fileops.Reserved:
		return textReserved
	case fileops.TooLong:
		return textTooLong
	case fileops.Taken:
		return textTaken
	}
	return textBadSlash
}

// Typeable is name without what a line of text cannot hold, such as a line break.
func Typeable(name string) string {
	return strings.Map(func(r rune) rune {
		if r == unicode.ReplacementChar || !unicode.IsGraphic(r) {
			return '_'
		}
		return r
	}, name)
}

// change runs do outside the event loop and shows the entry at once it is there.
func (p *pane) change(host, dir, at string, do func(context.Context) error) tea.Cmd {
	return p.run(func() tea.Msg {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		return changed{host: host, dir: dir, at: at, err: do(ctx)}
	})
}

// refresh reads the folder of a change again in every pane that shows it. The active one goes to the new entry.
func (t *Tab) refresh(msg changed) tea.Cmd {
	var cmds []tea.Cmd
	for i, p := range t.panes {
		if p.browser == nil || p.at.host != msg.host || p.at.dir != msg.dir {
			continue
		}
		mark := ""
		if msg.err == nil && i == t.active {
			mark = path.Base(msg.at)
			if strings.HasPrefix(mark, ".") && !p.browser.ShowsHidden() {
				cmds = append(cmds, p.act(actHidden))
			}
			if dir := path.Dir(msg.at); dir != msg.dir {
				cmds = append(cmds, p.enter(dir, mark))
				continue
			}
		}
		cmds = append(cmds, p.reload(mark))
	}
	if msg.err != nil {
		t.shell.Notify(kit.MessageError, t.changeReason(msg.err))
	}
	return tea.Batch(cmds...)
}

func (t *Tab) changeReason(err error) string {
	if errors.Is(err, fsys.ErrDeclined) {
		return t.text(textDeclined)
	}
	if errors.Is(err, fsys.ErrExist) || errors.Is(err, fs.ErrExist) {
		return t.text(textTakenMeanwhile)
	}
	return t.reason(err)
}
