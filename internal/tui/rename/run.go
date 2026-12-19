package rename

import (
	"context"
	"errors"
	"path"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/folder"
)

// pairs are the old and the new names, with their folders where there are several.
func (t *Tab) pairs(names []fileops.NewName) []string {
	in := map[string]string{}
	for i, name := range t.folders {
		in[t.paths[i]] = name
	}
	var out []string
	for _, n := range names {
		out = append(out, in[n.Path]+path.Base(n.Path)+" -> "+n.Name)
	}
	return out
}

// preview shows every new name and renames after a yes.
func (t *Tab) preview(msg checked) tea.Cmd {
	names := renamed(msg.names)
	return t.shell.Confirm(tui.Prompt{Screen: "rename/preview", Title: textTitle, Question: t.say(textAsk, len(names)), Consequence: t.say(textThen),
		Details: t.pairs(names), Yes: kit.TextKeyRename}, func() tea.Cmd {
		t.start(msg.work, names)
		_, cmd := t.shell.Swap(t, t.from)
		return tea.Batch(cmd, t.started())
	})
}

func (t *Tab) start(work *fileops.Renaming, names []fileops.NewName) {
	places := map[fsys.Location]bool{}
	for _, n := range names {
		places[fsys.Location{Host: t.host, Path: path.Dir(n.Path)}] = true
	}
	t.opts.Jobs.Add(jobs.Spec{Title: func() string { return t.say(textJob, len(names)) }, Hosts: []string{t.host}, Run: work.Run, Ended: func(s jobs.Status) {
		t.shell.Post(func() tea.Cmd { return t.shell.Tell(tui.FoldersChanged{Places: places}) })
		if done := t.pairs(work.Done()); s.State == jobs.Failed || len(s.Failures) > 0 || s.State == jobs.Stopped && len(done) > 0 {
			go t.tell(s, done)
		}
	}})
}

// tell names what did not get its name, and what did.
func (t *Tab) tell(s jobs.Status, done []string) {
	p := tui.Prompt{Screen: "rename/failed", Title: textFailedTitle, Question: t.say(textFailed), Notice: true}
	for _, f := range s.Failures {
		p.Details = append(p.Details, f.Path+": "+t.why(f.Err))
	}
	if s.Err != nil && len(s.Failures) == 0 {
		p.Details = append(p.Details, t.why(s.Err))
	}
	p.Details = append(p.Details, t.say(textDone, len(done)))
	p.Details = append(p.Details, done...)
	_, _ = t.shell.Ask(context.Background(), p)
}

func (t *Tab) why(err error) string {
	switch {
	case errors.Is(err, fsys.ErrChanged):
		return t.say(textChanged)
	case errors.Is(err, fsys.ErrExist):
		return t.say(folder.ProblemText(fileops.Taken))
	}
	return t.reason(err)
}
