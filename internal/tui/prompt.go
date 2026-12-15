package tui

import (
	"context"
	"errors"
	"slices"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// ErrDeclined is returned by Shell.Ask where the person said no or closed the dialog.
var ErrDeclined = errors.New("declined")

// Prompt is a question or a message over the screen. Its texts are plain; the dialog escapes them.
type Prompt struct {
	Title    kit.TextID
	Question string
	// Consequence says what follows from a yes. A question without Input needs one.
	Consequence string
	Details     []string
	// Input asks for a line of text, Secret for one that is never shown.
	Input, Secret bool
	// Value is the text the input starts with; a secret starts empty.
	Value string
	// Notice only tells something, such as to touch a security key. It needs Details.
	Notice bool
	// Yes is the word on the button that agrees; empty is "yes", or "ok" for an input.
	Yes kit.TextID
	// No is the word on the button that refuses; empty is "cancel".
	No kit.TextID
	// Danger marks a yes that destroys something.
	Danger bool
	// Choices are the answers in place of one yes, for AskChoice.
	Choices []Choice
	// While, where not nil, takes the prompt off the screen as a no once it returns false.
	While func() bool

	// urgent puts the prompt before those that wait.
	urgent bool
}

type answer struct {
	ok   bool
	text string
	// choice and all are for AskChoice.
	choice kit.ActionID
	all    bool
}

// ask is a prompt in the queue. Only the first one shows.
type ask struct {
	dialog *kit.Dialog
	prompt Prompt
	// all says that the answer counts for every further question of this kind.
	all   bool
	done  func(answer) tea.Cmd
	while func() bool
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

// AskText asks p, which has an Input or a Secret, and runs then with the text. It is for the event loop; a command
// uses Ask.
func (s *Shell) AskText(p Prompt, then func(text string) tea.Cmd) tea.Cmd {
	s.ask(p, func(a answer) tea.Cmd {
		if a.ok {
			return then(a.text)
		}
		return nil
	})
	return nil
}

// Ask shows p and waits for the answer, the typed text for an input. Commands and background work such as an SSH
// connection call it, never the event loop. Prompts of several callers show one after the other. It returns
// ErrDeclined for a no and the cause of ctx once that ends, which also takes the prompt off the screen.
func (s *Shell) Ask(ctx context.Context, p Prompt) (string, error) {
	a, err := s.await(ctx, p)
	return a.text, err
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
	s.asks = slices.DeleteFunc(s.asks, func(b *ask) bool { return a == b })
}

// ask queues p. A prompt the dialog refuses counts as a no, so that nobody waits for it.
func (s *Shell) ask(p Prompt, done func(answer) tea.Cmd) *ask {
	d, err := kit.NewDialog(p.spec(), s.keys, s.text)
	if err != nil {
		s.Notify(kit.MessageError, err.Error())
		done(answer{})
		return nil
	}
	a := &ask{dialog: d, prompt: p, done: done, while: p.While}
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
		no.Label = kit.TextHelpClose
		spec.Answers = []kit.Answer{no}
	case p.Input || p.Secret:
		spec.Input = &kit.DialogInput{Masked: p.Secret, Value: p.Value}
		spec.Answers = []kit.Answer{{Action: ActEnter, Label: orText(p.Yes, textOK)}, no}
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

// askOverlay shows the first prompt of the queue.
type askOverlay struct {
	*kit.Dialog
	s *Shell
	a *ask
}

func (o askOverlay) key(msg tea.KeyPressMsg) tea.Cmd { return o.take(o.Update(msg)) }
func (o askOverlay) click(r kit.MouseResult) tea.Cmd { return o.take(o.Click(r)) }
func (o askOverlay) paste(text string) tea.Cmd       { o.Paste(text); return nil }
func (o askOverlay) take(id kit.ActionID, _ bool) tea.Cmd {
	switch id {
	case ActConfirm, ActEnter, kit.ActionBack:
	case ActForAll:
		o.a.turnAll(o.s)
		return nil
	default:
		if !o.a.prompt.offers(id) {
			return nil
		}
	}
	o.s.withdraw(o.a)
	return o.a.done(answer{ok: id != kit.ActionBack, text: o.Value(), choice: id, all: o.a.all})
}
