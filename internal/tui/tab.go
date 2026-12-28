package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
)

// Kind is the kind of a tab, such as a folder or a file. It is also the page of the key table its actions name.
type Kind string

// Target is what a tab shows: a place on a host and the kind of tab for it.
type Target struct {
	// Kind is empty for the kind qfiles starts with.
	Kind Kind
	// Host is empty for this device.
	Host string
	// Path is absolute, or relative to the home of the user on the host, with or without "~"; empty is that home. Tabs
	// show the absolute one as soon as they know it.
	Path string
}

// Where says where Shell.Open shows a target.
type Where uint8

const (
	// Here replaces the active tab.
	Here Where = iota
	// InNewTab adds a tab next to the active one.
	InNewTab
)

// Info is what the frame shows of a tab.
type Info struct {
	// Target is the place the tab shows now, which may differ from the one it was opened with.
	Target Target
	Title  string
	// Changed marks unsaved changes. Such a tab never closes without a question.
	Changed bool
	// Place, where not empty, is the path the frame names in a line over the tab, with the host before it and the branch
	// of its repository at the right. A tab that names its place itself leaves it empty.
	Place string
	// Note stands in that line before the branch, such as the line of a cursor. It is plain text.
	Note string
	// Branch, where not nil, is known to the tab, so the frame does not ask for it.
	Branch *Branch
	// Screen names what the tab shows now where that has a help page of its own, such as "project/commit".
	Screen string
}

// Room is the part of the screen a tab draws in.
type Room struct {
	Styles        kit.Styles
	Width, Height int
}

// Tab is one open tab, or the page of an area, see Page. The frame calls every method on the event loop, so none of them may wait: work runs in a
// command wrapped by Shell.For. An implementation is a pointer, since the frame compares tabs.
type Tab interface {
	Info() Info
	// Update takes what reaches the tab: a tea.KeyPressMsg no action of the frame or the area has taken, a
	// tea.PasteMsg, a kit.MouseResult of a target Draw returned or of the wheel, a kit.ActionID for a click on one
	// of its Hints, LanguageChanged, Resized, and the messages of its commands.
	Update(msg tea.Msg) tea.Cmd
	// Draw returns the lines of the tab and their click targets, with the origin at the top left of the room.
	Draw(Room) (string, []kit.Target)
	// Input is kit.InputText while keys type text, so that letters trigger no action.
	Input() kit.InputFocus
	// Hints are the keys the tab reads itself, such as those that move in a list.
	Hints() []kit.Hint
	// Close releases what the tab holds. It is called once, after every question is answered.
	Close()
}

// Hosts knows the connections to remote hosts.
type Hosts interface {
	// Mark stands in the header while there is no connection to host. It is never there for this device.
	Mark(host string) (kit.StatusMark, bool)
	Connected(host string) bool
	// Explain says in plain text, in several lines, why a connection failed or ended and what helps. It is "" for any
	// other error.
	Explain(err error) string
}

// Selector is a Tab with a marked entry, which the action for a new tab then opens.
type Selector interface {
	Selected() (Target, bool)
}

// Workplace is where commands run for a tab.
type Workplace struct {
	// Dir is an absolute path on Host.
	Host, Dir string
	// Windows says that Host runs Windows, where PowerShell takes the commands.
	Windows bool
	// Selected are the absolute paths of the selected entries, or of the marked one where none is.
	Selected []string
}

// ReadOnly is a Tab that may show the inside of an archive, where nothing can change and no command runs.
type ReadOnly interface {
	ReadOnly() bool
}

// Worker is a Tab that shows a folder to work in.
type Worker interface {
	// Workplace reports false while the folder is not open.
	Workplace() (Workplace, bool)
	// Reload reads everything the tab shows again.
	Reload() tea.Cmd
}

// Pointer is a Tab with a part that reads the mouse itself, such as a text to select in.
type Pointer interface {
	// Point reports whether the event was for that part. at is the map of the screen.
	Point(at *kit.MouseMap, msg tea.MouseMsg) bool
}

// Unfolder is a Tab with a form whose list of values may be open. While it is, the tab gets every click, also one that hit
// nothing, since that closes the list.
type Unfolder interface{ Unfolded() bool }

// Awaiter is a Tab that does what the person has just asked for and may need an answer.
type Awaiter interface {
	// Awaits reports whether that still runs and no key has come since. A question then shows at once, although keys
	// type text.
	Awaits() bool
}

// Rescuer is a Tab that can keep unsaved changes for the next start.
type Rescuer interface {
	// Rescue comes in place of Tab.Close where the program ends without the person, such as after a signal.
	Rescue()
}

// Goer is a Tab that can show another place of its kind itself, such as to keep the way back.
type Goer interface {
	Go(Target) tea.Cmd
}

// Bookmark is a place a person may want to come back to.
type Bookmark struct {
	store.Place
	Kind store.Kind
}

// Bookmarker is a Tab with places for a bookmark, the likeliest first.
type Bookmarker interface {
	Bookmarks() []Bookmark
}

// LanguageChanged tells a tab to build its parts again, since the parts of the kit keep their texts.
type LanguageChanged struct{}

// FoldersChanged tells every tab that something has changed the entries of folders. See Shell.Tell.
type FoldersChanged struct {
	Places map[fsys.Location]bool
	// Below, where not nil, is a folder in which any other one may have changed too.
	Below *fsys.Location
}

// Has reports whether the folder at may have changed.
func (c FoldersChanged) Has(at fsys.Location) bool {
	return c.Places[at] || c.Below != nil && c.Below.Host == at.Host && (at.Path == c.Below.Path || strings.HasPrefix(at.Path, strings.TrimSuffix(c.Below.Path, "/")+"/"))
}

// On reports whether one of the folders is on host.
func (c FoldersChanged) On(host string) bool {
	if c.Below != nil && c.Below.Host == host {
		return true
	}
	for at := range c.Places {
		if at.Host == host {
			return true
		}
	}
	return false
}

// Resized tells the active tab that it has been drawn in a room of another size.
type Resized struct{}

// KindSpec is a kind of tab an area brings.
type KindSpec struct {
	Kind Kind
	// Name is the title of a kind with a page in the navigation.
	Name kit.TextID
	// Icon is one of package icons of the kit, for the tab line or the navigation.
	Icon kit.IconName
	// Single keeps one tab per target: opening the target again shows the tab it already has.
	Single bool
	Pin    Pinning
	// Open returns the tab and its first command. A target that cannot be read is a state of the tab.
	Open func(Target) (Tab, tea.Cmd)
	// Page, where not nil, makes it an area of the navigation instead of a kind of tab.
	Page *Page
	// Outside, where not nil, may open a target without a tab, such as in another program. It returns false where the
	// target needs its tab.
	Outside func(Target) (tea.Cmd, bool)
}
