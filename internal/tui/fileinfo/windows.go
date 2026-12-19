package fileinfo

import (
	"strings"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
)

// What Windows keeps about who may do what with an entry: the shared way to write levels, accounts and attributes, for
// the list, the details and the form.
const (
	textAccessNone     kit.TextID = "file.access.none"
	textLevelRead      kit.TextID = "file.access.read"
	textLevelModify    kit.TextID = "file.access.modify"
	textLevelFull      kit.TextID = "file.access.full"
	textLevelSpecial   kit.TextID = "file.access.special"
	textUnknown        kit.TextID = "file.access.unknown"
	TextAttrHidden     kit.TextID = "file.attr.hidden"
	TextAttrSystem     kit.TextID = "file.attr.system"
	TextAttributes     kit.TextID = "file.attributes"
	textAccessList     kit.TextID = "file.acl"
	textAllow          kit.TextID = "file.acl.allow"
	textDeny           kit.TextID = "file.acl.deny"
	textInherited      kit.TextID = "file.acl.inherited"
	textOwn            kit.TextID = "file.acl.own"
	textInheritance    kit.TextID = "file.acl.inheritance"
	textInheritanceOn  kit.TextID = "file.acl.inheritance.on"
	textInheritanceOff kit.TextID = "file.acl.inheritance.off"
	textNoList         kit.TextID = "file.acl.open"
)

func accessTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textAccessNone:     "none",
			textLevelRead:      "read",
			textLevelModify:    "modify",
			textLevelFull:      "full",
			textLevelSpecial:   "special",
			textUnknown:        "unknown",
			TextAttrHidden:     "hidden",
			TextAttrSystem:     "system",
			TextAttributes:     "Attributes",
			textAccessList:     "Access",
			textAllow:          "allow",
			textDeny:           "deny",
			textInherited:      "inherited",
			textOwn:            "own",
			textInheritance:    "Inherits",
			textInheritanceOn:  "yes, from the folder",
			textInheritanceOff: "no",
			textNoList:         "no list, so everybody may do everything",
		},
		i18n.German: {
			textAccessNone:     "keine",
			textLevelRead:      "Lesen",
			textLevelModify:    "Ändern",
			textLevelFull:      "Vollzugriff",
			textLevelSpecial:   "eigene",
			textUnknown:        "unbekannt",
			TextAttrHidden:     "versteckt",
			TextAttrSystem:     "System",
			TextAttributes:     "Attribute",
			textAccessList:     "Zugriff",
			textAllow:          "erlauben",
			textDeny:           "verweigern",
			textInherited:      "geerbt",
			textOwn:            "eigen",
			textInheritance:    "Vererbung",
			textInheritanceOn:  "ja, vom Ordner",
			textInheritanceOff: "nein",
			textNoList:         "keine Liste, also darf jeder alles",
		},
	}
}

// Level is the name of a level of rights.
func Level(text kit.Translator, l winacl.Level) string {
	switch l {
	case winacl.Read:
		return text.Lookup(textLevelRead)
	case winacl.Modify:
		return text.Lookup(textLevelModify)
	case winacl.Full:
		return text.Lookup(textLevelFull)
	}
	return text.Lookup(textLevelSpecial)
}

// Access says in a word what a set of rights, as fileops.Described has it, allows.
func Access(text kit.Translator, mask uint32) string {
	if mask == 0 {
		return text.Lookup(textAccessNone)
	}
	return Level(text, winacl.LevelOf(mask))
}

// Account is the name of an account, its SID where nobody knows a name, and "?" for none.
func Account(names map[string]string, sid string) string {
	switch {
	case names[sid] != "":
		return names[sid]
	case sid == "":
		return "?"
	}
	return sid
}

// AttributeLetters writes the attributes in three places, as in "R-S" for read-only and system.
func AttributeLetters(a fsys.Attributes) string {
	out := []byte("---")
	for i, set := range []fsys.Attributes{fsys.ReadOnly, fsys.HiddenEntry, fsys.SystemEntry} {
		if a&set != 0 {
			out[i] = "RHS"[i]
		}
	}
	return string(out)
}

// AttributeWords names the attributes, "-" for none.
func AttributeWords(text kit.Translator, a fsys.Attributes) string {
	var out []string
	for _, w := range []struct {
		set fsys.Attributes
		id  kit.TextID
	}{{fsys.ReadOnly, TextReadOnly}, {fsys.HiddenEntry, TextAttrHidden}, {fsys.SystemEntry, TextAttrSystem}} {
		if a&w.set != 0 {
			out = append(out, text.Lookup(w.id))
		}
	}
	if len(out) == 0 {
		return "-"
	}
	return strings.Join(out, ", ")
}

// RightsCell is what the list shows in the place of the permissions: the attributes, and what the user may do once it
// is known. d is nil while it is not, and "?" stands for rights nobody could read.
func RightsCell(text kit.Translator, info fsys.Info, d *fileops.Described) string {
	out := AttributeLetters(info.Attributes)
	switch {
	case d == nil:
	case d.Err != nil:
		out += " ?"
	default:
		out += " " + Access(text, d.Access)
	}
	return out
}

// OwnerCell is what the list shows in the place of the owner: "" while it is not known.
func OwnerCell(d *fileops.Described, names map[string]string) string {
	switch {
	case d == nil:
		return ""
	case d.Err != nil:
		return "?"
	}
	return Account(names, d.Security.Owner)
}

// EntryText writes an entry of an access list in one line, such as "allow HOST\me: modify, inherited".
func EntryText(text kit.Translator, names map[string]string, e winacl.Entry) string {
	verb, origin := textAllow, textOwn
	if e.Deny {
		verb = textDeny
	}
	if e.Inherited {
		origin = textInherited
	}
	who := Account(names, e.SID)
	return text.Lookup(verb) + " " + who + ": " + Level(text, e.Level()) + ", " + text.Lookup(origin)
}

// Details are the facts about the rights of an entry on Windows. d is nil while they are not read yet.
func Details(text kit.Translator, info fsys.Info, d *fileops.Described, names map[string]string) []Fact {
	out := []Fact{{TextAttributes, AttributeWords(text, info.Attributes)}}
	switch {
	case d == nil:
		return out
	case d.Err != nil:
		return append(out, Fact{kit.TextFileColRights, text.Lookup(textUnknown)})
	}
	out = append(out, Fact{kit.TextFileColOwner, Account(names, d.Security.Owner)}, Fact{kit.TextFileColRights, Access(text, d.Access)})
	inherits := textInheritanceOn
	if d.Security.Protected {
		inherits = textInheritanceOff
	}
	out = append(out, Fact{textInheritance, text.Lookup(inherits)})
	if d.Security.Open {
		return append(out, Fact{textAccessList, text.Lookup(textNoList)})
	}
	label := textAccessList
	for _, e := range d.Entries {
		out = append(out, Fact{label, EntryText(text, names, e)})
		label = ""
	}
	return out
}
