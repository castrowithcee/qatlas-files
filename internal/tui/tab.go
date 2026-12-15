package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Kind is the kind of a tab, such as a folder or a file. It is also the page of the key table its actions name.
type Kind string

// Target is what a tab shows: a place on a host and the kind of tab for it.
type Target struct {
	// Kind is empty for the kind qfiles starts with.
	Kind Kind
	// Host is empty for this device.
	Host string
	// Path is absolute, or on a remote host relative to the home of the user there; empty is that home.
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
}

// Room is the part of the screen a tab draws in.
type Room struct {
	Styles        kit.Styles
	Width, Height int
}

// Tab is one open tab. The frame calls every method on the event loop, so none of them may wait: work runs in a
// command wrapped by Shell.For. An implementation is a pointer, since the frame compares tabs.
type Tab interface {
	Info() Info
	// Update takes what reaches the tab: a tea.KeyPressMsg no action of the frame or the area has taken, a
	// tea.PasteMsg, a kit.MouseResult of a target Draw returned or of the wheel, a kit.ActionID for a click on one
	// of its Hints, LanguageChanged, and the messages of its commands.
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

// Hosts connects to remote hosts for every tab.
type Hosts interface {
	// Connect returns once host is connected and asks the person meanwhile what the login needs. It never runs on the
	// event loop. Several tabs may call it at once and share one login, which ends when all of them give up.
	Connect(ctx context.Context, host string) error
	// Mark stands in the header and says how the connection to host stands.
	Mark(host string) kit.StatusMark
	// Report says in plain text why a tab cannot show host now and what to do, and "" while host is connected.
	Report(host string) string
}

// Selector is a Tab with a marked entry, which the action for a new tab then opens.
type Selector interface {
	Selected() (Target, bool)
}

// LanguageChanged tells a tab to build its parts again, since the parts of the kit keep their texts.
type LanguageChanged struct{}

// KindSpec is a kind of tab an area brings.
type KindSpec struct {
	Kind Kind
	// Name stands in the header while such a tab is active.
	Name kit.TextID
	// Icon is one glyph that passes kit.CheckIcon.
	Icon string
	// Single keeps one tab per target: opening the target again shows the tab it already has.
	Single bool
	// Open returns the tab and its first command. A target that cannot be read is a state of the tab.
	Open func(Target) (Tab, tea.Cmd)
}
