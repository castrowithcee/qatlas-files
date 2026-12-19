package main

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
	kittest "github.com/castrowithcee/qatlas-kit/tuitest"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// screen is one thing a person can look at, and the way to it in the invented world.
type screen struct {
	// id is the kind of a tab or page, with a word for a state of it, or the Screen of a window.
	id     string
	window bool
	// world, where not nil, changes the world before the start.
	world func(*world)
	// programs says that it takes a program of the person, which qfiles does not start on Windows yet.
	programs bool
	// keys lead there from the start, see stage.open.
	keys []string
}

// opener opens one screen again and again. Check first draws it at every size: for that one interface for each look is
// enough, as the person makes the terminal larger. From the first size that comes again it presses keys on an untouched
// program each time. They all have the same folder, which keeps the paths on the screen alike. They show neither
// icons nor colours, which only cost time: what a key does has to show without them too.
type opener struct {
	screen
	options kittest.Options
	dir     string
	opened  map[string]*stage
	drawn   map[string]bool
	using   bool
}

func (o *opener) open(tb testing.TB, env kittest.Env) *kittest.Program {
	if o.programs {
		testwait.NotOnWindows(tb, testwait.NoCommands)
	}
	if o.dir == "" {
		o.dir, o.options, o.opened, o.drawn = tb.TempDir(), o.screen.options(), map[string]*stage{}, map[string]bool{}
		tb.Cleanup(o.end)
	}
	look, size := string(env.Language)+strings.Join(env.Environ, " "), env.String()
	o.using = o.using || o.drawn[look+size]
	o.drawn[look+size] = true
	if o.using {
		look = size
	}
	st := o.opened[look]
	if st == nil || o.using && !st.back() {
		if o.using {
			o.end()
		}
		st = o.build(tb, env)
		o.opened[look] = st
	}
	p := kittest.Start(tb, actor{st}, env, o.options)
	return o.check(tb, p)
}

func (o *opener) build(tb testing.TB, env kittest.Env) *stage {
	w := &world{dir: filepath.Join(o.dir, strconv.Itoa(len(o.opened)))}
	w.must(os.RemoveAll(w.dir))
	w.must(os.Mkdir(w.dir, 0o700))
	st := newStage(tb.(*testing.T), func(later func(func())) tui.Model { return w.build(env, o.using, o.world, later) })
	st.open(w, env, o.keys)
	return st
}

// check fails where p is not on the screen.
func (o *opener) check(tb testing.TB, p *kittest.Program) *kittest.Program {
	if got := p.Model().(actor).seen.Screen; got != o.id && (o.window || !strings.HasPrefix(o.id, got+"/")) {
		tb.Fatalf("%s: the keys lead to %q:\n%s", p.Env(), got, ansi.Strip(p.View()))
	}
	return p
}

// end ends what is open.
func (o *opener) end() {
	for _, st := range o.opened {
		st.end()
	}
	clear(o.opened)
}

// changing is what differs without a difference: the recovery key of a vault, and the second in which a file was made, since
// an input without effect takes time as well.
var changing = regexp.MustCompile(`([A-Z0-9-]{2,8} ){2,}[A-Z0-9]+|\d\d:\d\d:\d\d`)

func (s screen) options() kittest.Options {
	seen := func(m tea.Model) tui.Seen { return m.(actor).seen }
	out := kittest.Options{
		Mouse:    func(m tea.Model) *kit.MouseMap { return seen(m).Mouse },
		Keys:     func(m tea.Model) *kit.Keymap { return seen(m).Keys },
		Hints:    func(m tea.Model) []kit.Hint { return seen(m).Hints },
		Input:    func(m tea.Model) kit.InputFocus { return seen(m).Input },
		Overview: func(m tea.Model) *kit.ActionOverview { return seen(m).Overview },
		Look:     func(m tea.Model) string { return seen(m).Look },
		State:    func(m tea.Model) string { return m.(actor).state },
	}
	if s.id == "system" || strings.HasPrefix(s.id, "vault/") {
		out.State = func(m tea.Model) string { return changing.ReplaceAllString(m.(actor).state, "") }
	}
	return out
}

// anyModel is an interface to ask about what all screens share.
func anyModel(t *testing.T) tui.Model {
	one := opener{screen: screen{id: "folder"}}
	return one.open(t, kittest.Env{Width: 80, Height: 24}).Model().(actor).model
}

// TestScreens runs the check of the kit over every screen.
func TestScreens(t *testing.T) {
	emptyWorld(t)
	percent := debug.SetGCPercent(800) // thousands of short-lived interfaces
	app := kittest.App{Languages: []i18n.Lang{i18n.English, i18n.German}, Width: 40, Height: 10, Catalogs: anyModel(t).Texts()}
	for _, s := range screens() {
		app.Screens = append(app.Screens, kittest.Screen{ID: s.id, Window: s.window, Settings: s.id == "settings", Open: (&opener{screen: s}).open})
	}
	t.Cleanup(func() { debug.SetGCPercent(percent) })
	kittest.Check(t, app)
}
