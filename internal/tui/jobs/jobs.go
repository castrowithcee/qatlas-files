// Package jobs shows the work in the background: how far each job is, and what it left out.
package jobs

import (
	"embed"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"

	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// Kind is the page of the jobs.
const Kind tui.Kind = "jobs"

// The actions of this area.
const (
	actOpen               = kit.ActionID(Kind)
	actStop  kit.ActionID = "jobs.stop"
	actRetry kit.ActionID = "jobs.retry"
	actClear kit.ActionID = "jobs.clear"
)

// refresh is how often the screen follows a running job.
const refresh = 250 * time.Millisecond

//go:embed help
var helpFiles embed.FS

// board is the area. Its methods belong to the event loop.
type board struct {
	shell *tui.Shell
	queue *jobs.Queue
	// page is the open one, else nil.
	page *page
	// known are the states the person was told of.
	known map[jobs.ID]jobs.State
	// unseen says that a job failed since the page was on the screen.
	unseen bool
}

// Area returns the area for q.
func Area(q *jobs.Queue) func(*tui.Shell) tui.Area {
	return func(s *tui.Shell) tui.Area {
		b := &board{shell: s, queue: q, known: map[jobs.ID]jobs.State{}}
		return tui.Area{
			Kinds: []tui.KindSpec{{Kind: Kind, Name: textName, Icon: icons.ClipboardList, Page: &tui.Page{Key: "j", Command: "jobs", Explain: textExplainOpen}, Open: func(tui.Target) (tui.Tab, tea.Cmd) {
				b.page = newPage(b)
				return b.page, nil
			}}},
			Actions: b.actions(),
			Texts:   texts(),
			Help:    tui.HelpPages(helpFiles),
			Mark:    b.mark,
			Work:    b.work,
			Start:   func() tea.Cmd { return func() tea.Msg { go b.watch(); return nil } },
		}
	}
}

func (b *board) actions() []tui.Action {
	on := func(id kit.ActionID, key, command string, help, explain kit.TextID, priority int, ready func(jobs.Status) bool, refuse kit.TextID,
		run func(jobs.ID)) tui.Action {
		return tui.Action{
			Action:  kit.Action{ID: id, Level: kit.LevelLetter, DefaultKeys: []string{key}, Help: help, Explain: explain, Pages: []string{string(Kind)}},
			Command: command, Does: kit.CommandDo, Priority: priority,
			Ready: func(t tui.Tab) kit.TextID {
				if j, ok := t.(*page).marked(); !ok || !ready(j) {
					return refuse
				}
				return ""
			},
			Run: func(t tui.Tab) tea.Cmd {
				j, _ := t.(*page).marked()
				run(j.ID)
				return b.show()
			},
		}
	}
	clearing := on(actClear, "E", "empty jobs", textClear, textExplainClear, 2, nil, "", func(jobs.ID) { b.queue.Clear() })
	clearing.Ready = func(tui.Tab) kit.TextID {
		for _, j := range b.queue.List() {
			if !j.Active() {
				return ""
			}
		}
		return textNoEnded
	}
	stop := on(actStop, "x", "cancel job", textStop, textExplainStop, 1, jobs.Status.Active, textNoActive, b.queue.Stop)
	retry := on(actRetry, "s", "start job", textRetry, textExplainRetry, 1, jobs.Status.CanRetry, textNoFailed, b.queue.Retry)
	stop.OnEntry, retry.OnEntry = tui.OneEntry, tui.OneEntry
	return []tui.Action{stop, retry, clearing}
}

// watch lets the screen follow the jobs. It runs beside the event loop until the interface ends.
func (b *board) watch() {
	for {
		changed := b.queue.Changed()
		// Only now does no change get lost between the look at the jobs and the wait for the next one.
		b.shell.Post(b.show)
		active := false
		for _, j := range b.queue.List() {
			active = active || j.State == jobs.Running
		}
		var tick <-chan time.Time
		if active {
			tick = time.After(refresh)
		}
		select {
		case <-changed:
		case <-tick:
		case <-b.shell.Ended():
			return
		}
	}
}

// show tells the person about jobs that have ended and brings the page up to date.
func (b *board) show() tea.Cmd {
	for _, j := range b.queue.List() {
		was, known := b.known[j.ID]
		b.known[j.ID] = j.State
		if known && was == j.State || j.Active() {
			continue
		}
		text := b.shell.Text()
		switch j.State {
		case jobs.Done:
			b.shell.Notify(kit.MessageStatus, text.Lookup(textTellDone, j.Title()))
		case jobs.Stopped:
			b.shell.Notify(kit.MessageStatus, text.Lookup(textTellStopped, j.Title()))
		case jobs.Failed:
			if _, here := b.shell.Active().(*page); !here {
				b.unseen = true
			}
			b.shell.Notify(kit.MessageError, text.Lookup(textTellFailed, j.Title()))
		}
	}
	if b.page != nil {
		b.page.load()
	}
	return nil
}

// mark stands in the header while jobs run, and after one failed until the page shows.
func (b *board) mark() (kit.StatusMark, bool) {
	var active int
	var share float64
	for _, j := range b.queue.List() {
		if j.Active() {
			active++
			share += j.Share()
		}
	}
	text, open := b.shell.Text(), actOpen
	if b.page != nil {
		open = "" // it would lead where the person is
	}
	switch {
	case active > 0:
		percent := fmt.Sprintf("%d%%", int(100*share/float64(active)))
		return kit.StatusMark{Kind: kit.StatusBusy, Text: text.Lookup(textMarkActive, active, percent), Short: []string{percent}, Action: open}, true
	case b.unseen:
		return kit.StatusMark{Kind: kit.StatusFail, Text: text.Lookup(textMarkFailed), Action: actOpen}, true
	}
	return kit.StatusMark{}, false
}

func (b *board) work() []string {
	var out []string
	for _, j := range b.queue.List() {
		if j.Active() {
			out = append(out, j.Title())
		}
	}
	return out
}
