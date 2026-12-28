package folder

import (
	"context"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	actAttributes kit.ActionID = "folder.attributes"

	fieldBelow     kit.FieldID = "below"
	fieldUser      kit.FieldID = "user"
	fieldUserGroup kit.FieldID = "usergroup"

	choiceBelow kit.ChoiceID = "below"

	sectionOwner   kit.SectionID = "owner"
	sectionFolders kit.SectionID = "folders"
	sectionFiles   kit.SectionID = "files"
)

func attributeActions() []tui.Action {
	return []tui.Action{{
		Action:  kit.Action{ID: actAttributes, Level: kit.LevelLetter, DefaultKeys: []string{"a"}, Help: textAttributes, Explain: textExplainAttributes, Pages: []string{string(Kind)}},
		Command: "attributes", Aliases: []string{"permissions", "chmod", "chown"}, Does: kit.CommandDo, Priority: 7, OnEntry: tui.EachEntry,
		Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).askAttributes() },
		Ready: func(t tui.Tab) kit.TextID {
			p := t.(*Tab).here()
			if len(p.chosen()) == 0 {
				return p.unmarkedText(textNoEntry)
			}
			if !p.files.Can(fsys.CanRights) && !p.files.Can(fsys.CanSecurity) {
				return tui.TextNotOnWindows
			}
			return ""
		},
	}}
}

// owner is the field for the owner or the group.
type owner struct {
	field kit.FieldID
	known []fileops.Account
	// was is the name all entries share, empty where they differ, and typed the last one the field had.
	was, typed string
	// hidden is was while the change is about the content of folders as well.
	hidden string
}

// id is the number to set, -1 for the present one.
func (o *owner) id() (int, bool) {
	if o.typed == "" || o.typed == o.was {
		return -1, true
	}
	return fileops.FindAccount(o.known, o.typed)
}

// attributes is the open dialog.
type attributes struct {
	tab   *Tab
	host  string
	paths []string
	// modes are the rights of the chosen entries.
	folderModes, fileModes []fs.FileMode
	folders, files         rights
	user, group            owner
	below                  bool
}

// askAttributes looks at the chosen entries and the accounts of the host and then opens the dialog.
func (t *Tab) askAttributes() tea.Cmd {
	p := t.here()
	if p.files.Can(fsys.CanSecurity) {
		return t.askSecurity()
	}
	files, paths := p.files, p.chosen()
	a := &attributes{tab: t, host: p.at.host, folders: rights{prefix: "folder."}, files: rights{prefix: "file."},
		user: owner{field: fieldUser}, group: owner{field: fieldUserGroup}}
	known := map[string]fsys.Info{}
	for _, info := range p.infos {
		known[path.Join(p.at.dir, info.Name)] = info
	}
	var infos []fsys.Info
	var err error
	return t.shell.Background(func() {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		if infos, err = fileops.Look(ctx, files, paths, known); err == nil {
			all := fileops.ReadAccounts(ctx, files)
			a.user.known, a.group.known = all.Users, all.Groups
		}
	}, func() tea.Cmd {
		if err != nil {
			t.complain(err)
			return nil
		}
		return a.open(paths, infos)
	})
}

func (a *attributes) open(paths []string, infos []fsys.Info) tea.Cmd {
	var users, groups []string
	for i, info := range infos {
		switch {
		case info.Mode&fs.ModeSymlink != 0:
			continue
		case info.Mode.IsDir():
			a.folderModes = append(a.folderModes, info.Mode)
		default:
			a.fileModes = append(a.fileModes, info.Mode)
		}
		a.paths = append(a.paths, paths[i])
		users, groups = append(users, fileinfo.Owner(info)), append(groups, fileinfo.Group(info))
	}
	t := a.tab
	if len(a.paths) == 0 {
		t.shell.Notify(kit.MessageWarning, t.text(textOnlyLinks))
		return nil
	}
	a.user.was, a.group.was = same(users), same(groups)
	a.user.typed, a.group.typed = a.user.was, a.group.was
	a.look()
	form := tui.FormPrompt{Screen: "folder/attributes", Edits: true, Title: textAttributesTitle, Yes: textApply, Complete: a.complete, Follow: a.follow, Check: a.check, Note: a.notes, Done: a.done}
	account := func(o owner, label kit.TextID) kit.FormField {
		return kit.FormField{ID: o.field, Section: sectionOwner, Kind: kit.FieldPath, Label: label, Hint: textOwnerHint, Value: kit.FormValue{Text: o.was}, Path: kit.PathSpec{Kind: kit.PathFiles}}
	}
	if len(a.folderModes) > 0 {
		form.Fields = append(form.Fields, kit.FormField{ID: fieldBelow, Section: sectionOwner, Kind: kit.FieldMultiple, Label: textBelow, Hint: textBelowHint,
			Choices: []kit.Choice{{ID: choiceBelow, Label: textBelowChoice}}})
	}
	form.Sections = []kit.FormSection{{ID: sectionOwner, Title: textOwnerSection}}
	form.Fields = append(form.Fields, account(a.user, kit.TextFileColOwner), account(a.group, kit.TextFileColGroup))
	if len(a.folderModes) > 0 {
		form.Sections = append(form.Sections, kit.FormSection{ID: sectionFolders, Title: textFolderRights})
		form.Fields = append(form.Fields, a.folders.fields(sectionFolders)...)
	}
	form.Sections = append(form.Sections, kit.FormSection{ID: sectionFiles, Title: textFileRights})
	form.Fields = append(form.Fields, a.files.fields(sectionFiles)...)
	return t.shell.AskForm(form)
}

func same(names []string) string {
	if len(slices.Compact(slices.Clone(names))) == 1 {
		return names[0]
	}
	return ""
}

// look takes the rights as far as they are known. Nobody knows those of what lies below a folder.
func (a *attributes) look() {
	a.folders.look(a.folderModes)
	a.files.look(a.fileModes)
	if a.below {
		a.folders.unknown()
		a.files.unknown()
	}
}

func (a *attributes) follow(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]kit.FormValue {
	out := map[kit.FieldID]kit.FormValue{}
	for _, o := range []*owner{&a.user, &a.group} {
		o.typed = values[o.field].Text
	}
	if below := len(values[fieldBelow].Selected) > 0; below != a.below {
		a.turnBelow(below, out)
		return out
	}
	if len(a.folderModes) > 0 {
		a.folders.follow(values, out)
	}
	a.files.follow(values, out)
	return out
}

// turnBelow shows what is known of the entries the change is now about.
func (a *attributes) turnBelow(below bool, out map[kit.FieldID]kit.FormValue) {
	a.below = below
	a.look()
	sets := []*rights{&a.files}
	if len(a.folderModes) > 0 {
		sets = append(sets, &a.folders)
	}
	for _, r := range sets {
		r.octal = r.digits()
		out[r.field("octal")] = kit.FormValue{Text: r.octal}
		for _, g := range groups {
			out[r.field(g.id)] = r.ticks(g)
		}
	}
	for _, o := range []*owner{&a.user, &a.group} {
		o.turn(below, out)
	}
}

// turn empties the field for the content of folders, whose owners nobody knows, and fills it again. What the person has
// typed stays.
func (o *owner) turn(below bool, out map[kit.FieldID]kit.FormValue) {
	if o.typed != o.was {
		return
	}
	if below {
		o.was, o.hidden = "", o.was
	} else {
		o.was = o.hidden
	}
	o.typed = o.was
	out[o.field] = kit.FormValue{Text: o.was}
}

func (a *attributes) notes(map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	out := map[kit.FieldID]string{}
	a.folders.notes(a.tab.text, out)
	if a.below || len(a.fileModes) > 0 {
		a.files.notes(a.tab.text, out)
	}
	for _, o := range []owner{a.user, a.group} {
		if o.typed == "" {
			out[o.field] = a.tab.text(textOwnerStays)
		}
	}
	return out
}

func (a *attributes) check(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	wrong := map[kit.FieldID]string{}
	for _, r := range []rights{a.folders, a.files} {
		v, shown := values[r.field("octal")]
		if _, ok := readDigits(v.Text); shown && !ok {
			wrong[r.field("octal")] = a.tab.text(textBadOctal)
		}
	}
	for _, o := range []owner{a.user, a.group} {
		if _, ok := o.id(); !ok {
			wrong[o.field] = a.tab.text(textNoAccount)
		}
	}
	return wrong
}

// maxAccounts is how many names a field offers at once.
const maxAccounts = 50

func (a *attributes) complete(_ context.Context, load kit.PathLoad) kit.PathResult {
	known := a.user.known
	if load.Field == fieldUserGroup {
		known = a.group.known
	}
	out := kit.PathResult{Token: load.Token}
	for _, one := range known {
		if strings.HasPrefix(one.Name, load.Typed) && len(out.Entries) < maxAccounts {
			out.Entries = append(out.Entries, kit.Suggestion{Text: one.Name})
		}
	}
	return out
}

// done starts the job. For the content of folders it first says how many entries that are.
func (a *attributes) done(map[kit.FieldID]kit.FormValue) tea.Cmd {
	t := a.tab
	uid, _ := a.user.id()
	gid, _ := a.group.id()
	none := fileops.ModeChange{}
	if uid == -1 && gid == -1 && a.folders.change == none && a.files.change == none {
		t.shell.Notify(kit.MessageStatus, t.text(textNothingToChange))
		return nil
	}
	work := fileops.NewAttributes(fileops.AttributesSpec{Host: a.host, Paths: a.paths, Connect: t.opts.Connect, Below: a.below,
		Folders: a.folders.change, Files: a.files.change, UID: uid, GID: gid})
	if !a.below {
		a.start(work)
		return t.here().unselect()
	}
	var reach fileops.Reach
	var err error
	t.shell.Notify(kit.MessageStatus, t.text(textCounting))
	return t.shell.Background(func() { reach, err = work.Count(context.Background()) }, func() tea.Cmd {
		if err != nil {
			t.complain(err)
			return nil
		}
		details := a.summary()
		if reach.Closed > 0 {
			details = append(details, t.text(textUncounted, reach.Closed))
		}
		return t.shell.Confirm(tui.Prompt{Screen: "folder/below", Title: textAttributesTitle, Question: t.text(textAskBelow, reach.Folders+reach.Files),
			Consequence: t.text(textBelowThen, reach.Folders, reach.Files), Details: details, Yes: textApply}, func() tea.Cmd {
			a.start(work)
			return t.here().unselect()
		})
	})
}

// summary lists what changes.
func (a *attributes) summary() []string {
	t := a.tab
	var out []string
	for _, o := range []struct {
		owner
		label kit.TextID
	}{{a.user, kit.TextFileColOwner}, {a.group, kit.TextFileColGroup}} {
		if id, _ := o.id(); id != -1 {
			name := o.typed
			if name != strconv.Itoa(id) {
				name += " (" + strconv.Itoa(id) + ")"
			}
			out = append(out, t.text(o.label)+": "+name)
		}
	}
	for _, r := range []struct {
		rights
		label kit.TextID
	}{{a.folders, textFolderRights}, {a.files, textFileRights}} {
		if r.change != (fileops.ModeChange{}) {
			out = append(out, t.text(r.label)+": "+r.octal)
		}
	}
	return out
}

func (a *attributes) start(work *fileops.Attributes) {
	places := map[fsys.Location]bool{}
	for _, name := range a.paths {
		places[fsys.Location{Host: a.host, Path: path.Dir(name)}] = true
	}
	t, what := a.tab, namer(a.tab.shell, a.paths)
	t.start(jobs.Spec{Title: func() string { return t.text(textAttributesJob, what()) }, Hosts: []string{a.host}, Run: work.Run}, places)
}
