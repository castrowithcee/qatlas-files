package tui

import (
	"context"
	"errors"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// ErrDeclined is returned by Shell.Ask where the person said no or closed the dialog.
var ErrDeclined = errors.New("declined")

// Prompt is a question or a message over the screen. Its texts are plain; the dialog escapes them.
type Prompt struct {
	// Screen names the dialog for the help, such as "folder/undo".
	Screen   string
	Title    kit.TextID
	Question string
	// Consequence says what follows from a yes. A question without Input needs one.
	Consequence string
	Details     []string
	// Input asks for a line of text, Secret for one that is never shown and that only AskSecret and TakeSecret return.
	Input, Secret bool
	// Value is the text the input starts with; a secret starts empty.
	Value string
	// Notice only tells something, such as to touch a security key. It needs Details.
	Notice bool
	// Yes is the word on the button that agrees; empty is "yes", or "ok" for an input.
	Yes kit.TextID
	// No is the word on the button that refuses; empty is "cancel", or "close" for a notice.
	No kit.TextID
	// Danger marks a yes that destroys something.
	Danger bool
	// Also, where it names an action, is a second yes of an Input for AskText, which runs AlsoThen with the text. Its
	// key is no text.
	Also     kit.Answer
	AlsoThen func(text string) tea.Cmd
	// Choices are the answers in place of one yes, for AskChoice.
	Choices []Choice
	// Single leaves out the answer for all further questions of the kind.
	Single bool
	// While, where not nil, takes the prompt off the screen as a no once it returns false.
	While func() bool

	// urgent puts the prompt before those that wait.
	urgent bool
}

type answer struct {
	ok   bool
	text string
	// secret is the text of a Secret in place of text. Who takes it overwrites it after use.
	secret []byte
	// choice and all are for AskChoice.
	choice kit.ActionID
	all    bool
}

// ask is a prompt in the queue. Only the first one that is not held shows, see Shell.held.
type ask struct {
	dialog *kit.Dialog
	// keys are those the dialog reads.
	keys   *kit.Keymap
	prompt Prompt
	// all says that the answer counts for every further question of this kind.
	all  bool
	done func(answer) tea.Cmd
	// sudden marks a prompt that came up by itself, and quiet is since when the person has pressed no key under it.
	sudden bool
	quiet  time.Time
	while  func() bool
}

// settle is how long a prompt that came up by itself ignores keys and clicks after it appeared and after every
// further key, so that it takes none meant for what was there before.
const settle = 700 * time.Millisecond

// early reports whether an input comes too soon to be meant for the prompt.
func (a *ask) early(now time.Time) bool {
	return a.sudden && (a.quiet.IsZero() || now.Sub(a.quiet) < settle)
}

// Confirm asks p and runs yes after a yes. It is for the event loop; a command uses Ask.
func (s *Shell) Confirm(p Prompt, yes func() tea.Cmd) tea.Cmd {
	s.ask(p, func(a answer) tea.Cmd {
		if a.ok {
			return yes()
		}
		return nil
	})
	return nil
}

// Decide asks p and runs then with the answer, also after a no. It is for the event loop.
func (s *Shell) Decide(p Prompt, then func(yes bool) tea.Cmd) tea.Cmd {
	s.ask(p, func(a answer) tea.Cmd { return then(a.ok) })
	return nil
}

// AskText asks p, which has an Input, and runs then with the text. It is for the event loop; a command uses Ask.
func (s *Shell) AskText(p Prompt, then func(text string) tea.Cmd) tea.Cmd {
	s.ask(p, func(a answer) tea.Cmd {
		if a.ok && p.Also.Action != "" && a.choice == p.Also.Action {
			return p.AlsoThen(a.text)
		}
		if a.ok {
			return then(a.text)
		}
		return nil
	})
	return nil
}

// TakeSecret asks p, which has a Secret, and runs then also after a no, with ok false. The secret belongs to then, which
// overwrites it after use. It is for the event loop; a command uses AskSecret.
func (s *Shell) TakeSecret(p Prompt, then func(secret []byte, ok bool) tea.Cmd) tea.Cmd {
	s.ask(p, func(a answer) tea.Cmd { return then(a.secret, a.ok) })
	return nil
}

// Ask shows p and waits for the answer, the typed text for an input. Commands and background work such as an SSH
// connection call it, never the event loop. Prompts of several callers show one after the other. While the person
// types text or has something else open over the tab, the prompt waits for that to end or for ActAnswer. Ask returns ErrDeclined for a no
// and the cause of ctx once that ends, which also takes the prompt off the screen.
func (s *Shell) Ask(ctx context.Context, p Prompt) (string, error) {
	a, err := s.await(ctx, p)
	return a.text, err
}

// AskSecret is Ask for a prompt that may have a Secret. The caller overwrites what it returns after use; that is nil for
// a prompt without a Secret.
func (s *Shell) AskSecret(ctx context.Context, p Prompt) ([]byte, error) {
	a, err := s.await(ctx, p)
	return a.secret, err
}

func (s *Shell) await(ctx context.Context, p Prompt) (answer, error) {
	got := make(chan answer, 1)
	open := &askMsg{prompt: p, got: got}
	s.send(open)
	select {
	case a := <-got:
		if !a.ok {
			return answer{}, ErrDeclined
		}
		return a, nil
	case <-ctx.Done():
		s.send(withdrawMsg{open})
		return answer{}, context.Cause(ctx)
	case <-s.ended:
		return answer{}, ErrDeclined
	}
}

type askMsg struct {
	prompt Prompt
	got    chan answer
	shown  *ask
}

type withdrawMsg struct{ open *askMsg }

func (s *Shell) takeAsk(m *askMsg) {
	m.shown = s.ask(m.prompt, func(a answer) tea.Cmd {
		m.got <- a
		return nil
	})
	if m.shown != nil {
		m.shown.sudden = true
	}
}

// held reports whether a stays off the screen, because keys now belong to something else. One that shows already stays,
// so that the rest of an answer never ends up in the tab.
func (s *Shell) held(a *ask) bool {
	if !a.sudden || !a.quiet.IsZero() {
		return false
	}
	if w, ok := s.Active().(Awaiter); ok && w.Awaits() {
		return s.over != nil
	}
	return s.over != nil || s.input() == kit.InputText
}

// heldAsk is the first prompt that waits off the screen, or nil.
func (s *Shell) heldAsk() *ask {
	if i := slices.IndexFunc(s.asks, s.held); i >= 0 {
		return s.asks[i]
	}
	return nil
}

// settleAsks starts the pause of the prompt that has just come on the screen.
func (s *Shell) settleAsks() {
	o, _ := s.window().(askOverlay)
	for _, a := range s.asks {
		if a != o.a {
			a.quiet = time.Time{}
		} else if a.quiet.IsZero() {
			a.quiet = s.now()
		}
	}
}

// answerHeld shows the first held prompt. The person asked for it, so it takes keys at once.
func (s *Shell) answerHeld() tea.Cmd {
	if a := s.heldAsk(); a != nil {
		a.sudden = false
	}
	return nil
}

// dropAsks ends the prompts whose While is over.
func (s *Shell) dropAsks() tea.Cmd {
	var cmds []tea.Cmd
	for _, a := range slices.Clone(s.asks) {
		if a.while != nil && !a.while() {
			s.withdraw(a)
			cmds = append(cmds, a.done(answer{}))
		}
	}
	return tea.Batch(cmds...)
}

func (s *Shell) withdraw(a *ask) {
	if a != nil {
		a.dialog.Wipe()
	}
	s.asks = slices.DeleteFunc(s.asks, func(b *ask) bool { return a == b })
}

// ask queues p. A prompt the dialog refuses counts as a no, so that nobody waits for it.
func (s *Shell) ask(p Prompt, done func(answer) tea.Cmd) *ask {
	keys := s.keys
	if p.Also.Action != "" {
		keys = s.Keys(FormPage) // where the key to save is
	}
	d, err := kit.NewDialog(p.spec(), keys, s.text)
	if err != nil {
		s.Notify(kit.MessageError, err.Error())
		done(answer{})
		return nil
	}
	a := &ask{dialog: d, keys: keys, prompt: p, done: done, while: p.While}
	if p.urgent {
		s.asks = slices.Insert(s.asks, 0, a)
	} else {
		s.asks = append(s.asks, a)
	}
	return a
}

func (p Prompt) spec() kit.DialogSpec {
	spec := kit.DialogSpec{Title: p.Title, Question: p.Question, Consequence: p.Consequence, Notice: p.Notice, Irreversible: p.Danger,
		Keys: kit.DialogKeys{Enter: ActEnter, Up: ActUp, Down: ActDown, PageUp: ActPageUp, PageDown: ActPageDown}}
	for _, line := range p.Details {
		spec.Details = append(spec.Details, kit.DialogLine{Text: line})
	}
	no := kit.Answer{Action: kit.ActionBack, Label: orText(p.No, textCancel)}
	switch {
	case p.Notice:
		no.Label = orText(p.No, kit.TextHelpClose)
		spec.Answers = []kit.Answer{no}
	case p.Input || p.Secret:
		spec.Input = &kit.DialogInput{Masked: p.Secret, Value: p.Value}
		spec.Answers = []kit.Answer{{Action: ActEnter, Label: orText(p.Yes, textOK)}, no}
		if p.Also.Action != "" {
			spec.Answers = slices.Insert(spec.Answers, 1, p.Also)
		}
		spec.Default = ActEnter
	case len(p.Choices) > 0:
		p.choices(&spec, no)
	default:
		spec.Answers = []kit.Answer{{Action: ActConfirm, Label: orText(p.Yes, kit.TextKeyYes)}, no}
		if p.Danger {
			spec.Danger = ActConfirm
		}
	}
	return spec
}

func orText(id, fallback kit.TextID) kit.TextID {
	if id == "" {
		return fallback
	}
	return id
}

// askOverlay shows a prompt of the queue.
type askOverlay struct {
	*kit.Dialog
	s *Shell
	a *ask
}

func (o askOverlay) screen() string     { return o.a.prompt.Screen }
func (o askOverlay) table() *kit.Keymap { return o.a.keys }

func (o askOverlay) key(msg tea.KeyPressMsg) tea.Cmd {
	if o.a.early(o.s.now()) {
		o.a.quiet = o.s.now()
		return nil
	}
	return o.take(o.Update(msg))
}

func (o askOverlay) click(r kit.MouseResult) tea.Cmd {
	if o.a.early(o.s.now()) {
		return nil
	}
	return o.take(o.Click(r))
}

func (o askOverlay) paste(text string) tea.Cmd {
	if !o.a.early(o.s.now()) {
		o.Paste(text)
	}
	return nil
}

func (o askOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	switch id {
	case ActConfirm, ActEnter, kit.ActionBack:
	case ActForAll:
		o.a.turnAll(o.s)
		return nil
	default:
		if !o.a.prompt.offers(id) && (id == "" || id != o.a.prompt.Also.Action) {
			return nil
		}
	}
	got := answer{ok: id != kit.ActionBack, choice: id, all: o.a.all}
	switch {
	case !got.ok:
	case o.a.prompt.Secret:
		got.secret = o.ValueBytes()
	default:
		got.text = o.Value()
	}
	o.s.withdraw(o.a)
	return o.a.done(got)
}
