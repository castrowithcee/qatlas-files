package commands

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	"github.com/castrowithcee/qatlas-kit/snippets"
	"github.com/castrowithcee/qatlas-kit/snippets/snippetpick"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actSnippets kit.ActionID = "command.snippets"
	// actCancel refuses the question of a snippet that asks first.
	actCancel kit.ActionID = "snippets.cancel"
)

// noName matches no file name, since none holds a NUL.
const noName = "\x00"

func cancelKey() kit.Action {
	return kit.Action{ID: actCancel, Level: kit.LevelConfirm, DefaultKeys: []string{"n"}, Help: textNo, Explain: textExplainNo}
}

// withPicker adds the texts of the snippet picker and its form.
func withPicker(texts i18n.Catalogs[kit.TextID]) i18n.Catalogs[kit.TextID] {
	for lang, more := range snippetpick.Catalog() {
		maps.Copy(texts[lang], more)
	}
	return texts
}

// load reads the collection.
func (a *area) load() ([]snippets.Snippet, error) {
	if a.Snippets == nil {
		return nil, nil
	}
	file, err := a.Snippets()
	if err != nil {
		return nil, err
	}
	all, _, err := file.Load()
	return all, err
}

// fitting gives a snippet whose pattern not every entry matches one that nothing matches, so that the picker leaves it
// out and still knows that there are snippets. A pattern that is invalid stays for the picker to count.
func fitting(all []snippets.Snippet, entries []string) []snippets.Snippet {
	out := slices.Clone(all)
	for i, s := range out {
		if _, err := path.Match(s.Files, ""); s.Files == "" || err != nil {
			continue
		}
		if len(entries) == 0 || slices.ContainsFunc(entries, func(e string) bool {
			hit, _ := path.Match(s.Files, e[strings.LastIndexAny(e, `/\`)+1:])
			return !hit
		}) {
			out[i].Files = noName
		}
	}
	return out
}

// shellOf is the shell that runs the snippets at at.
func shellOf(at tui.Workplace) string {
	if at.Windows {
		return snippets.ShellPowerShell
	}
	return snippets.ShellSh
}

// offered reports whether the list of the picker for shell holds s, which went through fitting.
func offered(s snippets.Snippet, shell string) bool {
	_, pattern := path.Match(s.Files, "")
	_, _, placeholders := snippets.PlaceholdersFor(s.Shell, s.Command)
	return s.ShellOf() == shell && s.Files != noName && pattern == nil && placeholders == nil
}

// list shows the snippets for the folder of t.
func (a *area) list(t tui.Tab) tea.Cmd {
	all, err := a.load()
	return a.pick(t, all, err, "")
}

// entries are the snippets for the command search.
func (a *area) entries(t tui.Tab) []tui.Entry {
	at, ok := workplace(t)
	if !ok {
		return nil
	}
	all, err := a.load()
	if err != nil {
		return nil
	}
	var out []tui.Entry
	for _, s := range fitting(all, at.Selected) {
		if offered(s, shellOf(at)) {
			out = append(out, tui.Entry{Of: actSnippets, Name: s.Name, Description: textExplainSnippet, Args: []any{s.Name, s.Command},
				Run: func(t tui.Tab) tea.Cmd { return a.pick(t, all, nil, s.Name) }})
		}
	}
	return out
}

// marked names the key of a snippet among its tags, in the copy the picker gets.
func (a *area) marked(all []snippets.Snippet) []snippets.Snippet {
	for i, s := range all {
		if key := a.keyOf[s.Name]; key != "" {
			all[i].Tags = append(slices.Clone(s.Tags), a.text(textKeyTag, a.shell.Keys(tui.FormPage).KeyNameLabel(key)))
		}
	}
	return all
}

// pick shows the picker for the folder of t. With the name of a snippet it takes that at once, as a choice in the list
// would, and the window opens only for what the snippet asks.
func (a *area) pick(t tui.Tab, all []snippets.Snippet, loadErr error, name string) tea.Cmd {
	at, _ := workplace(t)
	keys := tui.ListKeys()
	keys.Search = ""
	entries := at.Selected
	if at.Windows {
		// What the picker shows and hands to PowerShell is the way Windows writes a path.
		entries = nil
		for _, e := range at.Selected {
			entries = append(entries, fsys.Native("", e))
		}
	}
	picker, err := snippetpick.New(snippetpick.Spec{
		Keys:     snippetpick.Keys{List: keys, Confirm: tui.ActConfirm, Cancel: actCancel},
		Snippets: a.marked(fitting(all, entries)), Err: loadErr, Entries: entries, Save: kit.ActionSave, Shell: shellOf(at),
	}, a.shell.Keys(tui.FormPage), a.shell.Text())
	if err != nil {
		a.shell.Notify(kit.MessageError, err.Error())
		return nil
	}
	run := func() tea.Cmd {
		r, _ := picker.Result()
		call := command.Sh(r.Script, r.Args)
		if at.Windows {
			var err error
			if call, err = command.PowerShellSnippet(r.Snippet.Command, r.Values); err != nil {
				why := err.Error()
				if errors.Is(err, command.ErrTooMany) {
					why = a.text(textTooMany)
				}
				a.shell.Notify(kit.MessageError, why)
				return nil
			}
		}
		a.next = job{host: at.Host, dir: at.Dir, title: r.Snippet.Name, line: r.Line, call: call}
		return a.start(at)
	}
	if name != "" {
		// The first click marks the row, the second takes it.
		for range 2 {
			if !picker.Done() {
				picker.Click(kit.MouseResult{Handled: true, Zone: kit.ZoneRows, Item: name})
			}
		}
		if picker.Done() {
			return run()
		}
	}
	a.shell.Show(tui.Window{Screen: "snippets", Part: picker, Answer: func(_ kit.ActionID, close func()) tea.Cmd {
		close()
		if picker.Done() {
			return run()
		}
		return nil
	}})
	return nil
}

// save shows the form that saves line as a snippet for shell. The form writes into a draft of its own, so that a name in use
// can be replaced after a question, which the form itself refuses.
func (a *area) save(line, shell string) tea.Cmd {
	draft, drop, err := a.Draft()
	var form *snippetpick.SaveForm
	if err == nil {
		form, err = snippetpick.NewSaveForm(snippetpick.SaveSpec{Keys: tui.FormKeys(), File: draft, Command: line, Shell: shell, Tool: tool},
			a.shell.Keys(tui.FormPage), a.shell.Text())
		if err != nil {
			drop()
		}
	}
	if err != nil {
		a.shell.Notify(kit.MessageError, a.text(textNotSavedWhy, err.Error()))
		return nil
	}
	a.shell.Show(tui.Window{Screen: "snippets/save", Part: form, Answer: func(act kit.ActionID, close func()) tea.Cmd {
		done := func() { close(); drop() }
		if act != kit.ActionSave {
			done()
			return nil
		}
		s, _ := form.Saved()
		if err := a.Forget(draft); err != nil {
			a.shell.Notify(kit.MessageError, a.text(textNotSavedWhy, err.Error()))
			return nil
		}
		if key := normalKey(s.Keys[tool]); key != "" {
			if why := a.keyProblem(s.Name, s.ShellOf(), key); why != "" {
				return a.notSaved(why)
			}
			s.Keys[tool] = key
		}
		return a.keep(s, done)
	}})
	return nil
}

// notSaved says why over the form, which stays open.
func (a *area) notSaved(why string) tea.Cmd {
	// A notification would be hidden where the form fills the screen.
	return a.shell.Confirm(tui.Prompt{Screen: "snippets/save", Title: textNotSavedTitle, Question: a.text(textNotSaved),
		Details: []string{why}, Notice: true}, func() tea.Cmd { return nil })
}

// keep writes s into the collection and runs done once it is there. Where the name is in use, it asks first.
func (a *area) keep(s snippets.Snippet, done func()) tea.Cmd {
	write := func(op snippets.Op) error {
		file, err := a.Snippets()
		if err != nil {
			return err
		}
		return file.Apply(op)
	}
	finish := func(err error) tea.Cmd {
		if err != nil {
			return a.notSaved(err.Error())
		}
		done()
		if all, err := a.load(); err == nil {
			a.assign(all)
		}
		a.shell.Notify(kit.MessageStatus, a.text(textSaved, s.Name))
		return nil
	}
	err := write(snippets.Add(s))
	if !errors.Is(err, snippets.ErrExists) {
		return finish(err)
	}
	return a.shell.Confirm(tui.Prompt{Screen: "snippets/save", Title: textReplaceTitle, Question: a.text(textReplaceAsk, s.Name),
		Consequence: a.text(textReplaceThen), Yes: textReplaceYes, Danger: true},
		func() tea.Cmd {
			return finish(write(snippets.Change(s.Name, func(old *snippets.Snippet) error {
				// The keys of other tools are not in the form.
				keys := maps.Clone(old.Keys)
				delete(keys, tool)
				if len(s.Keys) > 0 {
					if keys == nil {
						keys = map[string]string{}
					}
					maps.Copy(keys, s.Keys)
				}
				*old = s
				old.Keys = keys
				return nil
			})))
		})
}
