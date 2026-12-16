package tui

import (
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// Run opens the interface on out and returns when the person quits. The caller makes sure that input and output
// are a terminal.
func Run(out io.Writer, environ []string, opts Options) error {
	m, err := New(opts, Terminal{
		Profile: kit.DetectColorProfile(out, environ), Charset: kit.DetectCharsetMode(environ), Tmux: insideTmux(environ), Environ: environ,
	})
	if err != nil {
		return err
	}
	filter := kit.NewInputFilter(nil)
	program := tea.NewProgram(m, tea.WithFilter(filter.Filter), tea.WithOutput(out), tea.WithEnvironment(environ))
	filter.Attach(program.Send)
	m.Attach(program.Send)
	stop := onHangup(program)
	_, err = program.Run()
	stop()
	m.Close()
	if dir := m.LastFolder(); dir != "" && opts.Leave != nil && err == nil {
		opts.Leave(dir)
	}
	return err
}

// hangupTime is how long the program may take to end by itself once its terminal is gone.
const hangupTime = 2 * time.Second

// onHangup ends the program when the terminal goes, as with the SSH connection it runs in. Unlike SIGTERM nothing else
// takes this signal, which would end the process at once.
func onHangup(program *tea.Program) (stop func()) {
	hung, over := make(chan os.Signal, 1), make(chan struct{})
	signal.Notify(hung, syscall.SIGHUP)
	go func() {
		select {
		case <-hung:
		case <-over:
			return
		}
		go program.Quit()
		select {
		case <-time.After(hangupTime):
			program.Kill()
		case <-over:
		}
	}()
	// The signal stays caught: what follows the end of the program must not be cut off.
	return func() { close(over) }
}

// insideTmux also finds a tmux on the near side of an SSH connection, which shows only in TERM.
func insideTmux(environ []string) bool {
	for _, e := range environ {
		name, value, _ := strings.Cut(e, "=")
		if name == "TMUX" && value != "" || name == "TERM" && strings.HasPrefix(value, "tmux") {
			return true
		}
	}
	return false
}

// clipboardSequence is OSC 52 with text. By default tmux drops the sequence of a program, so inside tmux it goes
// out a second time in the form tmux passes on: one works with set-clipboard, the other with allow-passthrough.
func clipboardSequence(text string, tmux bool) string {
	seq := ansi.SetSystemClipboard(text)
	if tmux {
		seq += ansi.TmuxPassthrough(seq)
	}
	return seq
}
