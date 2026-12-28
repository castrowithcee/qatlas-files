package folder

import (
	"slices"
	"strconv"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	choiceStay   kit.ChoiceID = "stay"
	choiceRemove kit.ChoiceID = "remove"
)

// permit is a choice of what an account may or may not do.
type permit struct {
	id    kit.ChoiceID
	deny  bool
	level winacl.Level
}

var permits = []permit{{"allow.read", false, winacl.Read}, {"allow.modify", false, winacl.Modify}, {"allow.full", false, winacl.Full},
	{"deny.read", true, winacl.Read}, {"deny.modify", true, winacl.Modify}, {"deny.full", true, winacl.Full}}

func permitOf(id kit.ChoiceID) (permit, bool) {
	i := slices.IndexFunc(permits, func(p permit) bool { return p.id == id })
	if i < 0 {
		return permit{}, false
	}
	return permits[i], true
}

func (p permit) is(e winacl.Entry) bool { return !e.Other && e.Deny == p.deny && e.Level() == p.level }

func (p permit) text(text kit.Translator) string {
	verb := textAllowLevel
	if p.deny {
		verb = textDenyLevel
	}
	return text.Lookup(verb, fileinfo.Level(text, p.level))
}

// aclRow is a line of the form: an entry of an access list, once for all chosen entries that have it.
type aclRow struct {
	winacl.Entry
	// some says that not all of them have it, and file that only files do, whose entries have no scope.
	some, file bool
	choice     kit.ChoiceID
}

// aclRows are the entries of all lists, those of their own first.
func aclRows(all []fileops.Described) []aclRow {
	var out []aclRow
	var have []int
	// The entry of a file goes with that of a folder, which says more.
	for _, folders := range []bool{true, false} {
		for _, d := range all {
			if d.Security.Folder != folders {
				continue
			}
			seen := map[int]bool{}
			for _, e := range d.Entries {
				known := false
				for i, r := range out {
					if r.Alike(e) && r.Inherited == e.Inherited && (r.Scope == e.Scope || !folders) {
						known, seen[i] = true, true
					}
				}
				if !known {
					seen[len(out)] = true
					out, have = append(out, aclRow{Entry: e, file: !folders, choice: choiceStay}), append(have, 0)
				}
			}
			for i := range seen {
				have[i]++
			}
		}
	}
	for i := range out {
		out[i].some = have[i] < len(all)
	}
	slices.SortStableFunc(out, func(a, b aclRow) int { return origin(a) - origin(b) })
	return out
}

func origin(r aclRow) int {
	if r.Inherited {
		return 1
	}
	return 0
}

func rowField(i int) kit.FieldID { return kit.FieldID("entry." + strconv.Itoa(i)) }

// field is the line of r. One that comes from the folder has nothing to choose.
func (r aclRow) field(i int, text kit.Translator, names map[string]string) kit.FormField {
	tail := ": " + fileinfo.Account(names, r.SID) + r.reach(text)
	stay := permit{deny: r.Deny, level: r.Level()}.text(text) + tail
	if r.some {
		stay += ", " + text.Lookup(textOnlySome)
	}
	f := kit.FormField{ID: rowField(i), Section: sectionAccess, Kind: kit.FieldChoice, Label: textOwnEntry, Hint: textOwnEntryHint,
		Value: kit.FormValue{Choice: r.choice}, Choices: []kit.Choice{{ID: choiceStay, Text: stay}}}
	switch {
	case r.Inherited:
		f.Label, f.Hint = textInheritedEntry, textInheritedHint
		return f
	case r.Level() == winacl.Special:
		f.Hint = textSpecialHint
	}
	// A list names only accounts, which an entry of an unknown kind may lack.
	for _, p := range permits {
		if r.SID != "" && (r.some || !p.is(r.Entry)) {
			f.Choices = append(f.Choices, kit.Choice{ID: p.id, Text: p.text(text) + tail})
		}
	}
	f.Choices = append(f.Choices, kit.Choice{ID: choiceRemove, Text: text.Lookup(textRemoveEntry) + tail})
	return f
}

// reach says what an entry of a folder is for, where that is not everything.
func (r aclRow) reach(text kit.Translator) string {
	id := kit.TextID("")
	switch {
	case r.file || r.Scope == winacl.Everything:
		return ""
	case r.Scope&winacl.Everything == 0:
		id = textOnlyHere
	case r.Scope&winacl.NotHere != 0:
		id = textOnlyInside
	default:
		id = textPartly
	}
	return " (" + text.Lookup(id) + ")"
}

// change adds what the person chose for r to c.
func (r aclRow) change(c *winacl.Change) {
	if r.Inherited || r.choice == choiceStay {
		return
	}
	p, replaced := permitOf(r.choice)
	if replaced && p.is(r.Entry) {
		// The others get it as well.
		c.Add = append(c.Add, winacl.Entry{SID: r.SID, Deny: r.Deny, Mask: r.Mask, Scope: r.scope()})
		return
	}
	c.Remove = append(c.Remove, r.Entry)
	if replaced {
		c.Add = append(c.Add, winacl.Entry{SID: r.SID, Deny: p.deny, Mask: p.level.Mask(p.deny), Scope: r.scope()})
	}
}

// scope is what a new entry in place of r is for.
func (r aclRow) scope() winacl.Scope {
	if r.file {
		return winacl.Everything
	}
	return r.Scope
}
