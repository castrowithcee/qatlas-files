package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// messagesPage is the page of the keys of the window of the messages.
const messagesPage Kind = "messages"

// actClearMessages takes every message out.
const actClearMessages kit.ActionID = "messages.clear"

const (
	textKeyClearMessages     kit.TextID = "files.key.messages.clear"
	textExplainClearMessages kit.TextID = "files.explain.messages.clear"
)

// messagesArea brings the action that opens the messages and the keys of their window.
func (s *Shell) messagesArea() Area {
	clearAll := kit.Action{ID: actClearMessages, Level: kit.LevelLetter, DefaultKeys: []string{"X"}, Help: textKeyClearMessages,
		Explain: textExplainClearMessages, Pages: []string{string(messagesPage)}}
	return Area{
		Actions: []Action{{Action: kit.InboxAction(kit.LevelGlobal, `"`), Command: "messages", Does: kit.CommandGo,
			Run: func(Tab) tea.Cmd { return s.openMessages() }}},
		Keys: []kit.Action{Standard(kit.ActionDelete, messagesPage), clearAll},
		Texts: i18n.Catalogs[kit.TextID]{
			i18n.English: {textKeyClearMessages: "remove all messages", textExplainClearMessages: "Takes every message out of the list."},
			i18n.German:  {textKeyClearMessages: "alle Meldungen entfernen", textExplainClearMessages: "Nimmt alle Meldungen aus der Liste."},
		},
	}
}

// Report keeps text in the messages without a toast. Text must hold no secret; the window masks what a host or a file
// name brought into it. The same text takes the place of its earlier self.
func (s *Shell) Report(kind kit.MessageKind, text string) {
	title, details, _ := strings.Cut(strings.TrimSpace(text), "\n")
	// Put refuses only a message without text, which tells nothing.
	_ = s.inbox.Put(kit.InboxEntry{ID: text, Kind: kind, Title: title, Details: details, Time: s.now()})
}

// inboxOverlay is the window of the messages.
type inboxOverlay struct {
	*kit.InboxView
	s *Shell
}

func (s *Shell) openMessages() tea.Cmd {
	v, err := kit.NewInboxView(&s.inbox, kit.InboxViewSpec{CloseOutside: true, Keys: kit.InboxKeys{
		Back: kit.ActionBack, Up: ActUp, Down: ActDown, Enter: ActEnter, Remove: kit.ActionDelete, RemoveAll: actClearMessages,
		PageUp: ActPageUp, PageDown: ActPageDown, First: ActFirst, Last: ActLast,
	}}, s.Keys(messagesPage), s.text)
	return s.show(inboxOverlay{v, s}, err)
}

func (o inboxOverlay) screen() string        { return "messages" }
func (o inboxOverlay) table() *kit.Keymap    { return o.s.Keys(messagesPage) }
func (o inboxOverlay) Input() kit.InputFocus { return kit.InputNavigation }
func (o inboxOverlay) paste(string) tea.Cmd  { return nil }

func (o inboxOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o inboxOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o inboxOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	if id == "" {
		return nil
	}
	o.s.drop(o)
	if id == kit.ActionBack {
		return nil
	}
	return o.s.run(id)
}
