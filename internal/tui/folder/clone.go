package folder

import (
	"context"
	"errors"
	"path"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/accounts"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actClone kit.ActionID = "folder.clone"

	fieldURL  kit.FieldID = "url"
	fieldHost kit.FieldID = "host"
	fieldOver kit.FieldID = "over"

	// lookTime bounds the look whether the target of a clone is free.
	lookTime = 20 * time.Second
)

func cloneActions() []tui.Action {
	clone := kit.Action{ID: actClone, Level: kit.LevelLetter, DefaultKeys: []string{"@"}, Help: textCloneRepo, Explain: textExplainClone, Pages: []string{string(Kind)}}
	return []tui.Action{{Action: clone, Command: "clone repository", Aliases: []string{"git clone"}, Does: kit.CommandDo,
		Ready: func(t tui.Tab) kit.TextID {
			switch p := t.(*Tab).here(); {
			case p.browser == nil:
				return textNotOpen
			case p.files.Can(fsys.WindowsNames) && !p.files.Can(fsys.CanRun):
				return tui.TextNotOnWindows
			}
			return ""
		},
		Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).here().askClone() }}}
}

// cloneForm is what the prompt for a clone knows beside its fields.
type cloneForm struct {
	pane *pane
	host string
	home string
	// files are those of host.
	files fsys.FS
	// seen is the text of the URL that source and the name come from. source keeps the credentials the field no
	// longer shows.
	seen   string
	source git.Source
	err    error
	// name is the one that came from the URL last.
	name string
	// taken is a target that is there already.
	taken string
	// urls are those of a repository from the list, by the words of store.CloneWays. With both of them the form offers the
	// choice, which is over.
	urls map[string]string
	over string
}

// askClone asks for a repository and clones it onto the host of the shown folder: with accounts at Git hosts from the
// list of theirs, else by its URL.
func (p *pane) askClone() tea.Cmd {
	if known := p.accounts(); len(known) > 0 {
		return p.askRepos(known)
	}
	return p.newClone().askURL("")
}

// accounts are the accounts at Git hosts. A file that cannot be read says why and gives none.
func (p *pane) accounts() []store.Account {
	if p.tab.opts.Accounts == nil {
		return nil
	}
	known, err := p.tab.opts.Accounts.Accounts()
	if err != nil {
		p.tab.shell.Notify(kit.MessageError, err.Error())
	}
	return known
}

func (p *pane) newClone() *cloneForm {
	return &cloneForm{pane: p, host: p.at.host, home: p.me.home, files: p.files, err: git.ErrSource}
}

func (c *cloneForm) askURL(url string) tea.Cmd {
	config, _, _ := c.pane.tab.opts.Projects.Files.Config.Load() // a file that cannot be read gives the defaults
	return c.ask(map[kit.FieldID]kit.FormValue{fieldURL: {Text: url}, fieldPath: {Text: config.CloneDir}, fieldOver: {Choice: kit.ChoiceID(c.over)}})
}

// askRepo fills the form in with r, over the way of the last choice where r has it.
func (c *cloneForm) askRepo(r accounts.Repo) tea.Cmd {
	c.urls = map[string]string{store.CloneWays[0]: r.SSH, store.CloneWays[1]: r.HTTPS}
	view, _, _ := c.pane.tab.opts.View.Load()
	for _, way := range append([]string{view.CloneOver}, store.CloneWays...) {
		if c.over == "" && c.urls[way] != "" {
			c.over = way
		}
	}
	return c.askURL(c.urls[c.over])
}

// choosesWay reports whether the repository has more than one URL.
func (c *cloneForm) choosesWay() bool {
	return !slices.ContainsFunc(store.CloneWays, func(way string) bool { return c.urls[way] == "" })
}

func (c *cloneForm) fields(values map[kit.FieldID]kit.FormValue) []kit.FormField {
	out := []kit.FormField{
		{ID: fieldURL, Kind: kit.FieldText, Label: textCloneURL, Hint: textCloneHint, Value: values[fieldURL]},
		{ID: fieldPath, Kind: kit.FieldPath, Label: textCloneDir, Value: values[fieldPath], Path: kit.PathSpec{Kind: kit.PathFiles}},
		{ID: fieldName, Kind: kit.FieldText, Label: textNameField, Value: values[fieldName]},
		{ID: fieldHost, Kind: kit.FieldReadOnly, Label: textCloneHost, Value: kit.FormValue{Text: kit.Escape(c.pane.tab.shell.HostName(c.host))}},
	}
	if !c.choosesWay() {
		return out
	}
	var ways []kit.Choice
	for _, way := range store.CloneWays {
		ways = append(ways, kit.Choice{ID: kit.ChoiceID(way), Text: strings.ToUpper(way)})
	}
	return slices.Insert(out, 1, kit.FormField{ID: fieldOver, Kind: kit.FieldChoice, Label: textCloneOver, Hint: textCloneOverHint, Choices: ways, Value: values[fieldOver]})
}

func (c *cloneForm) ask(values map[kit.FieldID]kit.FormValue) tea.Cmd {
	t := c.pane.tab
	known, from := map[string]fsys.FS{c.host: c.files}, fsys.Location{Host: c.host, Path: "/"}
	var button kit.FormButton
	if t.opts.Accounts != nil {
		button = kit.FormButton{Action: actRepos, Label: textRepos}
	}
	return t.shell.AskForm(tui.FormPrompt{
		Screen: "folder/clone", Title: textCloneTitle, Yes: textClone, Button: button,
		Other:  func() tea.Cmd { return c.pane.askRepos(c.pane.accounts()) },
		Fields: c.fields(values),
		Change: c.change,
		Offer: func(clipboard string, values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			if _, err := git.ParseSource(clipboard); err != nil || values[fieldURL].Text != "" {
				return nil
			}
			return map[kit.FieldID]string{fieldURL: strings.TrimSpace(clipboard)}
		},
		Check: c.check,
		Complete: func(ctx context.Context, load kit.PathLoad) kit.PathResult {
			return kit.PathResult{Token: load.Token, Entries: suggest(ctx, known, from, load.Typed)}
		},
		Done: c.look,
	})
}

// change follows the URL: the name comes from it until someone types another one, and credentials leave the screen.
func (c *cloneForm) change(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	typed, out := values[fieldURL].Text, map[kit.FieldID]string{}
	if over := string(values[fieldOver].Choice); c.choosesWay() && over != c.over {
		c.over, typed = over, c.urls[over]
		out[fieldURL] = typed
	}
	if typed == c.seen {
		return out
	}
	c.seen = typed
	source, err := git.ParseSource(typed)
	if c.err = err; err != nil {
		return out
	}
	c.source = source.WithLogin(c.source)
	if source.Login {
		out[fieldURL], c.seen = source.URL, source.URL
	}
	if now := values[fieldName].Text; now == c.name || now == "" {
		out[fieldName], c.name = source.Name, source.Name
	}
	return out
}

func (c *cloneForm) check(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	wrong := c.pane.wrongName(problemText(fileops.CheckName(values[fieldName].Text)))
	text := c.pane.tab.text
	switch {
	case c.err == nil:
	case errors.Is(c.err, git.ErrSourceExtra):
		wrong[fieldURL] = text(textCloneExtra)
	case errors.Is(c.err, git.ErrSourcePassword):
		wrong[fieldURL] = text(textClonePassword)
	default:
		wrong[fieldURL] = text(textCloneForms)
	}
	if store.CheckCloneDir(values[fieldPath].Text) != nil {
		wrong[fieldPath] = text(textCloneNoDir)
	}
	if c.taken != "" && c.target(values) == c.taken && wrong[fieldName] == "" {
		wrong[fieldName] = text(textTaken)
	}
	return wrong
}

func (c *cloneForm) target(values map[kit.FieldID]kit.FormValue) string {
	return path.Join(fsys.ExpandHome(c.home, values[fieldPath].Text), values[fieldName].Text)
}

// look starts the clone, or asks again where the target is taken.
func (c *cloneForm) look(values map[kit.FieldID]kit.FormValue) tea.Cmd {
	if c.choosesWay() {
		c.keepWay()
	}
	target := c.target(values)
	var err error
	return c.pane.tab.shell.Background(func() {
		ctx, stop := context.WithTimeout(fsys.OwnRights(context.Background()), lookTime)
		defer stop()
		_, err = c.files.Lstat(ctx, target)
	}, func() tea.Cmd {
		if err == nil {
			c.taken = target
			return c.ask(values)
		}
		// Any other error ends the job, which says why.
		c.pane.tab.clone(c.source, store.Place{Host: c.host, Home: c.home, Path: target})
		return nil
	})
}

func (c *cloneForm) keepWay() {
	t := c.pane.tab
	if err := t.opts.View.Update(func(v *store.FolderView) error { v.CloneOver = c.over; return nil }); err != nil {
		t.shell.Notify(kit.MessageError, err.Error())
	}
}

// clone starts the job. At its end the new project is pinned and opens.
func (t *Tab) clone(from git.Source, to store.Place) {
	opts, shell := t.opts, t.shell
	dir := fsys.Location{Host: to.Host, Path: path.Dir(to.Path)}
	opts.Jobs.Add(jobs.Spec{
		Title: func() string { return shell.Text().Lookup(textCloneJob, path.Base(to.Path), dir.String()) },
		Hosts: []string{to.Host},
		Run: func(ctx context.Context, p *jobs.Progress) error {
			p.Step("", 0)
			ctx, end := fsys.AsOne(ctx)
			defer end()
			files, err := opts.Connect(ctx, to.Host)
			if err != nil {
				return err
			}
			err = git.Clone(ctx, files, git.CloneSpec{From: from, Dir: dir.Path, Name: path.Base(to.Path), Progress: p.Step})
			var left *git.LeftoverError
			if errors.As(err, &left) {
				p.Fail(to.Path, left.Cause)
				p.Fail(left.Path, left.Err)
			}
			if errors.Is(err, fsys.ErrDeclined) {
				return errors.Join(jobs.ErrStopped, err)
			}
			if err == nil {
				p.Step("", 100)
			}
			return err
		},
		Ended: func(end jobs.Status) {
			if end.State != jobs.Done {
				return
			}
			err := opts.Projects.Pin(to, "")
			shell.Post(func() tea.Cmd {
				if err != nil {
					shell.Notify(kit.MessageError, err.Error())
				}
				return tea.Batch(shell.Tell(tui.FoldersChanged{Places: map[fsys.Location]bool{dir: true}}),
					shell.Open(tui.Target{Kind: Kind, Host: to.Host, Path: to.Path}, tui.InNewTab))
			})
		},
	})
}
