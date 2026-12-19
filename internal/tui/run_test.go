package tui_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-kit/i18n"
	"github.com/castrowithcee/qatlas-kit/ptytest"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// childEnv makes the test binary run the interface instead of the tests; its value is the folder of its files.
const childEnv = "QFILES_TEST_INTERFACE"

func TestMain(m *testing.M) {
	dir := os.Getenv(childEnv)
	if dir == "" {
		os.Exit(m.Run())
	}
	files, err := store.Open(dir)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	w := &world{}
	err = tui.Run(os.Stdout, os.Environ(), tui.Options{Store: files, Start: tui.Target{Path: "/srv/one"},
		Areas: []func(*tui.Shell) tui.Area{w.area, copyArea}})
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// copyArea copies "hi" with the standard key.
func copyArea(s *tui.Shell) tui.Area {
	return tui.Area{
		Actions: []tui.Action{{Action: tui.Standard(kit.ActionCopy), Command: "copy", Does: kit.CommandDo,
			Run: func(tui.Tab) tea.Cmd { return s.Copy("hi") }}},
		Texts: i18n.Catalogs[kit.TextID]{},
	}
}

func TestInterfaceAtATerminal(t *testing.T) {
	const plainSeq = "\x1b]52;c;aGk=\x07"
	const passed = "\x1bPtmux;\x1b" + plainSeq + "\x1b\\"
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		env  []string
		tmux bool
	}{
		{"plain with 16 colours", []string{"TERM=xterm"}, false},
		{"tmux", []string{"TERM=screen-256color", "TMUX=/tmp/tmux,1,0"}, true},
		{"tmux before ssh", []string{"TERM=tmux-256color"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.tmux {
				testwait.NotOnWindows(t, "Windows has no tmux")
			}
			env := append(c.env, childEnv+"="+t.TempDir(), "HOME="+t.TempDir(), "LANG=C.UTF-8")
			term, err := ptytest.Start(ptytest.Command{Path: self, Env: env})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = term.Close() })
			limit := testwait.Scaled(10 * time.Second)
			step := func(text, keys string) {
				t.Helper()
				if err := term.WaitForText(limit, text); err != nil {
					t.Fatalf("waiting for %q: %v\n%q", text, err, term.Output())
				}
				if _, err := term.Write([]byte(keys)); err != nil {
					t.Fatal(err)
				}
			}
			step("note /srv/one", "c")
			step(plainSeq, "q")
			if code, err := term.Wait(limit); err != nil || code != 0 {
				t.Fatalf("exit code %d, err %v\n%q", code, err, term.Output())
			}
			if got := strings.Contains(term.Output(), passed); got != c.tmux {
				t.Errorf("sequence for tmux written: %v, want %v\n%q", got, c.tmux, term.Output())
			}
		})
	}
}
