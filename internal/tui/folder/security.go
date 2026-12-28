package folder

import (
	"context"
	"maps"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	fieldMarks      kit.FieldID = "marks"
	fieldInherit    kit.FieldID = "inherit"
	fieldNewAccount kit.FieldID = "new.account"
	fieldNewRights  kit.FieldID = "new.rights"

	sectionAccess kit.SectionID = "access"
	sectionNew    kit.SectionID = "new"

	choiceOn      kit.ChoiceID = "on"
	choiceOffCopy kit.ChoiceID = "off.copy"
	choiceOffDrop kit.ChoiceID = "off.drop"

	// accountMark stands between several names in one field, as in the dialogs of Windows.
	accountMark = ";"
)

// usualAccounts are offered everywhere, under the names they have in the language of Windows: everybody, those logged
// in, the system, the administrators and the users.
var usualAccounts = []string{"S-1-1-0", "S-1-5-11", "S-1-5-18", "S-1-5-32-544", "S-1-5-32-545"}

// attributeMarks are the boxes for the attributes.
var attributeMarks = []struct {
	bit  fsys.Attributes
	name kit.TextID
}{{fsys.ReadOnly, fileinfo.TextReadOnly}, {fsys.HiddenEntry, fileinfo.TextAttrHidden}, {fsys.SystemEntry, fileinfo.TextAttrSystem}}

// inheritChoices are the ways to change what an entry takes over from its folder.
var inheritChoices = []kit.Choice{{ID: choiceOn, Label: textInheritOn}, {ID: choiceOffCopy, Label: textInheritCopy}, {ID: choiceOffDrop, Label: textInheritDrop}}

const allMarks = fsys.ReadOnly | fsys.HiddenEntry | fsys.SystemEntry

// marks are the attributes in the form.
type marks struct {
	// have are those every entry has, and mixed those only some have or nobody knows.
	have, mixed fsys.Attributes
	// set and clear are what the person has changed by now.
	set, clear fsys.Attributes
}

func (m *marks) look(all []fileops.Described) {
	m.have, m.mixed = allMarks, 0
	any := fsys.Attributes(0)
	for _, d := range all {
		m.have &= d.Security.Attributes
		any |= d.Security.Attributes
	}
	m.mixed = any &^ m.have
}

func (m *marks) ticks() kit.FormValue {
	var out kit.FormValue
	for _, one := range attributeMarks {
		if (m.have|m.set)&^m.clear&one.bit != 0 {
			out.Selected = append(out.Selected, kit.ChoiceID(one.name))
		}
	}
	return out
}

// follow takes the boxes the person has changed.
func (m *marks) follow(shown kit.FormValue) {
	was := m.ticks().Selected
	for _, one := range attributeMarks {
		id := kit.ChoiceID(one.name)
		switch on := slices.Contains(shown.Selected, id); {
		case on == slices.Contains(was, id):
		case on:
			m.set, m.clear = m.set|one.bit, m.clear&^one.bit
		default:
			m.set, m.clear = m.set&^one.bit, m.clear|one.bit
		}
	}
}

// names are those of some attributes.
func (m *marks) names(text kit.Translator, of fsys.Attributes) string {
	var out []string
	for _, one := range attributeMarks {
		if of&one.bit != 0 {
			out = append(out, text.Lookup(one.name))
		}
	}
	return strings.Join(out, ", ")
}

// security is the open dialog for what Windows keeps of the rights.
type security struct {
	tab     *Tab
	host    string
	files   fsys.FS
	paths   []string
	folders bool
	below   bool

	// marks are the attributes the change is about, and known those of the chosen entries alone.
	marks, known marks
	owner        owner
	// ownerSID is the owner all chosen entries share.
	ownerSID string
	rows     []aclRow
	// inherits says whether the chosen entries take over from their folder, open that some have no list.
	inherits kit.TextID
	open     bool
	inherit  kit.ChoiceID
	added    []string
	permit   kit.ChoiceID

	// names are the accounts by SID, and offered their names.
	names   map[string]string
	offered []string
	// found are the names the host was asked for.
	found map[string]foundAccount
}

// foundAccount is what the host says to a name. An account without a SID is none.
type foundAccount struct {
	fsys.Account
	err error
}

// askSecurity reads the rights of the chosen entries and then opens the dialog.
func (t *Tab) askSecurity() tea.Cmd {
	p := t.here()
	a := &security{tab: t, host: p.at.host, files: p.files, owner: owner{field: fieldUser}, inherit: choiceStay, permit: permits[0].id, found: map[string]foundAccount{}}
	paths := p.chosen()
	var all []fileops.Described
	var err error
	return t.shell.Background(func() {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		if all, a.names, err = fileops.Describe(ctx, a.files, paths); err != nil {
			return
		}
		offered := maps.Clone(a.names)
		usual, _ := a.files.Accounts(fsys.Quiet(ctx), usualAccounts) // without them fewer names are offered
		for _, one := range usual {
			offered[one.SID] = one.Name
		}
		a.offered = slices.Compact(slices.Sorted(maps.Values(offered)))
	}, func() tea.Cmd {
		for _, d := range all {
			if err == nil {
				err = d.Err
			}
		}
		if err != nil {
			t.complain(err)
			return nil
		}
		return a.show(paths, all)
	})
}

// take keeps what is known of the entries at paths, without links.
func (a *security) take(paths []string, all []fileops.Described) {
	var chosen []fileops.Described
	var owners, sids, inherits []string
	for i, d := range all {
		if d.Security.Link {
			continue
		}
		chosen, a.paths = append(chosen, d), append(a.paths, paths[i])
		owners, sids = append(owners, fileinfo.Account(a.names, d.Security.Owner)), append(sids, d.Security.Owner)
		a.folders, a.open = a.folders || d.Security.Folder, a.open || d.Security.Open
		is := textInheritIsOn
		if d.Security.Protected {
			is = textInheritIsOff
		}
		inherits = append(inherits, string(is))
	}
	if len(chosen) == 0 {
		return
	}
	a.marks.look(chosen)
	a.known = a.marks
	a.rows = aclRows(chosen)
	a.ownerSID = same(sids)
	if a.ownerSID != "" {
		a.owner.was = owners[0]
	}
	a.owner.typed = a.owner.was
	if a.inherits = kit.TextID(same(inherits)); a.inherits == "" {
		a.inherits = textInheritDiffers
	}
}

func (a *security) show(paths []string, all []fileops.Described) tea.Cmd {
	t := a.tab
	if a.take(paths, all); len(a.paths) == 0 {
		t.shell.Notify(kit.MessageWarning, t.text(textOnlyLinks))
		return nil
	}
	return t.shell.AskForm(tui.FormPrompt{Screen: "folder/security", Edits: true, Title: textAttributesTitle, Yes: textApply, Fields: a.fields(),
		Sections: []kit.FormSection{{ID: sectionOwner, Title: textOwnerMarks}, {ID: sectionAccess, Title: textAccess}, {ID: sectionNew, Title: textAddEntry}},
		Complete: a.complete, Follow: a.follow, Check: a.check, Settle: a.settle, Note: a.notes, Done: a.done})
}

func (a *security) fields() []kit.FormField {
	text := a.tab.shell.Text()
	var out []kit.FormField
	if a.folders {
		out = append(out, kit.FormField{ID: fieldBelow, Section: sectionOwner, Kind: kit.FieldMultiple, Label: textBelow, Hint: textBelowHint,
			Choices: []kit.Choice{{ID: choiceBelow, Label: textBelowChoice}}})
	}
	boxes := kit.FormField{ID: fieldMarks, Section: sectionOwner, Kind: kit.FieldMultiple, Label: fileinfo.TextAttributes, Value: a.marks.ticks()}
	for _, one := range attributeMarks {
		boxes.Choices = append(boxes.Choices, kit.Choice{ID: kit.ChoiceID(one.name), Label: one.name})
	}
	out = append(out, boxes,
		kit.FormField{ID: fieldUser, Section: sectionOwner, Kind: kit.FieldPath, Label: kit.TextFileColOwner, Hint: textAccountHint, Value: kit.FormValue{Text: a.owner.was}, Path: kit.PathSpec{Kind: kit.PathFiles}},
		kit.FormField{ID: fieldInherit, Section: sectionAccess, Kind: kit.FieldChoice, Label: textInherit, Hint: textInheritHint, Value: kit.FormValue{Choice: choiceStay},
			Choices: append([]kit.Choice{{ID: choiceStay, Label: a.inherits}}, inheritChoices...)})
	for i, r := range a.rows {
		out = append(out, r.field(i, text, a.names))
	}
	rights := kit.FormField{ID: fieldNewRights, Section: sectionNew, Kind: kit.FieldChoice, Label: kit.TextFileColRights, Hint: textNewRightsHint, Value: kit.FormValue{Choice: a.permit}}
	for _, p := range permits {
		rights.Choices = append(rights.Choices, kit.Choice{ID: p.id, Text: p.text(text)})
	}
	return append(out, kit.FormField{ID: fieldNewAccount, Section: sectionNew, Kind: kit.FieldPath, Label: textNewAccount, Hint: textNewAccountHint, Path: kit.PathSpec{Kind: kit.PathFiles}}, rights)
}

func (a *security) follow(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]kit.FormValue {
	out := map[kit.FieldID]kit.FormValue{}
	// After a change it is worth asking again for a name the host could not look up.
	maps.DeleteFunc(a.found, func(_ string, f foundAccount) bool { return f.err != nil })
	a.owner.typed, a.added = strings.TrimSpace(values[fieldUser].Text), accountsIn(values[fieldNewAccount].Text)
	a.inherit, a.permit = values[fieldInherit].Choice, values[fieldNewRights].Choice
	for i := range a.rows {
		a.rows[i].choice = values[rowField(i)].Choice
	}
	a.marks.follow(values[fieldMarks])
	if below := len(values[fieldBelow].Selected) > 0; below != a.below {
		a.below = below
		// Nobody knows what those in the folders have.
		if a.marks.have, a.marks.mixed = a.known.have, a.known.mixed; below {
			a.marks.have, a.marks.mixed = 0, allMarks
		}
		out[fieldMarks] = a.marks.ticks()
		a.owner.turn(below, out)
	}
	return out
}

// accountsIn are the names in a field that takes several.
func accountsIn(typed string) []string {
	var out []string
	for name := range strings.SplitSeq(typed, accountMark) {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

func (a *security) notes(map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	t, out := a.tab, map[kit.FieldID]string{}
	if mixed := a.marks.mixed &^ (a.marks.set | a.marks.clear); mixed != 0 {
		out[fieldMarks] = t.text(textMixed, a.marks.names(t.shell.Text(), mixed))
	}
	if a.owner.typed == "" {
		out[fieldUser] = t.text(textOwnerStays)
	}
	switch {
	case a.below && (a.inherit == choiceOffCopy || a.inherit == choiceOffDrop):
		out[fieldInherit] = t.text(textInheritChosen)
	case a.open:
		out[fieldInherit] = t.text(textListMissing)
	}
	for i, r := range a.rows {
		if r.choice == choiceStay {
			continue
		}
		// In full, since a narrow terminal may cut it in the field.
		out[rowField(i)] = t.text(textEntryWas, r.field(i, t.shell.Text(), a.names).Choices[0].Text)
		if _, set := permitOf(r.choice); r.some && set {
			out[rowField(i)] += " " + t.text(textAllGetIt)
		}
	}
	return out
}

func (a *security) check(map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
	wrong := map[kit.FieldID]string{}
	for _, name := range a.added {
		if reason := a.wrong(name); reason != "" {
			wrong[fieldNewAccount] = name + ": " + reason
			break
		}
	}
	if a.ownerSet() {
		if reason := a.wrong(a.owner.typed); reason != "" {
			wrong[fieldUser] = reason
		}
	}
	return wrong
}

// wrong says why name is no account, "" also while nobody knows.
func (a *security) wrong(name string) string {
	switch got, asked := a.found[name]; {
	case !asked:
		return ""
	case got.err != nil:
		return a.tab.brief(got.err)
	case got.SID == "":
		return a.tab.text(textNoAccount)
	}
	return ""
}

// ownerSet reports whether the person wants an owner. For what is in folders that may also be the one the chosen entries
// have already.
func (a *security) ownerSet() bool {
	return a.owner.typed != "" && (a.below || a.owner.typed != a.owner.was)
}

// settle asks the host for the typed names it was not asked for yet.
func (a *security) settle(map[kit.FieldID]kit.FormValue) (work, then func()) {
	names := slices.Clone(a.added)
	if a.ownerSet() {
		names = append(names, a.owner.typed)
	}
	names = slices.DeleteFunc(names, func(name string) bool { _, asked := a.found[name]; return asked })
	if len(names) == 0 {
		return nil, nil
	}
	got := map[string]foundAccount{}
	return func() {
		ctx, stop := context.WithTimeout(context.Background(), changeTime)
		defer stop()
		for _, name := range names {
			// One at a time, so that a failure is about the right name.
			found, err := a.files.Accounts(ctx, []string{name})
			if err != nil {
				got[name] = foundAccount{err: err}
				continue
			}
			got[name] = foundAccount{Account: found[0]}
		}
	}, func() { maps.Copy(a.found, got) }
}

func (a *security) complete(_ context.Context, load kit.PathLoad) kit.PathResult {
	out := kit.PathResult{Token: load.Token}
	before, typed := "", load.Typed
	if i := strings.LastIndex(typed, accountMark); i >= 0 && load.Field == fieldNewAccount {
		before, typed = typed[:i+1]+" ", typed[i+1:]
	}
	typed = strings.ToLower(strings.TrimSpace(typed))
	for _, name := range a.offered {
		lower := strings.ToLower(name)
		_, short, _ := strings.Cut(lower, `\`)
		if (strings.HasPrefix(lower, typed) || strings.HasPrefix(short, typed)) && len(out.Entries) < maxAccounts {
			out.Entries = append(out.Entries, kit.Suggestion{Text: before + name})
		}
	}
	return out
}

// change is what the person has set.
func (a *security) change() winacl.Change {
	// What all have or lack already is no change.
	c := winacl.Change{Set: a.marks.set &^ a.marks.have, Clear: a.marks.clear & (a.marks.have | a.marks.mixed)}
	if sid := a.found[a.owner.typed].SID; a.ownerSet() && (a.below || sid != a.ownerSID) {
		c.Owner = sid
	}
	c.Inherit = map[kit.ChoiceID]winacl.Inherit{choiceOn: winacl.On, choiceOffCopy: winacl.OffCopy, choiceOffDrop: winacl.OffDrop}[a.inherit]
	for _, r := range a.rows {
		r.change(&c)
	}
	if p, ok := permitOf(a.permit); ok {
		for _, name := range a.added {
			c.Add = append(c.Add, winacl.Entry{SID: a.found[name].SID, Deny: p.deny, Mask: p.level.Mask(p.deny), Scope: winacl.Everything})
		}
	}
	return c
}

// done finds out what the change does and starts the job. For the content of folders it first says how many entries
// that are, and where the person would shut themselves out it asks on its own.
func (a *security) done(map[kit.FieldID]kit.FormValue) tea.Cmd {
	t, change := a.tab, a.change()
	if change.Set|change.Clear == 0 && change.Owner == "" && !change.List() {
		t.shell.Notify(kit.MessageStatus, t.text(textNothingToChange))
		return nil
	}
	work := fileops.NewSecurityChange(fileops.SecuritySpec{Host: a.host, Paths: a.paths, Connect: t.opts.Connect, Below: a.below, Change: change, Journal: t.opts.Journal})
	start := func() tea.Cmd {
		a.start(work)
		return t.here().unselect()
	}
	var effect fileops.SecurityEffect
	var err error
	t.shell.Notify(kit.MessageStatus, t.text(textCounting))
	return t.shell.Background(func() { effect, err = work.Check(context.Background()) }, func() tea.Cmd {
		if err != nil {
			t.complain(err)
			return nil
		}
		next := start
		if effect.Losing > 0 {
			next = func() tea.Cmd { return a.askLosing(effect, start) }
		}
		if !a.below {
			return next()
		}
		reach := effect.Reach
		details := a.summary(change)
		if reach.Closed > 0 {
			details = append(details, t.text(textUncounted, reach.Closed))
		}
		return t.shell.Confirm(tui.Prompt{Screen: "folder/below", Title: textAttributesTitle, Question: t.text(textAskBelow, reach.Folders+reach.Files),
			Consequence: t.text(textBelowThenUndo, reach.Folders, reach.Files), Details: details, Yes: textApply}, next)
	})
}

// askLosing asks before the person takes rights away from themselves.
func (a *security) askLosing(effect fileops.SecurityEffect, yes func() tea.Cmd) tea.Cmd {
	t := a.tab
	return t.shell.Confirm(tui.Prompt{Screen: "folder/losing", Title: textLosingTitle, Question: t.text(textLosing, effect.Losing),
		Consequence: t.text(textLosingThen), Details: []string{t.text(textLosingFirst, fsys.Location{Host: a.host, Path: effect.Lost}.String())},
		Yes: textLosingYes, Danger: true}, yes)
}

// summary lists what changes.
func (a *security) summary(c winacl.Change) []string {
	t, text := a.tab, a.tab.shell.Text()
	var out []string
	line := func(label kit.TextID, value string) { out = append(out, t.text(label)+": "+value) }
	if c.Set != 0 {
		line(textMarksSet, a.marks.names(text, c.Set))
	}
	if c.Clear != 0 {
		line(textMarksClear, a.marks.names(text, c.Clear))
	}
	if c.Owner != "" {
		line(kit.TextFileColOwner, a.found[a.owner.typed].Name)
	}
	for _, one := range inheritChoices {
		if one.ID == a.inherit {
			line(textInherit, t.text(one.Label))
		}
	}
	for i, r := range a.rows {
		for _, one := range r.field(i, text, a.names).Choices[1:] {
			if one.ID == r.choice {
				line(textOwnEntry, one.Text)
			}
		}
	}
	if p, ok := permitOf(a.permit); ok {
		for _, name := range a.added {
			line(textAddEntry, p.text(text)+": "+a.found[name].Name)
		}
	}
	return out
}

func (a *security) start(work *fileops.SecurityChange) {
	places := map[fsys.Location]bool{}
	for _, name := range a.paths {
		// What lies in a folder may take the new rights over.
		places[fsys.Location{Host: a.host, Path: path.Dir(name)}], places[fsys.Location{Host: a.host, Path: name}] = true, true
	}
	t, what := a.tab, namer(a.tab.shell, a.paths)
	t.start(jobs.Spec{Title: func() string { return t.text(textAttributesJob, what()) }, Hosts: []string{a.host}, Run: work.Run}, places)
}
