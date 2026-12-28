package main

import (
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	kittest "github.com/castrowithcee/qatlas-kit/tuitest"

	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// stage runs the interface in a bubble of synctest. Its time stands still, so a picture never depends on how fast
// anything was, and a step is over when everything in the bubble waits: for the person, for a timer or for a question.
// The kit sees it as an actor.
type stage struct {
	calls chan func()
	done  chan struct{}

	// What follows belongs to the goroutine in the bubble while a call runs, and to the test otherwise.
	model tui.Model
	picture
	quit  bool
	crash any
	acted bool
	// size is the last one, and inputs are what came since the screen was open, whose picture was first.
	size   tea.WindowSizeMsg
	inputs []tea.Msg
	first  picture
	// state is what counts as the picture, and bare the picture without a message, see judge.
	state, bare string
	jobs        []*running
	// late lets work in the background end before a command begins, as on a busy computer.
	late   bool
	mu     sync.Mutex
	posted []tea.Msg
	closes []func()
}

// picture is what the interface shows and takes.
type picture struct {
	seen tui.Seen
	view tea.View
}

// running is a command with its message once it has one.
type running struct {
	mu   sync.Mutex
	over bool
	msg  tea.Msg
}

// crashed is the panic of a command.
type crashed string

// rest is how long time goes on after each input: longer than any pause of the interface before it answers.
const (
	rest     = time.Second
	restStep = 100 * time.Millisecond
)

// newStage builds the interface in a bubble of its own. build names what ends it with later.
func newStage(t *testing.T, build func(later func(func())) tui.Model) *stage {
	s := &stage{calls: make(chan func()), done: make(chan struct{})}
	go func() {
		defer close(s.done)
		synctest.Test(t, func(*testing.T) {
			for call := range s.calls {
				call()
			}
		})
	}()
	s.do(func() {
		m := build(func(f func()) { s.closes = append(s.closes, f) })
		m.Attach(s.post)
		s.model = m
		s.start(m.Init())
	})
	return s
}

// do runs f in the bubble and hands its panic on.
func (s *stage) do(f func()) {
	over := make(chan struct{})
	s.calls <- func() {
		defer close(over)
		defer func() {
			if r := recover(); r != nil {
				s.crash = fmt.Sprintf("%v\n%s", r, debug.Stack())
			}
		}()
		f()
	}
	<-over
	if crash := s.crash; crash != nil {
		s.crash = nil
		panic(crash)
	}
}

// end closes the interface and everything behind it. The bubble reports whatever still waits then.
func (s *stage) end() {
	s.do(func() {
		s.model.Close()
		for i := len(s.closes) - 1; i >= 0; i-- {
			s.closes[i]()
		}
		time.Sleep(time.Minute) // for commands in a pause
	})
	close(s.calls)
	<-s.done
}

func (s *stage) post(msg tea.Msg) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.posted = append(s.posted, msg)
}

func (s *stage) start(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	if s.late {
		synctest.Wait()
	}
	r := &running{}
	s.jobs = append(s.jobs, r)
	go func() {
		var msg tea.Msg
		defer func() {
			if crash := recover(); crash != nil {
				msg = crashed(fmt.Sprintf("%v\n%s", crash, debug.Stack()))
			}
			r.mu.Lock()
			defer r.mu.Unlock()
			r.over, r.msg = true, msg
		}()
		msg = cmd()
	}()
}

// take gives msg to the interface and lets everything that follows come to rest.
func (s *stage) take(msg tea.Msg) {
	key, _ := msg.(tea.KeyPressMsg)
	// Where another key began a text, such as a filter, a letter goes there and proves nothing about its action.
	typed := key.Text != "" && s.seen.Input == kit.InputText && s.first.seen.Input == kit.InputNavigation
	s.inputs = append(s.inputs, msg)
	s.deliver(msg)
	s.acted = s.settle() && !typed
	if _, held := msg.(tea.MouseClickMsg); held && !s.acted {
		return // the release follows
	}
	s.model.Draw()
	if s.rest() {
		s.model.Draw()
	}
	s.judge(picture{s.model.Seen(), s.model.View()}, typed)
}

// judge takes the new picture. Only an effect changes the state: not a message, which goes by itself, nor
// an action that says why it cannot run. So each action of a kind of tab has to do its work on one of the screens.
func (s *stage) judge(now picture, typed bool) {
	told, state, bare := s.seen.Message != nil, s.state, s.bare
	s.picture, s.state, s.bare = now, now.view.Content, now.view.Content
	if now.seen.Message != nil {
		s.deliver(press("f12")) // which no part of qfiles reads
		s.model.Dismiss()
		s.model.Draw()
		s.bare = s.model.View().Content
		s.state = s.bare + "\n" + now.seen.Message.Text // the time a message has left is no effect
	}
	if now.seen.Refused {
		s.state = s.bare
	}
	if typed || told && (now.seen.Message == nil || now.seen.Refused) && s.bare == bare {
		s.state = state
	}
}

// rest lets time go on and reports whether anything came meanwhile.
func (s *stage) rest() (late bool) {
	for range int(rest / restStep) {
		if s.quit {
			break
		}
		time.Sleep(restStep)
		late = s.settle() || late
	}
	return late
}

// outside stands among the keys for what happens outside of qfiles meanwhile.
const outside = "\x00outside"

// shrunk stands among the keys where the terminal takes its size. Until then it has room for a form.
const shrunk = "\x00shrunk"

// menu stands among the keys for a right click on an entry of a list.
const menu = "\x00menu"

// rightClick clicks with the right button on the first entry with a box to select it.
func (s *stage) rightClick() {
	for y, line := range strings.Split(ansi.Strip(s.view.Content), "\n") {
		if before, _, ok := strings.Cut(line, "[ ]"); ok {
			at := tea.Mouse{X: ansi.StringWidth(before), Y: y, Button: tea.MouseRight}
			s.take(tea.MouseClickMsg(at))
			s.take(tea.MouseReleaseMsg(at))
			return
		}
	}
	panic("no entry shows:\n" + ansi.Strip(s.view.Content))
}

// open leads to a screen in a terminal of the given size, by keys. One that begins with "'" is text to type, with "|"
// between English and German, which is drawn once, since thousands of programs go there.
func (s *stage) open(w *world, env kittest.Env, keys []string) {
	s.size = tea.WindowSizeMsg{Width: env.Width, Height: env.Height}
	s.do(func() {
		if slices.Contains(keys, shrunk) {
			s.take(tea.WindowSizeMsg{Width: max(env.Width, 80), Height: max(env.Height, 24)})
		} else {
			s.take(s.size)
		}
		for _, key := range keys {
			switch key {
			case outside:
				w.outside()
				continue
			case shrunk:
				s.take(s.size)
				continue
			case menu:
				s.rightClick()
				continue
			}
			presses := typing(key, env.Language)
			last := len(presses) - 1
			for _, msg := range presses[:last] {
				s.deliver(msg)
				s.settle()
			}
			s.take(presses[last])
		}
	})
	s.first, s.inputs, s.state, s.bare = s.picture, nil, s.view.Content, s.view.Content
}

// back leads to the first picture again after a single key or click that opened a window, typed a character or was
// refused, as a person does. It reports whether it is the same: after anything else only a new program is like the
// first one.
func (s *stage) back() bool {
	if len(s.inputs) == 0 && !s.quit {
		return true
	}
	undo := s.undo()
	if undo == "" {
		return false
	}
	s.do(func() { s.take(press(undo)) })
	s.inputs, s.state, s.bare = nil, s.view.Content, s.view.Content
	a, b := s.first, s.picture
	return a.view.Content == b.view.Content && a.seen.Screen == b.seen.Screen && a.seen.Input == b.seen.Input && slices.Equal(a.seen.Hints, b.seen.Hints)
}

// undo is the key that takes the inputs since the first picture back, or "".
func (s *stage) undo() string {
	key, pressed := s.inputs[0].(tea.KeyPressMsg)
	_, clicked := s.inputs[0].(tea.MouseClickMsg)
	if s.quit || !(pressed && len(s.inputs) == 1 || clicked && len(s.inputs) == 2) {
		return ""
	}
	was, now := s.first.seen, s.seen
	if now.Window && now.Screen != was.Screen {
		return "esc"
	}
	if now.Message != nil && now.Message.Kind == kit.MessageWarning && now.Screen == was.Screen {
		return "esc"
	}
	if key.Text != "" && was.Input == kit.InputText && now.Input == kit.InputText {
		return "backspace"
	}
	return ""
}

// typing are the presses for a key or a text.
func typing(key string, lang i18n.Lang) []tea.Msg {
	text, typed := strings.CutPrefix(key, "'")
	if english, german, both := strings.Cut(text, "|"); both && typed {
		text = map[bool]string{true: german, false: english}[lang == i18n.German]
	}
	if !typed {
		return []tea.Msg{press(key)}
	}
	var out []tea.Msg
	for _, r := range text {
		out = append(out, press(strings.Replace(string(r), " ", "space", 1)))
	}
	return out
}

func press(name string) tea.Msg {
	msg, err := kittest.KeyPress(name)
	if err != nil {
		panic(err)
	}
	return msg
}

// settle delivers messages until none comes any more, those of the commands in the order they were given, and reports
// whether there was one. It draws only for a tab that is new.
func (s *stage) settle() (any bool) {
	for !s.quit {
		synctest.Wait()
		var msgs []tea.Msg
		var left []*running
		for _, r := range s.jobs {
			r.mu.Lock()
			if r.over {
				msgs = append(msgs, r.msg)
			} else {
				left = append(left, r)
			}
			r.mu.Unlock()
		}
		s.jobs = left
		s.mu.Lock()
		msgs = append(msgs, s.posted...)
		s.posted = nil
		s.mu.Unlock()
		if len(msgs) == 0 {
			break
		}
		any = s.deliver(msgs...) || any
	}
	return any
}

// deliver hands msgs to the interface and reports whether there was one.
func (s *stage) deliver(msgs ...tea.Msg) (any bool) {
	for _, msg := range msgs {
		switch msg := msg.(type) {
		case nil:
		case crashed:
			panic(msg)
		case tea.QuitMsg:
			s.quit = true
			return true
		case tea.BatchMsg:
			for _, cmd := range msg {
				s.start(cmd)
			}
		default:
			cmd := s.model.Take(msg)
			if _, sized := msg.(tea.WindowSizeMsg); sized || s.model.Unsized() {
				s.model.Draw() // only the drawing tells a tab its size, and then it loads what fits
			}
			s.start(cmd)
			any = true
		}
	}
	return any
}

// actor is a stage as a model of Bubble Tea.
type actor struct{ *stage }

// answered tells the kit that the program gave itself a message.
type answered struct{}

func (a actor) Init() tea.Cmd { return nil }

func (a actor) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(answered); ok || msg == a.size {
		return a, nil
	}
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		a.size = size
	}
	a.do(func() { a.take(msg) })
	switch {
	case a.quit:
		return a, tea.Quit
	case a.acted:
		return a, func() tea.Msg { return answered{} }
	}
	return a, nil
}

func (a actor) View() tea.View { return a.view }
