package viewer

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const (
	fieldSearch kit.FieldID = "search"
	fieldPlace  kit.FieldID = "place"
)

// progress is news of a search, the last one with done.
type progress struct {
	hunt  int
	share float64
	done  bool
	found bool
	match excerpt.Span
	err   error
	more  <-chan progress
}

func (t *Tab) askSearch() tea.Cmd {
	return t.shell.AskForm(tui.FormPrompt{
		Title: textSearchTitle, Yes: kit.TextKeySearch,
		Fields: []kit.FormField{{ID: fieldSearch, Kind: kit.FieldText, Label: textSearchField, Value: kit.FormValue{Text: t.query}}},
		// The first typed text replaces what was searched before.
		Replace: len([]rune(t.query)),
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			t.query = values[fieldSearch].Text
			t.page.needle, t.page.match = excerpt.NewNeedle(t.query), excerpt.Span{}
			if t.page.needle == nil {
				t.stopHunt()
				return nil
			}
			return t.search(false)
		},
	})
}

// search goes to the next match behind the last one, or before it, and from the top of the screen without one.
func (t *Tab) search(back bool) tea.Cmd {
	t.stopHunt()
	from := t.page.top
	if m := t.page.match; m != (excerpt.Span{}) {
		from = m.Start
		if !back {
			from++
		}
	}
	ctx, stop := context.WithCancel(t.ctx)
	t.hunting, t.hunted = stop, 0
	t.hunt++
	hunt, s, needle := t.hunt, t.source(), t.page.needle
	news := make(chan progress)
	go func() {
		defer close(news)
		send := func(p progress) {
			p.hunt = hunt
			select {
			case news <- p:
			case <-ctx.Done():
			}
		}
		match, found, err := s.Find(ctx, needle, from, back, func(share float64) { send(progress{share: share}) })
		send(progress{done: true, match: match, found: found, err: err})
	}()
	return t.shell.For(t, listen(news))
}

// listen waits for the next news.
func listen(news <-chan progress) tea.Cmd {
	return func() tea.Msg {
		p, ok := <-news
		if !ok {
			return nil
		}
		p.more = news
		return p
	}
}

func (t *Tab) stopHunt() {
	if t.hunting != nil {
		t.hunting()
		t.hunting = nil
	}
}

func (t *Tab) hear(msg progress) tea.Cmd {
	if msg.hunt != t.hunt || t.hunting == nil {
		return nil
	}
	if !msg.done {
		t.hunted = msg.share
		return t.shell.For(t, listen(msg.more))
	}
	t.stopHunt()
	switch {
	case msg.err != nil:
		t.shell.Notify(kit.MessageError, fileinfo.Reason(t.shell.Text(), msg.err))
		return nil
	case !msg.found:
		t.shell.Notify(kit.MessageStatus, t.text(textNoMatch, kit.Escape(t.query)))
		return nil
	}
	return t.jump(goal{how: goalMatch, off: msg.match.Start, match: msg.match})
}

// askPlace asks for a place in the file.
func (t *Tab) askPlace() tea.Cmd {
	return t.shell.AskForm(tui.FormPrompt{
		Title: textGoTitle, Yes: textGoYes,
		Fields: []kit.FormField{{ID: fieldPlace, Kind: kit.FieldText, Label: textGoField, Hint: textGoHint}},
		Check: func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			if _, err := readPlace(values[fieldPlace].Text, 0); err != nil {
				return map[kit.FieldID]string{fieldPlace: t.text(textGoWrong)}
			}
			return nil
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			off, _ := readPlace(values[fieldPlace].Text, t.page.ex.Info.Size)
			return t.jump(goal{how: goalPlace, off: off})
		},
	})
}

// readPlace reads a share such as 50%, a byte such as 4096 or an address such as 0x1000 in a file of size bytes. A
// place past the end is the last byte.
func readPlace(typed string, size int64) (int64, error) {
	typed = strings.TrimSpace(typed)
	last := max(size-1, 0)
	if share, ok := strings.CutSuffix(typed, "%"); ok {
		n, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(share), ",", ".", 1), 64)
		if err != nil || math.IsNaN(n) || n < 0 || n > 100 {
			return 0, errors.New("no share")
		}
		return min(int64(float64(size)*n/100), last), nil
	}
	base := 10
	if rest, ok := strings.CutPrefix(strings.ToLower(typed), "0x"); ok {
		typed, base = rest, 16
	}
	n, err := strconv.ParseUint(typed, base, 63)
	return min(int64(n), last), err
}
