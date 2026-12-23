// Package fileinfo says what the interface shows about an entry: its kind, size, time, rights and owner, and why it
// could not be read.
package fileinfo

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/admin"
	"github.com/castrowithcee/qatlas-files/internal/fsys/archive"
	"github.com/castrowithcee/qatlas-files/internal/fsys/sudo"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	// TextReadOnly marks an entry its permissions keep the user from changing, TextTarget is the label of what a link
	// leads to, and TextFolder is the kind of a folder.
	TextReadOnly kit.TextID = "file.readonly"
	TextTarget   kit.TextID = "file.target"
	TextFolder   kit.TextID = "file.kind.folder"

	textKind         kit.TextID = "file.kind"
	textKindLink     kit.TextID = "file.kind.link"
	textKindFile     kit.TextID = "file.kind.file"
	textKindSpecial  kit.TextID = "file.kind.special"
	textKindUnsafe   kit.TextID = "file.kind.unsafe"
	textDenied       kit.TextID = "file.denied"
	textMissing      kit.TextID = "file.missing"
	textDisconnected kit.TextID = "file.disconnected"
	textInUse        kit.TextID = "file.inuse"
	textOnlyDrives   kit.TextID = "file.onlydrives"

	textNameDevice    kit.TextID = "file.name.device"
	textNameEnd       kit.TextID = "file.name.end"
	textNameCharacter kit.TextID = "file.name.character"
	textNameLength    kit.TextID = "file.name.length"

	textInterim kit.TextID = "file.interim"
	// TextUnsafe is about an entry of an archive.
	TextUnsafe    kit.TextID = "file.archive.unsafe"
	textEncrypted kit.TextID = "file.archive.encrypted"
	textDamaged   kit.TextID = "file.archive.damaged"

	textSudoWrong      kit.TextID = "file.sudo.wrong"
	textSudoNotAllowed kit.TextID = "file.sudo.notallowed"
	textNoSudo         kit.TextID = "file.sudo.missing"
	textNoServer       kit.TextID = "file.sudo.noserver"
	textSudoFailed     kit.TextID = "file.sudo.failed"
	textNoAdmin        kit.TextID = "file.sudo.windows"

	textNotAdmin     kit.TextID = "file.admin.account"
	textNoWindow     kit.TextID = "file.admin.nowindow"
	textNoProgram    kit.TextID = "file.admin.program"
	textNoAnswer     kit.TextID = "file.admin.noanswer"
	textWindowFailed kit.TextID = "file.admin.failed"
)

// Texts belong to every area that uses this package.
func Texts() i18n.Catalogs[kit.TextID] {
	all := i18n.Catalogs[kit.TextID]{
		i18n.English: {
			TextReadOnly:     "read-only",
			TextTarget:       "Leads to",
			textKind:         "Kind",
			TextFolder:       "folder",
			textKindLink:     "link",
			textKindFile:     "file",
			textKindSpecial:  "device, pipe or socket",
			textDenied:       "You have no permission for this.",
			textMissing:      "It does not exist.",
			textDisconnected: "The connection to the host is lost.",
			textInterim:      "Its name was %s. It may still have this interim name.",
			textKindUnsafe:   "Entry with a place that is not allowed",
			TextUnsafe:       "The archive puts it at a place that is not allowed.",
			textEncrypted:    "The archive is protected by a password.",
			textDamaged:      "The archive is damaged.",

			textSudoWrong:      "You have no permission for this, and sudo took none of the passwords.",
			textSudoNotAllowed: "You have no permission for this, and the host does not let you use sudo for files. Some users may run only single commands with it.",
			textNoSudo:         "You have no permission for this, and the host has no sudo.",
			textNoServer:       "sudo works, but the host lacks the file service of OpenSSH. Install openssh-sftp-server on Debian and Ubuntu, openssh-server on RHEL.",
			textSudoFailed:     "You have no permission for this, and sudo failed: %s",
		},
		i18n.German: {
			TextReadOnly:     "schreibgeschützt",
			TextTarget:       "Führt zu",
			textKind:         "Art",
			TextFolder:       "Ordner",
			textKindLink:     "Link",
			textKindFile:     "Datei",
			textKindSpecial:  "Gerät, Pipe oder Socket",
			textDenied:       "Dir fehlt dafür das Recht.",
			textMissing:      "Das gibt es nicht.",
			textDisconnected: "Die Verbindung zum Host ist unterbrochen.",
			textInterim:      "Es hieß %s. Vielleicht trägt es noch diesen Zwischennamen.",
			textKindUnsafe:   "Eintrag mit unzulässigem Ort",
			TextUnsafe:       "Das Archiv legt es an einen Ort, der nicht erlaubt ist.",
			textEncrypted:    "Das Archiv ist mit einem Passwort geschützt.",
			textDamaged:      "Das Archiv ist beschädigt.",

			textSudoWrong:      "Dir fehlt dafür das Recht, und sudo hat keines der Passwörter angenommen.",
			textSudoNotAllowed: "Dir fehlt dafür das Recht, und der Host lässt dich sudo nicht für Dateien nutzen. Manche Nutzer dürfen damit nur einzelne Befehle ausführen.",
			textNoSudo:         "Dir fehlt dafür das Recht, und auf dem Host gibt es kein sudo.",
			textNoServer:       "sudo geht, aber auf dem Host fehlt der Dateidienst von OpenSSH. Installiere openssh-sftp-server auf Debian und Ubuntu, openssh-server auf RHEL.",
			textSudoFailed:     "Dir fehlt dafür das Recht, und sudo ist gescheitert: %s",
		},
	}
	for _, more := range []i18n.Catalogs[kit.TextID]{windowsTexts(), accessTexts()} {
		for lang, texts := range more {
			maps.Copy(all[lang], texts)
		}
	}
	return all
}

// windowsTexts are about what only Windows does.
func windowsTexts() i18n.Catalogs[kit.TextID] {
	return i18n.Catalogs[kit.TextID]{
		i18n.English: {
			textInUse:         "Another program has it open and keeps others away from it. Close it there and try again.",
			textOnlyDrives:    "Only drives are here, and qfiles does not change them.",
			textNameDevice:    "Windows keeps this name for a device.",
			textNameEnd:       "On Windows a name must not end with a dot or a space.",
			textNameCharacter: `On Windows a name must not hold < > : " / \ | ? * or control characters.`,
			textNameLength:    "This name is too long for Windows.",
			textNoAdmin:       "You have no permission for this, and qfiles cannot get administrator rights on another host with Windows yet.",
			textNotAdmin:      "You have no permission for this, and Windows gave no administrator rights: the account that agreed has none, or Windows does not ask for them on this device.",
			textNoWindow:      "You have no permission for this, and Windows cannot ask for administrator rights here: a session over SSH, for example, has no place for its window.",
			textNoProgram:     "You have no permission for this, and the account that agreed in the window of Windows cannot open the program file of qfiles. Install qfiles on a drive of this device instead of one in the network.",
			textNoAnswer:      "You have no permission for this, and the window of Windows got no answer in time. Try again.",
			textWindowFailed:  "You have no permission for this, and qfiles could not get administrator rights: %s",
		},
		i18n.German: {
			textInUse:         "Ein anderes Programm hat es offen und lässt sonst niemanden heran. Schließe es dort und versuche es noch einmal.",
			textOnlyDrives:    "Hier stehen nur Laufwerke, und die ändert qfiles nicht.",
			textNameDevice:    "Diesen Namen hält Windows für ein Gerät frei.",
			textNameEnd:       "Unter Windows darf ein Name nicht mit einem Punkt oder Leerzeichen enden.",
			textNameCharacter: `Unter Windows darf ein Name weder < > : " / \ | ? * noch Steuerzeichen enthalten.`,
			textNameLength:    "Dieser Name ist für Windows zu lang.",
			textNoAdmin:       "Dir fehlt dafür das Recht, und auf einem anderen Host mit Windows kann qfiles noch keine Administratorrechte holen.",
			textNotAdmin:      "Dir fehlt dafür das Recht, und Windows hat keine Administratorrechte gegeben: Das Konto, das zugestimmt hat, hat keine, oder Windows fragt auf diesem Gerät nicht danach.",
			textNoWindow:      "Dir fehlt dafür das Recht, und Windows kann hier nicht nach Administratorrechten fragen: In einer SSH-Sitzung etwa gibt es keinen Platz für sein Fenster.",
			textNoProgram:     "Dir fehlt dafür das Recht, und das Konto, das im Fenster von Windows zugestimmt hat, kann die Programmdatei von qfiles nicht öffnen. Installiere qfiles auf einem Laufwerk dieses Geräts statt auf einem im Netz.",
			textNoAnswer:      "Dir fehlt dafür das Recht, und das Fenster von Windows bekam nicht rechtzeitig eine Antwort. Versuche es noch einmal.",
			textWindowFailed:  "Dir fehlt dafür das Recht, und qfiles konnte keine Administratorrechte bekommen: %s",
		},
	}
}

// Reason is err as a sentence, or in several lines where hosts, which may be nil, knows why a connection failed.
func Reason(text kit.Translator, hosts tui.Hosts, err error) string {
	if hosts != nil {
		if why := hosts.Explain(err); why != "" {
			return why
		}
	}
	if why := sudoReason(text, err); why != "" {
		return why
	}
	if id := NameText(err); id != "" {
		return text.Lookup(id)
	}
	if interim := (*fileops.InterimError)(nil); errors.As(err, &interim) {
		return text.Lookup(textInterim, interim.Name)
	}
	for _, known := range []struct {
		kind error
		text kit.TextID
	}{{archive.ErrReadOnly, tui.TextArchive}, {archive.ErrUnsafe, TextUnsafe}, {archive.ErrEncrypted, textEncrypted}, {archive.ErrDamaged, textDamaged},
		{fsys.ErrNotOnWindows, tui.TextNotOnWindows}, {fsys.ErrOnlyDrives, textOnlyDrives}, {fsys.ErrInUse, textInUse},
		{fsys.ErrPermission, textDenied}, {fsys.ErrNotExist, textMissing}, {fs.ErrNotExist, textMissing}, {fsys.ErrDisconnected, textDisconnected}} {
		if errors.Is(err, known.kind) {
			return text.Lookup(known.text)
		}
	}
	return err.Error()
}

// NameText says why Windows takes no such name, or "" for any other error.
func NameText(err error) kit.TextID {
	for kind, id := range map[error]kit.TextID{fsys.ErrNameDevice: textNameDevice, fsys.ErrNameEnd: textNameEnd,
		fsys.ErrNameCharacter: textNameCharacter, fsys.ErrNameLength: textNameLength} {
		if errors.Is(err, kind) {
			return id
		}
	}
	return ""
}

// sudoReason says why there are no more rights, or "" where nobody tried to get them.
func sudoReason(text kit.Translator, err error) string {
	var e *sudo.Error
	if !errors.As(err, &e) {
		return ""
	}
	for kind, id := range map[error]kit.TextID{sudo.ErrWrong: textSudoWrong, sudo.ErrNotAllowed: textSudoNotAllowed,
		sudo.ErrNoSudo: textNoSudo, sudo.ErrNoServer: textNoServer, fsys.ErrNotOnWindows: textNoAdmin,
		admin.ErrNotAdmin: textNotAdmin, admin.ErrNoWindow: textNoWindow, admin.ErrNoProgram: textNoProgram, admin.ErrTimeout: textNoAnswer} {
		if errors.Is(e, kind) {
			return text.Lookup(id)
		}
	}
	if errors.Is(e, admin.ErrFailed) {
		return text.Lookup(textWindowFailed, e.Detail)
	}
	return text.Lookup(textSudoFailed, e.Detail)
}

// Wrap breaks a text of several lines at width and escapes it.
func Wrap(say string, width int) []string {
	var out []string
	for line := range strings.SplitSeq(strings.TrimSpace(say), "\n") {
		out = append(out, strings.Split(ansi.Wrap(kit.Escape(line), max(width, 1), ""), "\n")...)
	}
	return out
}

// Draw lists what is known of an entry, with more behind its kind, in lines of at most width cells. A width under 12 has no room for it.
func Draw(styles kit.Styles, text kit.Translator, info fsys.Info, readOnly bool, width int, more ...Fact) []string {
	return DrawFacts(styles, text, facts(text, info, readOnly, more), width)
}

// DrawFacts writes facts as Draw does. A fact without a label goes under the one before.
func DrawFacts(styles kit.Styles, text kit.Translator, list []Fact, width int) []string {
	var lines []string
	for _, f := range list {
		label := ""
		if f.Label != "" {
			label = text.Lookup(f.Label)
		}
		lines = append(lines, styles.Render(kit.StyleHint, kit.Pad(label, 11))+" "+styles.Truncate(kit.Escape(f.Value), max(width-12, 0)))
	}
	return lines
}

// Line is what Draw lists, without the labels and in one line.
func Line(text kit.Translator, info fsys.Info) string {
	var out []string
	for _, f := range facts(text, info, false, nil) {
		out = append(out, f.Value)
	}
	return strings.Join(out, ", ")
}

// Fact is one thing known of an entry.
type Fact struct {
	Label kit.TextID
	Value string
}

func facts(text kit.Translator, info fsys.Info, readOnly bool, more []Fact) []Fact {
	out := []Fact{{textKind, text.Lookup(kindText(info))}}
	if info.NameOnly {
		return out
	}
	out = append(out, more...)
	if info.Link != "" {
		out = append(out, Fact{TextTarget, fsys.Native("", info.Link)})
	}
	if info.Mode.IsRegular() {
		out = append(out, Fact{kit.TextFileColSize, Size(info.Size)})
	}
	if !info.ModTime.IsZero() {
		out = append(out, Fact{kit.TextFileColModified, info.ModTime.Local().Format("2006-01-02 15:04:05")})
	}
	var access []string
	if HasRights(info) {
		access = append(access, Rights(info.Mode))
	}
	if readOnly {
		access = append(access, text.Lookup(TextReadOnly))
	}
	if len(access) > 0 {
		out = append(out, Fact{kit.TextFileColRights, strings.Join(access, ", ")})
	}
	if HasRights(info) {
		out = append(out, Fact{kit.TextFileColOwner, Owner(info)}, Fact{kit.TextFileColGroup, Group(info)})
	}
	return out
}

func kindText(info fsys.Info) kit.TextID {
	switch Kind(info.Mode) {
	case kit.FileDir:
		return TextFolder
	case kit.FileLink:
		return textKindLink
	}
	switch {
	case info.Mode.IsRegular():
		return textKindFile
	case info.Mode&fs.ModeIrregular != 0:
		return textKindUnsafe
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

// HasRights reports whether the permissions and owners of info mean something, see fsys.CanRights.
func HasRights(info fsys.Info) bool { return info.UID >= 0 }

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
