package jobs

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/archives"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// page is the open page: a list of the jobs, the newest first, and the marked one in detail below.
type page struct {
	board *board
	jobs  []jobs.Status
	list  *kit.List
	// broken is why there is no list, which is a mistake in this package.
	broken error
}

func newPage(b *board) *page {
	p := &page{board: b}
	p.build()
	return p
}

func (p *page) text(id kit.TextID, args ...any) string {
	return p.board.shell.Text().Lookup(id, args...)
}

func (p *page) build() {
	p.list, p.broken = kit.NewList(kit.ListSpec{
		Columns: []kit.Column{{Title: textColumnJob}, {Title: textColumnState}, {Title: textColumnDone, Right: true}, {Title: textColumnSpeed, Right: true, Optional: true}},
		Keys:    tui.ListKeys(), Menu: true, Empty: textNoJobs,
	}, p.board.shell.Keys(Kind), p.board.shell.Text())
	p.load()
}

func (p *page) load() {
	if p.broken != nil {
		return
	}
	p.jobs = p.board.queue.List()
	items := make([]kit.ListItem, 0, len(p.jobs))
	for i := range p.jobs {
		j := p.jobs[len(p.jobs)-1-i]
		done, speed := "", ""
		if j.Planned {
			done = fmt.Sprintf("%d%%", int(100*j.Share()))
		}
		if j.Speed > 0 {
			speed = fileinfo.Size(j.Speed) + "/s"
		}
		items = append(items, kit.ListItem{ID: kit.ItemID(strconv.Itoa(int(j.ID))), Cells: []string{j.Title(), p.text(stateTexts[j.State]), done, speed}})
	}
	p.broken = p.list.SetItems(items)
}

// marked is the job under the mark.
func (p *page) marked() (jobs.Status, bool) {
	if p.broken != nil {
		return jobs.Status{}, false
	}
	id, ok := p.list.Selected()
	for _, j := range p.jobs {
		if ok && strconv.Itoa(int(j.ID)) == string(id) {
			return j, true
		}
	}
	return jobs.Status{}, false
}

func (p *page) Info() tui.Info {
	return tui.Info{Target: tui.Target{Kind: Kind}, Title: p.text(textName)}
}

func (p *page) Draw(r tui.Room) (string, []kit.Target) {
	p.board.unseen = false
	p.load()
	if p.broken != nil {
		return kit.Escape(p.broken.Error()), nil
	}
	detail := p.detail(r.Styles, r.Width)
	height := min(len(p.jobs)+3, max(r.Height/2, 4))
	if len(detail) == 0 {
		height = r.Height
	}
	view, targets := p.list.View(r.Styles, r.Width, height)
	lines := strings.Split(view, "\n")
	room := r.Height - len(lines) - 1
	if len(detail) > room && room > 0 {
		// The last line leads to the rest.
		detail = append(detail[:room-1], r.Styles.Render(kit.StyleHint, r.Styles.Truncate(p.text(textMore), r.Width)))
	}
	if room > 0 && len(detail) > 0 {
		lines = append(append(lines, ""), detail...)
		lines = append(lines, p.output(r.Styles, r.Width, room-len(detail)-1)...)
	}
	return strings.Join(lines, "\n"), targets
}

// detail says how the marked job stands.
func (p *page) detail(styles kit.Styles, width int) []string {
	j, ok := p.marked()
	if !ok {
		return nil
	}
	line := func(style kit.TextStyle, text string) string {
		return "  " + styles.Render(style, styles.Truncate(kit.Escape(text), max(width-2, 0)))
	}
	out := []string{line(kit.StyleTitle, j.Title())}
	if j.Planned {
		out = append(out, "  "+styles.Bar(j.Share(), kit.BarNormal, max(min(width-4, 60), 0)))
	}
	if j.State != jobs.Waiting && !j.Steps {
		id := textCount
		if !j.Planned {
			id = textCounting
		}
		out = append(out, line(kit.StyleText, p.text(id, j.Files, j.TotalFiles, fileinfo.Size(j.Bytes), fileinfo.Size(j.TotalBytes))))
	}
	if j.State == jobs.Running && j.Now != "" {
		out = append(out, line(kit.StyleHint, j.Now))
	}
	if why := p.failures(j); len(why) > 0 {
		out = append(out, "")
		for _, one := range why {
			out = append(out, line(kit.StyleFail, one))
		}
	}
	return out
}

// output are the last lines the program of the marked job said, as many as fit into height.
func (p *page) output(styles kit.Styles, width, height int) []string {
	j, _ := p.marked()
	if len(j.Said) == 0 || height < 1 {
		return nil
	}
	out := []string{""}
	for _, line := range j.Said[max(len(j.Said)-height, 0):] {
		out = append(out, "  "+styles.Truncate(kit.Escape(line), max(width-2, 0)))
	}
	return out
}

// failures are what went wrong, one line each.
func (p *page) failures(j jobs.Status) []string {
	out := make([]string, 0, len(j.Failures)+1)
	if errors.Is(j.Err, archives.ErrIncomplete) {
		out = append(out, p.text(textNoArchive))
	}
	for _, f := range j.Failures {
		out = append(out, f.Path+": "+p.reason(f.Err))
	}
	// What git says about its refusal stands in the output.
	var refused *git.Error
	if len(j.Said) > 0 && errors.As(j.Err, &refused) && refused.Kind == nil {
		return out
	}
	if j.Err != nil && len(out) == 0 {
		out = append(out, p.reason(j.Err))
	}
	return out
}

func (p *page) reason(err error) string {
	for _, known := range []struct {
		kind error
		text kit.TextID
	}{{fileops.ErrIntoItself, textIntoItself}, {fileops.ErrSameFile, textSameFile}, {fileops.ErrSpecial, textSpecial}, {archives.ErrNothing, textNothingToPack}, {archives.ErrNoArchive, textNotAnArchive}, {fileops.ErrNoOrigin, textNoOrigin},
		{fileops.ErrUndone, textUndone}, {fileops.ErrBusy, textBusy}, {fileops.ErrGone, textGone}, {fsys.ErrChanged, textChanged},
		{fsys.ErrNoSpace, textNoSpace}, {fsys.ErrNotEmpty, textNotEmpty}, {fsys.ErrExist, textExists}, {git.ErrMissing, textNoGit}} {
		if errors.Is(err, known.kind) {
			return p.text(known.text)
		}
	}
	why := strings.Join(strings.Fields(fileinfo.Reason(p.board.shell.Text(), p.board.shell.Hosts(), err)), " ")
	if errors.Is(err, git.ErrLogin) {
		why += " " + p.text(textNoLogin)
	}
	return why
}

// told is everything that went wrong with j, and what its program said, with a title for it.
func (p *page) told(j jobs.Status) (lines []string, title kit.TextID) {
	if len(j.Said) > 0 {
		return append(p.failures(j), j.Said...), textOutputTitle
	}
	return p.failures(j), textFailuresTitle
}

// PointAt implements tui.EntryPointer. No second job of a queue gets the same number.
func (p *page) PointAt(r kit.MouseResult) (tui.Pointed, bool) {
	at, ok := tui.PointInList(p.list, r, func(id kit.ItemID) string { return string(id) })
	if j, known := p.marked(); ok && known {
		lines, _ := p.told(j)
		at.NoEnter = len(lines) == 0
	}
	return at, ok
}

// open shows what told returns for the marked job.
func (p *page) open() tea.Cmd {
	j, ok := p.marked()
	if !ok {
		return nil
	}
	why, title := p.told(j)
	if len(why) == 0 {
		return nil
	}
	return p.board.shell.Confirm(tui.Prompt{Screen: "jobs/output", Title: title, Question: j.Title(), Details: why, Notice: true}, nil)
}

func (p *page) Update(msg tea.Msg) tea.Cmd {
	if _, ok := msg.(tui.LanguageChanged); ok {
		p.build()
		return nil
	}
	if p.broken != nil {
		return nil
	}
	var opened kit.ItemID
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		opened, _ = p.list.Update(msg)
	case tea.PasteMsg:
		p.list.Paste(msg.Content)
	case kit.ActionID:
		opened, _ = p.list.Act(msg)
	case kit.MouseResult:
		if msg.WheelSteps != 0 {
			p.list.Wheel(msg.WheelSteps)
		} else {
			opened, _ = p.list.Click(msg)
		}
	}
	if opened != "" {
		return p.open()
	}
	return nil
}

func (p *page) Input() kit.InputFocus {
	if p.broken != nil {
		return kit.InputNavigation
	}
	return p.list.Input()
}

func (p *page) Hints() []kit.Hint {
	if p.broken != nil {
		return nil
	}
	return p.list.Hints()
}

func (p *page) Close() { p.board.page = nil }

// Back implements tui.Backer.
func (p *page) Back() bool {
	if p.broken != nil {
		return false
	}
	_, done := p.list.Act(kit.ActionBack)
	return done
}
