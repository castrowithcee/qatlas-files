package viewer

import (
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

type looked struct {
	follow   int
	from, ex *excerpt.Excerpt
	replaced bool
	err      error
}

func (t *Tab) following() bool { return t.follow%2 == 1 }

// toggleFollow goes to the end and keeps up with it as the file grows.
func (t *Tab) toggleFollow() tea.Cmd {
	t.follow++
	if !t.following() {
		return nil
	}
	t.leavePicture()
	return tea.Batch(t.load(goal{how: goalEnd}), t.look())
}

// look reads what is new after a while.
func (t *Tab) look() tea.Cmd {
	ctx, s, every := fsys.Quiet(t.ctx), t.source(), t.opts.Every
	out := looked{follow: t.follow, from: t.page.ex}
	return t.shell.For(t, func() tea.Msg {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(every):
		}
		out.ex, out.replaced, out.err = s.Follow(ctx, out.from)
		// While a log is turned over, its name is gone or its content cut for a moment.
		if errors.Is(out.err, fsys.ErrNotExist) || errors.Is(out.err, fsys.ErrChanged) {
			out.err = nil
		}
		return out
	})
}

func (t *Tab) grown(msg looked) tea.Cmd {
	if msg.follow != t.follow {
		return nil
	}
	if msg.err != nil {
		t.follow++
		t.shell.Notify(kit.MessageError, t.text(textFollowEnded, strings.Join(strings.Fields(t.reason(msg.err)), " ")))
		return nil
	}
	// Another part of the file may have come meanwhile; the next look starts from that.
	if msg.ex == nil || msg.from != t.page.ex {
		return t.look()
	}
	to := goal{}
	if msg.replaced {
		t.stopHunt()
		t.page.ex, t.page.match = nil, excerpt.Span{}
		t.page.hex = excerpt.Binary(msg.ex.Data)
		t.shell.Notify(kit.MessageStatus, t.text(textReplaced))
	}
	if msg.replaced || t.page.atEnd() {
		to.how = goalEnd
	}
	// A part that still loads belongs to a place someone has gone to.
	return tea.Batch(t.take(msg.ex, to), t.look())
}
