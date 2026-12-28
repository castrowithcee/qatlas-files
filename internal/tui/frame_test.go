package tui_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

// note is a tab as an area brings it: "e" changes it, and "i" starts typing into it.
type note struct {
	target  tui.Target
	changed bool
	typing  bool
	typed   string
	got     []tea.Msg
	closed  int
}

func (n *note) Info() tui.Info {
	return tui.Info{Target: n.target, Title: n.target.Path[strings.LastIndex(n.target.Path, "/")+1:], Changed: n.changed}
}
func (n *note) Update(msg tea.Msg) tea.Cmd {
	if msg == (tui.Resized{}) {
		return nil
	}
	n.got = append(n.got, msg)
	if key, ok := msg.(tea.KeyPressMsg); ok && n.typing {
		n.typed += key.Text
	}
	return nil
}
func (n *note) Draw(r tui.Room) (string, []kit.Target) {
	return "note " + n.target.Path + " " + n.typed, []kit.Target{{Rect: kit.Rect{Width: 4, Height: 1}, Zone: kit.ZoneRows, Item: "row"}}
}
func (n *note) Input() kit.InputFocus {
	if n.typing {
		return kit.InputText
	}
	return kit.InputNavigation
}
func (n *note) Hints() []kit.Hint {
	return []kit.Hint{{Action: tui.ActUp, Label: "note.move", Kind: kit.HintNavigation}, {Action: tui.ActDown, Label: "note.move", Kind: kit.HintNavigation},
		{Action: tui.ActEnter, Label: "note.take"}}
}
func (n *note) Close() { n.closed++ }
func (n *note) Selected() (tui.Target, bool) {
	return tui.Target{Kind: "note", Host: n.target.Host, Path: "/marked"}, n.target.Path == "/list"
}

// world is the area of the tests and what it was asked for.
type world struct {
	shell *tui.Shell
	tabs  []*note
	// ran counts the runs of edit in a note, ranSingle those in a tab of the other kind.
	ran, ranSingle int
}

func (w *world) area(s *tui.Shell) tui.Area {
	w.shell = s
	explained := func(id kit.ActionID, explain kit.TextID, kind tui.Kind) kit.Action {
		a := tui.Standard(id, kind)
		a.Explain = explain
		return a
	}
	open := func(t tui.Target) (tui.Tab, tea.Cmd) {
		n := &note{target: t}
		w.tabs = append(w.tabs, n)
		return n, nil
	}
	return tui.Area{
		Kinds: []tui.KindSpec{
			{Kind: "note", Name: "note.name", Icon: icons.Diamond, Open: open},
			{Kind: "single", Name: "note.single", Icon: icons.Window, Single: true, Open: open},
		},
		Actions: []tui.Action{
			{Action: explained(kit.ActionEdit, "note.edit.explain", "note"), Command: "edit note", Does: kit.CommandDo, Priority: 1,
				Run: func(t tui.Tab) tea.Cmd { w.ran++; t.(*note).changed = true; return nil }},
			{Action: explained(kit.ActionEdit, "single.edit.explain", "single"), Command: "edit single", Does: kit.CommandDo,
				Run: func(tui.Tab) tea.Cmd { w.ranSingle++; return nil }},
			{Action: explained(kit.ActionNew, "note.never.explain", "note"), Command: "never", Does: kit.CommandDo,
				Ready: func(tui.Tab) kit.TextID { return "note.reason" }, Run: func(tui.Tab) tea.Cmd { w.ran++; return nil }},
		},
		Texts: i18n.Catalogs[kit.TextID]{
			i18n.English: {"note.name": "note", "note.single": "single", "single.edit.explain": "Changes the single.", "note.edit.explain": "Changes the note.",
				"note.never.explain": "Never works.", "note.reason": "The note is asleep.", "note.move": "move", "note.take": "take"},
			i18n.German: {"note.name": "Notiz", "note.single": "Einzeln", "single.edit.explain": "Ändert das Einzelne.", "note.edit.explain": "Ändert die Notiz.",
				"note.never.explain": "Geht nie.", "note.reason": "Die Notiz schläft.", "note.move": "Bewegen", "note.take": "Nehmen"},
		},
	}
}

func start(t *testing.T, term tui.Terminal, width, height int, opts tui.Options) (*tuitest.Screen, *world) {
	t.Helper()
	w := &world{}
	opts.Areas = []func(*tui.Shell) tui.Area{w.area}
	if opts.Start.Path == "" {
		opts.Start.Path = "/srv/one"
	}
	return tuitest.New(t, term, width, height, opts), w
}

func plain(t *testing.T) (*tuitest.Screen, *world) {
	return start(t, tuitest.Plain, 100, 24, tui.Options{})
}

// open opens path in a new tab as a list of an area does.
func open(s *tuitest.Screen, w *world, host, path string, where tui.Where) {
	w.shell.Open(tui.Target{Host: host, Path: path}, where)
	s.Send(nil)
}

func TestEveryActionIsInTheSearchAndRunsByClick(t *testing.T) {
	names := []string{"actions", "help", "theme", "language", "update", "change version", "quit", "stay and quit", "new tab", "close tab", "all tabs", "previous tab",
		"next tab", "move tab left", "move tab right", "pin tab", "messages", "edit note", "never", "menu"}
	// The command "files" shares its name with the product above.
	if got := len(tui.Commands(func() *tui.Shell { _, w := plain(t); return w.shell }())); got != len(names)+1 {
		t.Fatalf("%d commands, the test knows %d", got, len(names)+1)
	}
	for _, name := range names {
		s, _ := plain(t)
		s.Press(":")
		s.Type(name)
		s.Has(name)
		before := s.Text()
		// The second place is the row, the first the typed text.
		lines := strings.Split(before, "\n")
		for y, seen := 0, 0; y < len(lines); y++ {
			if x := strings.Index(lines[y], name); x >= 0 {
				if seen++; seen == 2 {
					s.ClickAt(len([]rune(lines[y][:x])), y)
					break
				}
			}
		}
		if !s.Quit && s.Text() == before {
			t.Errorf("a click on %q did nothing:\n%s", name, before)
		}
	}
}

func TestActionsRunByKeyButtonSearchAndOverview(t *testing.T) {
	ways := map[string]func(*tuitest.Screen){
		"key":      func(s *tuitest.Screen) { s.Press("e") },
		"button":   func(s *tuitest.Screen) { s.Click("edit") },
		"search":   func(s *tuitest.Screen) { s.Press(":"); s.Type("edit"); s.Press("enter") },
		"overview": func(s *tuitest.Screen) { s.Press("k"); s.Click("Changes the note.") },
	}
	for name, way := range ways {
		s, w := plain(t)
		way(s)
		if w.ran != 1 || !w.tabs[0].changed {
			t.Errorf("%s: ran %d times", name, w.ran)
		}
	}
	s, _ := plain(t)
	s.Click("actions")
	s.Press("end")
	s.Click("quit")
	if !s.Quit {
		t.Error("a click in the overview does not quit")
	}
}

func TestSameActionInTwoKindsOfTab(t *testing.T) {
	s, w := plain(t)
	w.shell.Open(tui.Target{Kind: "single", Path: "/x"}, tui.Here)
	s.Press("e", "k")
	s.Has("Changes the single.")
	s.Lacks("Changes the note.")
	s.Press("esc", ":")
	s.Type("edit single")
	s.Press("enter")
	if w.ran != 0 || w.ranSingle != 2 {
		t.Errorf("ran %d times as note and %d times as single", w.ran, w.ranSingle)
	}
}

func TestUnavailableActionSaysWhy(t *testing.T) {
	s, w := plain(t)
	s.Press("n")
	s.Has("The note is asleep.")
	s.Press("ctrl+pgdown")
	s.Has("Only one tab is open.")
	s.Press("ctrl+]")
	s.Has("No tab is open.")
	s.Press("e")
	if w.ran != 0 {
		t.Error("an action ran where it is not available")
	}
}

func TestChangedTabNeverClosesWithoutAQuestion(t *testing.T) {
	ways := map[string]func(*tuitest.Screen, *world){
		"key":     func(s *tuitest.Screen, _ *world) { s.Press("ctrl+]") },
		"command": func(s *tuitest.Screen, _ *world) { s.Press(":"); s.Type("close tab"); s.Press("enter") },
		"list":    func(s *tuitest.Screen, _ *world) { s.Press("f3", "ctrl+]") },
		"replace": func(s *tuitest.Screen, w *world) { open(s, w, "", "/srv/two", tui.Here) },
		"quit":    func(s *tuitest.Screen, _ *world) { s.Press("q") },
		"ctrl+c":  func(s *tuitest.Screen, _ *world) { s.Press("ctrl+c", "ctrl+c", "ctrl+c") },
	}
	for name, way := range ways {
		s, w := plain(t)
		s.Press("e")
		way(s, w)
		s.Has("Unsaved changes")
		if s.Quit || w.tabs[0].closed != 0 {
			t.Fatalf("%s: closed without an answer", name)
		}
		s.Press("enter", "esc")
		s.Lacks("Unsaved changes")
		if s.Quit || w.tabs[0].closed != 0 || len(w.tabs) != 1 {
			t.Fatalf("%s: closed after a no", name)
		}
		s.Press("esc")
		way(s, w)
		s.Press("y")
		if !s.Quit && w.tabs[0].closed != 1 {
			t.Errorf("%s: not closed after a yes, closed %d times", name, w.tabs[0].closed)
		}
	}
}

func TestTabsOpenSwitchMoveAndClose(t *testing.T) {
	s, w := plain(t)
	open(s, w, "web1", "/srv/two", tui.InNewTab)
	open(s, w, "", "/srv/three", tui.InNewTab)
	order := func(want ...string) {
		t.Helper()
		line, at := s.Text(), -1
		for _, title := range want {
			next := strings.Index(line, title)
			if next < at {
				t.Fatalf("want the order %v:\n%s", want, line)
			}
			at = next
		}
	}
	order("one", "two", "three")
	s.Press("ctrl+pgdown")
	s.Has("note /srv/one")
	s.Press("alt+shift+right")
	order("two", "one", "three")
	s.Click("two")
	s.Has("note /srv/two", "two · web1 ×]")
	s.Press("ctrl+]")
	s.Has("note /srv/one")
	open(s, w, "", "/srv/four", tui.Here)
	s.Has("note /srv/four")
	if w.tabs[0].closed != 1 || w.tabs[2].closed != 0 {
		t.Error("opening in the active tab must close exactly that one")
	}
}

func TestNewTabOpensTheMarkedEntry(t *testing.T) {
	s, w := plain(t)
	open(s, w, "web1", "/list", tui.Here)
	s.Press("t")
	s.Has("note /marked", "· web1 ×]")
	s.Press("t")
	if len(w.tabs) != 4 || w.tabs[3].target.Path != "/marked" {
		t.Errorf("a tab without a marked entry opens its own place again, got %+v", w.tabs)
	}
}

func TestSingleKindOpensOnce(t *testing.T) {
	s, w := plain(t)
	for range 2 {
		w.shell.Open(tui.Target{Kind: "single", Path: "/x"}, tui.InNewTab)
		s.Send(nil)
		s.Has("note /x")
	}
	w.shell.Open(tui.Target{Kind: "nope"}, tui.Here)
	s.Send(nil)
	s.Has("qfiles cannot open this here")
	if len(w.tabs) != 2 {
		t.Errorf("%d tabs were built, want 2", len(w.tabs))
	}
}

func TestTextInputKeepsItsLetters(t *testing.T) {
	s, w := plain(t)
	w.tabs[0].typing = true
	s.Type("qe:")
	s.Has("qe:")
	s.Press("f4")
	s.Has("Actions")
	s.Press("esc")
	s.Send(tea.PasteMsg{Content: "x"})
	if last := w.tabs[0].got[len(w.tabs[0].got)-1]; last != (tea.PasteMsg{Content: "x"}) || s.Quit || w.ran != 0 {
		t.Errorf("last message %v, quit %v, ran %d", last, s.Quit, w.ran)
	}
}

func TestTabGetsItsClicksAndHints(t *testing.T) {
	s, w := plain(t)
	s.Click("note /srv")
	r, ok := w.tabs[0].got[len(w.tabs[0].got)-1].(kit.MouseResult)
	if !ok || r.Item != "row" {
		t.Fatalf("got %+v", w.tabs[0].got)
	}
	s.Lacks("move")
	s.Click("take")
	if id, ok := w.tabs[0].got[len(w.tabs[0].got)-1].(kit.ActionID); !ok || id != tui.ActEnter {
		t.Fatalf("got %+v", w.tabs[0].got)
	}
}

func TestMessagesReachOnlyTheirTab(t *testing.T) {
	s, w := plain(t)
	open(s, w, "", "/srv/two", tui.InNewTab)
	answer := func() tea.Msg { return "done" }
	cmd := w.shell.For(w.tabs[0], tea.Batch(answer, answer))
	for _, one := range cmd().(tea.BatchMsg) {
		s.Send(one())
	}
	if len(w.tabs[0].got) != 2 || len(w.tabs[1].got) != 0 {
		t.Errorf("got %v and %v", w.tabs[0].got, w.tabs[1].got)
	}
	s.Press("ctrl+pgup", "ctrl+]")
	s.Send(w.shell.For(w.tabs[0], answer)())
	if len(w.tabs[0].got) != 2 {
		t.Error("a closed tab got a message")
	}
}

func TestBackgroundQuestions(t *testing.T) {
	s, w := plain(t)
	type result struct {
		text string
		err  error
	}
	ask := func(ctx context.Context, p tui.Prompt) chan result {
		got := make(chan result, 1)
		go func() { text, err := w.shell.Ask(ctx, p); got <- result{text, err} }()
		return got
	}
	secret := make(chan result, 1)
	go func() {
		text, err := w.shell.AskSecret(context.Background(), tui.Prompt{Title: "note.name", Question: "Password for web1", Secret: true})
		secret <- result{string(text), err}
	}()
	s.WaitFor("Password for web1")
	// A second question waits for its turn.
	ctx, cancel := context.WithCancelCause(context.Background())
	second := ask(ctx, tui.Prompt{Title: "note.name", Question: "Trust web2?", Consequence: "Its key is stored."})
	s.Type("hunter")
	s.Lacks("hunter", "Trust web2?")
	s.Press("enter")
	if r := <-secret; r.text != "hunter" || r.err != nil {
		t.Errorf("got %+v", r)
	}
	s.WaitFor("Trust web2?")
	gone := errors.New("connection lost")
	cancel(gone)
	if r := <-second; !errors.Is(r.err, gone) {
		t.Errorf("got %+v", r)
	}
	for strings.Contains(s.Text(), "Trust web2?") {
		s.Receive()
	}
	third := ask(context.Background(), tui.Prompt{Title: "note.name", Question: "Trust web3?", Consequence: "Its key is stored."})
	s.WaitFor("Trust web3?")
	s.Press("enter", "esc")
	if r := <-third; !errors.Is(r.err, tui.ErrDeclined) {
		t.Errorf("got %+v", r)
	}
	// A prompt the dialog cannot show must not keep its caller waiting.
	broken := ask(context.Background(), tui.Prompt{Title: "note.name", Question: "No consequence?"})
	s.Receive()
	if r := <-broken; !errors.Is(r.err, tui.ErrDeclined) {
		t.Errorf("got %+v", r)
	}
}

// askTrust puts a question from the background.
func askTrust(s *tuitest.Screen, w *world) chan error {
	got := make(chan error, 1)
	go func() {
		_, err := w.shell.Ask(context.Background(), tui.Prompt{Title: "note.name", Question: "Trust web1?", Consequence: "Its key is stored."})
		got <- err
	}()
	s.Receive()
	return got
}

func unanswered(t *testing.T, got chan error) {
	t.Helper()
	select {
	case err := <-got:
		t.Fatalf("a stray key answered: %v", err)
	default:
	}
}

// TestSuddenQuestionTakesNoStrayKey lets a question come up under someone who is busy with something else.
func TestSuddenQuestionTakesNoStrayKey(t *testing.T) {
	// While text is typed the question waits outside, and every letter reaches the text.
	s, w := plain(t)
	w.tabs[0].typing = true
	got := askTrust(s, w)
	s.Wait(time.Minute)
	s.Type("my")
	s.Press("enter")
	unanswered(t, got)
	s.Lacks("Trust web1?")
	s.Has("question: F8")
	if w.tabs[0].typed != "my" {
		t.Errorf("the tab got %q", w.tabs[0].typed)
	}
	s.Press("f8")
	s.Has("Trust web1?")
	s.Press("y")
	if err := <-got; err != nil {
		t.Error(err)
	}
	s.Lacks("question: F8")

	// Once nothing takes the text any more, it shows by itself.
	s, w = plain(t)
	w.tabs[0].typing = true
	got = askTrust(s, w)
	w.tabs[0].typing = false
	s.Wait(time.Minute)
	s.Press("x")
	s.Has("Trust web1?")
	s.Press("y")
	unanswered(t, got)

	// The same over something else that is open.
	s, w = plain(t)
	s.Press(":")
	got = askTrust(s, w)
	s.Press("y")
	unanswered(t, got)
	s.Press("f8")
	s.Press("y")
	if err := <-got; err != nil {
		t.Error(err)
	}
}

func TestSuddenQuestionWaitsForAPause(t *testing.T) {
	s, w := plain(t)
	got := askTrust(s, w)
	s.Has("Trust web1?")
	for range 5 {
		s.Wait(500 * time.Millisecond)
		s.Press("y")
	}
	unanswered(t, got)
	s.Wait(time.Second)
	s.Press("y")
	if err := <-got; err != nil {
		t.Error(err)
	}
}

func TestClipboard(t *testing.T) {
	const plainSeq = "\x1b]52;c;aGk=\x07"
	for _, c := range []struct {
		tmux bool
		want string
	}{{false, plainSeq}, {true, plainSeq + "\x1bPtmux;\x1b" + plainSeq + "\x1b\\"}} {
		term := tuitest.Plain
		term.Tmux = c.tmux
		s, w := start(t, term, 100, 24, tui.Options{})
		s.Run(w.shell.Copy("hi"))
		s.Send(nil)
		if s.Raw != c.want {
			t.Errorf("tmux %v: %q, want %q", c.tmux, s.Raw, c.want)
		}
		s.Has("clipboard")
	}
}

func TestLanguageAndThemeAreKept(t *testing.T) {
	dir := t.TempDir()
	s, w := start(t, tuitest.Plain, 100, 24, tui.Options{Store: tuitest.Store(t, dir)})
	s.Press("T", "L")
	if got := w.shell.Preferences(); got.Theme != "terminal" || got.Language != "english" {
		t.Errorf("keys changed it to %+v", got)
	}
	s.Command("theme")
	s.Command("language")
	s.Has("Bearbeiten", "Aktionen")
	if w.tabs[0].got[len(w.tabs[0].got)-1] != (tui.LanguageChanged{}) {
		t.Error("the tab does not learn about the language")
	}
	again, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Store: tuitest.Store(t, dir)})
	again.Has("Bearbeiten")
	again.Command("language")
	again.Has("edit", "actions")
}

func TestGoldenScreens(t *testing.T) {
	color := tui.Terminal{Profile: kit.ProfileANSI16, Charset: kit.CharsetUnicode}
	ascii := tui.Terminal{Profile: kit.ProfileNone, Charset: kit.CharsetASCII}
	for _, c := range []struct {
		name          string
		term          tui.Terminal
		width, height int
		german        bool
		root          bool
		keys          []string
	}{
		{name: "tabs-80-en", term: tuitest.Plain, width: 80, height: 24},
		{name: "tabs-80-de", term: tuitest.Plain, width: 80, height: 24, german: true},
		{name: "tabs-160-en", term: tuitest.Plain, width: 160, height: 24, root: true},
		{name: "tabs-160-de", term: tuitest.Plain, width: 160, height: 24, german: true, root: true},
		{name: "tabs-80-16-colors", term: color, width: 80, height: 24, root: true},
		{name: "tabs-80-ascii", term: ascii, width: 80, height: 24, root: true},
		{name: "search-80-en", term: tuitest.Plain, width: 80, height: 24, keys: []string{":", "t", "a", "b"}},
		{name: "search-80-16-colors", term: color, width: 80, height: 24, keys: []string{":", "t", "a", "b"}},
		{name: "actions-80-de", term: tuitest.Plain, width: 80, height: 24, german: true, keys: []string{"k"}},
		{name: "help-80-en", term: tuitest.Plain, width: 80, height: 24, keys: []string{"?"}},
		{name: "help-80-de", term: tuitest.Plain, width: 80, height: 24, german: true, keys: []string{"?"}},
		{name: "quit-80-en", term: tuitest.Plain, width: 80, height: 24, keys: []string{"q"}},
		{name: "quit-80-16-colors", term: color, width: 80, height: 24, keys: []string{"q"}},
		{name: "quit-40-de", term: tuitest.Plain, width: 40, height: 12, german: true, keys: []string{"q"}},
		{name: "list-80-en", term: tuitest.Plain, width: 80, height: 24, keys: []string{"f3"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s, w := start(t, c.term, c.width, c.height, tui.Options{Root: c.root})
			if c.german {
				s.Command("language")
			}
			open(s, w, "web1", "/etc/nginx/nginx.conf", tui.InNewTab)
			open(s, w, "", "/etc/fstab", tui.InNewTab)
			s.Press("ctrl+pgup", "e")
			s.Press(c.keys...)
			s.Golden(c.name)
		})
	}
}

func TestRunningAsAdministrator(t *testing.T) {
	s, _ := start(t, tuitest.Plain, 100, 24, tui.Options{Admin: true})
	s.Has("You are administrator")
	s.Lacks("root")
	s.Command("language")
	s.Has("Du bist Administrator")
}

func TestHelpOpensInBothLanguages(t *testing.T) {
	s, _ := plain(t)
	s.Press("?")
	s.Has("Start", "What qfiles is for")
	s.Press("esc")
	s.Command("language")
	s.Press("?")
	s.Has("Start", "Wofür qfiles da ist")
}

func TestHiddenQuestionTakesNoAnswer(t *testing.T) {
	s, _ := plain(t)
	s.Press("e", "q")
	s.Send(tea.WindowSizeMsg{Width: 39, Height: 24})
	s.Press("y", "enter", "esc")
	if s.Quit {
		t.Fatal("a question nobody sees was answered")
	}
	s.Send(tea.WindowSizeMsg{Width: 80, Height: 24})
	s.Has("Unsaved changes")
	s.Press("y")
	if !s.Quit {
		t.Error("the question takes no answer after the terminal grew")
	}
}

func TestSmallTerminal(t *testing.T) {
	s, _ := start(t, tuitest.Plain, 39, 24, tui.Options{})
	s.Has("The terminal is too small.")
	s.Press("q")
	if !s.Quit {
		t.Error("q must quit in a small terminal")
	}
}

// TestSecretLeavesTheDialog ends a prompt in every way and looks at what its dialog still holds.
func TestSecretLeavesTheDialog(t *testing.T) {
	s, w := plain(t)
	prompt := tui.Prompt{Title: "note.name", Question: "Password for web1", Secret: true}
	for _, key := range []string{"enter", "esc"} {
		var got []byte
		answered, agreed := false, false
		s.Run(w.shell.TakeSecret(prompt, func(secret []byte, ok bool) tea.Cmd {
			got, agreed, answered = secret, ok, true
			return nil
		}))
		dialog := tui.OpenDialog(w.shell)
		s.Type("hünter")
		s.Press(key)
		want := map[string]string{"enter": "hünter"}[key]
		if !answered || agreed != (key == "enter") || string(got) != want || len(dialog.ValueBytes()) > 0 {
			t.Errorf("%s: answered %v, agreed %v, got %q, the dialog holds %q", key, answered, agreed, got, dialog.ValueBytes())
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() { _, err := w.shell.AskSecret(ctx, prompt); ended <- err }()
	s.WaitFor("Password for web1")
	dialog := tui.OpenDialog(w.shell)
	s.Type("hunter")
	cancel()
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	for strings.Contains(s.Text(), "Password for web1") {
		s.Receive()
	}
	if len(dialog.ValueBytes()) > 0 {
		t.Error("the dialog keeps the text of a question nobody waits for")
	}
}
