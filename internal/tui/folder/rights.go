package folder

import (
	"io/fs"
	"slices"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
)

// group is one digit of the octal value: the bits of its three places, the highest first, and their names.
type group struct {
	id    string
	label kit.TextID
	bits  [3]fs.FileMode
	names [3]kit.TextID
}

var rwx = [3]kit.TextID{textRead, textWrite, textExecute}

var groups = [4]group{
	{"special", textSpecialBits, [3]fs.FileMode{fs.ModeSetuid, fs.ModeSetgid, fs.ModeSticky}, [3]kit.TextID{textSetuid, textSetgid, textSticky}},
	{"owner", kit.TextFileColOwner, [3]fs.FileMode{0o400, 0o200, 0o100}, rwx},
	{"group", kit.TextFileColGroup, [3]fs.FileMode{0o040, 0o020, 0o010}, rwx},
	{"others", textOthers, [3]fs.FileMode{0o004, 0o002, 0o001}, rwx},
}

func (g group) all() fs.FileMode { return g.bits[0] | g.bits[1] | g.bits[2] }

// rights are the boxes and the octal value for the rights of folders or of files, which follow each other.
type rights struct {
	// prefix begins the names of the fields.
	prefix string
	// have are the bits every entry has, and mixed those only some have or nobody knows.
	have, mixed fs.FileMode
	// change is what the person has set by now.
	change fileops.ModeChange
	// octal is the value shown last, always four digits.
	octal string
}

// look takes the rights of some entries.
func (r *rights) look(modes []fs.FileMode) {
	r.have, r.mixed = fileops.Rights, 0
	if len(modes) == 0 {
		r.unknown()
		return
	}
	any := fs.FileMode(0)
	for _, m := range modes {
		r.have &= m
		any |= m & fileops.Rights
	}
	r.mixed = any &^ r.have
}

func (r *rights) unknown() { r.have, r.mixed = 0, fileops.Rights }

func (r *rights) field(name string) kit.FieldID { return kit.FieldID(r.prefix + name) }

// open are the bits nobody knows and the person has not set.
func (r *rights) open() fs.FileMode { return r.mixed &^ (r.change.Set | r.change.Clear) }

// now is the value as far as it is known.
func (r *rights) now() fs.FileMode { return r.change.Of(r.have) }

func (r *rights) put(bits fs.FileMode, on bool) {
	if on {
		r.change.Set, r.change.Clear = r.change.Set|bits, r.change.Clear&^bits
	} else {
		r.change.Set, r.change.Clear = r.change.Set&^bits, r.change.Clear|bits
	}
}

// digits is the octal value with "?" for a digit that is not known in full.
func (r *rights) digits() string {
	out := make([]byte, 0, len(groups))
	for _, g := range groups {
		digit := byte('0')
		for i, bit := range g.bits {
			if r.now()&bit != 0 {
				digit += 4 >> i
			}
		}
		if r.open()&g.all() != 0 {
			digit = '?'
		}
		out = append(out, digit)
	}
	return string(out)
}

// readDigits returns typed with four digits.
func readDigits(typed string) (string, bool) {
	if len(typed) == 3 {
		typed = "0" + typed
	}
	return typed, len(typed) == 4 && strings.Trim(typed, "01234567?") == ""
}

func (r *rights) ticks(g group) kit.FormValue {
	var out kit.FormValue
	for i, bit := range g.bits {
		if r.now()&bit != 0 {
			out.Selected = append(out.Selected, kit.ChoiceID(g.names[i]))
		}
	}
	return out
}

func (r *rights) fields(section kit.SectionID) []kit.FormField {
	r.octal = r.digits()
	out := []kit.FormField{{ID: r.field("octal"), Section: section, Kind: kit.FieldText, Label: textOctal, Hint: textOctalHint, Value: kit.FormValue{Text: r.octal}}}
	for _, g := range []group{groups[1], groups[2], groups[3], groups[0]} {
		f := kit.FormField{ID: r.field(g.id), Section: section, Kind: kit.FieldMultiple, Label: g.label, Value: r.ticks(g)}
		for _, name := range g.names {
			f.Choices = append(f.Choices, kit.Choice{ID: kit.ChoiceID(name), Label: name})
		}
		out = append(out, f)
	}
	return out
}

// follow takes what the person changed and returns the fields that go with it.
func (r *rights) follow(values, out map[kit.FieldID]kit.FormValue) {
	typed := values[r.field("octal")].Text
	if full, ok := readDigits(typed); ok && full != r.octal {
		for i, g := range groups {
			if full[i] == r.octal[i] {
				continue
			}
			if full[i] == '?' {
				r.change.Set, r.change.Clear = r.change.Set&^g.all(), r.change.Clear&^g.all()
				continue
			}
			for place, bit := range g.bits {
				r.put(bit, (full[i]-'0')&(4>>place) != 0)
			}
		}
		r.octal = r.digits()
	} else {
		for _, g := range groups {
			shown := values[r.field(g.id)].Selected
			was := r.ticks(g).Selected
			for i, name := range g.names {
				id := kit.ChoiceID(name)
				if on := slices.Contains(shown, id); on != slices.Contains(was, id) {
					r.put(g.bits[i], on)
				}
			}
		}
		if now := r.digits(); now != r.octal {
			r.octal = now
			out[r.field("octal")] = kit.FormValue{Text: now}
		}
	}
	for _, g := range groups {
		if want := r.ticks(g); !slices.Equal(want.Selected, values[r.field(g.id)].Selected) {
			out[r.field(g.id)] = want
		}
	}
}

// notes name the bits that are mixed, by field.
func (r *rights) notes(text func(kit.TextID, ...any) string, out map[kit.FieldID]string) {
	for _, g := range groups {
		var names []string
		for i, bit := range g.bits {
			if r.open()&bit != 0 {
				names = append(names, text(g.names[i]))
			}
		}
		if len(names) > 0 {
			out[r.field(g.id)] = text(textMixed, strings.Join(names, ", "))
		}
	}
}
