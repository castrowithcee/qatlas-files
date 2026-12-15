// Package fileinfo says what the interface shows about an entry: its kind, size, time, rights and owner, and why it
// could not be read.
package fileinfo

import (
	"errors"
	"fmt"
	"io/fs"
	"strconv"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

const (
	// TextReadOnly marks an entry its permissions keep the user from changing, and TextTarget is the label of what a
	// link leads to.
	TextReadOnly kit.TextID = "file.readonly"
	TextTarget   kit.TextID = "file.target"

	textKind         kit.TextID = "file.kind"
	textKindFolder   kit.TextID = "file.kind.folder"
	textKindLink     kit.TextID = "file.kind.link"
	textKindFile     kit.TextID = "file.kind.file"
	textKindSpecial  kit.TextID = "file.kind.special"
	textDenied       kit.TextID = "file.denied"
	textMissing      kit.TextID = "file.missing"
	textDisconnected kit.TextID = "file.disconnected"
)

// Texts belong to every area that uses this package.
func Texts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			TextReadOnly:     "read-only",
			TextTarget:       "Leads to",
			textKind:         "Kind",
			textKindFolder:   "folder",
			textKindLink:     "link",
			textKindFile:     "file",
			textKindSpecial:  "device, pipe or socket",
			textDenied:       "You have no permission for this.",
			textMissing:      "It does not exist.",
			textDisconnected: "The connection to the host is lost.",
		},
		i18n.German: {
			TextReadOnly:     "schreibgeschützt",
			TextTarget:       "Führt zu",
			textKind:         "Art",
			textKindFolder:   "Ordner",
			textKindLink:     "Link",
			textKindFile:     "Datei",
			textKindSpecial:  "Gerät, Pipe oder Socket",
			textDenied:       "Dir fehlt dafür das Recht.",
			textMissing:      "Das gibt es nicht.",
			textDisconnected: "Die Verbindung zum Host ist unterbrochen.",
		},
	}
}

// Reason is err as a sentence.
func Reason(text kit.Translator, err error) string {
	for _, known := range []struct {
		kind error
		text kit.TextID
	}{{fsys.ErrPermission, textDenied}, {fsys.ErrNotExist, textMissing}, {fs.ErrNotExist, textMissing}, {fsys.ErrDisconnected, textDisconnected}} {
		if errors.Is(err, known.kind) {
			return text.Lookup(known.text)
		}
	}
	return err.Error()
}

// Draw lists what is known of an entry in lines of at most width cells. A width under 12 has no room for it.
func Draw(styles kit.Styles, text kit.Translator, info fsys.Info, readOnly bool, width int) []string {
	var lines []string
	for _, f := range facts(text, info, readOnly) {
		label := kit.Pad(text.Lookup(f.label), 11)
		lines = append(lines, styles.Render(kit.StyleHint, label)+" "+styles.Truncate(kit.Escape(f.value), max(width-12, 0)))
	}
	return lines
}

type fact struct {
	label kit.TextID
	value string
}

func facts(text kit.Translator, info fsys.Info, readOnly bool) []fact {
	out := []fact{{textKind, text.Lookup(kindText(info))}}
	if info.NameOnly {
		return out
	}
	if info.Link != "" {
		out = append(out, fact{TextTarget, info.Link})
	}
	if info.Mode.IsRegular() {
		out = append(out, fact{kit.TextFileColSize, Size(info.Size)})
	}
	access := Rights(info.Mode)
	if readOnly {
		access += ", " + text.Lookup(TextReadOnly)
	}
	return append(out, fact{kit.TextFileColModified, info.ModTime.Local().Format("2006-01-02 15:04:05")},
		fact{kit.TextFileColRights, access}, fact{kit.TextFileColOwner, Owner(info)}, fact{kit.TextFileColGroup, Group(info)})
}

func kindText(info fsys.Info) kit.TextID {
	switch Kind(info.Mode) {
	case kit.FileDir:
		return textKindFolder
	case kit.FileLink:
		return textKindLink
	}
	if info.Mode.IsRegular() {
		return textKindFile
	}
	return textKindSpecial
}

// Kind is the kind of an entry in a list. What is neither folder nor link counts as a file there.
func Kind(mode fs.FileMode) kit.FileKind {
	switch mode.Type() {
	case fs.ModeDir:
		return kit.FileDir
	case fs.ModeSymlink:
		return kit.FileLink
	}
	return kit.FileRegular
}

// Rights writes the permissions as ls does.
func Rights(mode fs.FileMode) string {
	out := []byte(mode.Perm().String()[1:])
	special := func(bit fs.FileMode, at int, set, unset byte) {
		switch {
		case mode&bit == 0:
		case out[at] == 'x':
			out[at] = set
		default:
			out[at] = unset
		}
	}
	special(fs.ModeSetuid, 2, 's', 'S')
	special(fs.ModeSetgid, 5, 's', 'S')
	special(fs.ModeSticky, 8, 't', 'T')
	return string(out)
}

// Owner and Group are the names, or the numbers where the host knows no name.
func Owner(info fsys.Info) string { return nameOr(info.User, info.UID) }
func Group(info fsys.Info) string { return nameOr(info.Group, info.GID) }

func nameOr(name string, id int) string {
	if name == "" {
		return strconv.Itoa(id)
	}
	return name
}

// Size writes n with a binary unit, as the list does.
func Size(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	size, units := float64(n)/1024, []string{"KiB", "MiB", "GiB", "TiB", "PiB"}
	for size >= 1024 && len(units) > 1 {
		size, units = size/1024, units[1:]
	}
	return fmt.Sprintf("%.1f %s", size, units[0])
}
