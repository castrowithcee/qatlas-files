package project

import (
	"context"
	"errors"
	"path"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/excerpt"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/projects"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/viewer"
)

const (
	// blameLines and blameBytes are the most of a file that shows, so that a huge one does not fill the memory or keep git busy.
	blameLines = 20000
	blameBytes = 8 << 20
	// blameTime is how long git may take for the commits, which esc ends earlier.
	blameTime = 10 * time.Minute
)

// The states of a file that has nothing to blame.
var (
	errBlameNotFile = errors.New("not a regular file")
	errBlameNoRepo  = errors.New("not in a Git repository")
	errBlameBinary  = errors.New("a binary file")
	errBlameEmpty   = errors.New("an empty file")
)

type blamePhase uint8

const (
	// blameReading is the wait for the lines, blameLoading the wait for the commits behind the lines that show already.
	blameReading blamePhase = iota
	blameLoading
	blameDone
	blameStopped
	blameFailed
)

// blameView is one version of the file: the working tree, or the file as it was at a commit.
type blameView struct {
	// rev is the full ID of the commit, empty for the working tree. name is the path in the repository.
	rev, name string
	phase     blamePhase
	err       error
	lines     []string
	colors    [][]kit.TextSpan
	// info is the commit of each line once git has named them, else nil.
	info    []*git.BlameCommit
	cut     bool
	shallow bool
	// at is the line under the mark, top the first line on the screen and left the columns the text is moved by.
	at, top, left int
	// ctx and stop belong to the load that runs. ask counts the loads, and only the answer to the last one is of use.
	ctx  context.Context
	stop context.CancelFunc
	ask  int
}

// halt ends what loads.
func (v *blameView) halt() {
	if v.stop != nil {
		v.stop()
		v.stop = nil
	}
	v.ask++
}

func (v *blameView) running() bool { return v.phase == blameReading || v.phase == blameLoading }

// blameTab shows each line of a file with the commit that last changed it.
type blameTab struct {
	area *area
	at   tui.Target
	// ctx ends with the tab.
	ctx  context.Context
	stop context.CancelFunc

	files fsys.FS
	root  string
	// views are the versions from the newest to the oldest, and cur the one that shows.
	views []*blameView
	cur   int
	query string
	// needle is what a search looks for.
	needle *excerpt.Needle
	height int
}

func (a *area) openBlame(at tui.Target) (tui.Tab, tea.Cmd) {
	t := &blameTab{area: a, at: at, views: []*blameView{{}}}
	t.ctx, t.stop = context.WithCancel(context.Background())
	return t, t.load(t.views[0])
}

func (t *blameTab) view() *blameView { return t.views[t.cur] }

func (t *blameTab) text(id kit.TextID, args ...any) string { return t.area.text(id, args...) }

// blameText brings the lines of a version, and the place of the file where that was not known.
type blameText struct {
	view  *blameView
	ask   int
	files fsys.FS
	root  string
	name  string
	lines []string
	cut   bool
	err   error
}

// blamed brings the commits of the lines.
type blamed struct {
	view *blameView
	ask  int
	got  git.Blamed
	err  error
}

// blameColors brings the syntax colours of the lines.
type blameColors struct {
	view   *blameView
	ask    int
	colors [][]kit.TextSpan
}

// load reads the lines of v, and then asks git for their commits.
func (t *blameTab) load(v *blameView) tea.Cmd {
	v.halt()
	v.ctx, v.stop = context.WithTimeout(t.ctx, blameTime)
	v.phase, v.err = blameReading, nil
	ctx, ask, files, root, at, connect := v.ctx, v.ask, t.files, t.root, t.at, t.area.Connect
	rev, name := v.rev, v.name
	return t.area.shell.For(t, func() tea.Msg {
		out := blameText{view: v, ask: ask, files: files, root: root, name: name}
		ctx, end := fsys.AsOne(ctx)
		defer end()
		if out.files == nil {
			if out.files, out.err = connect(ctx, at.Host); out.err != nil {
				return out
			}
		}
		if out.root == "" {
			if out.root, out.name, out.err = locate(ctx, out.files, at.Path); out.err != nil {
				return out
			}
		}
		out.lines, out.cut, out.err = readLines(ctx, out.files, out.root, rev, out.name)
		return out
	})
}

// locate finds the repository of a regular file, and its path in it.
func locate(ctx context.Context, files fsys.FS, file string) (root, name string, err error) {
	if file, err = fsys.Absolute(ctx, files, file); err != nil {
		return "", "", err
	}
	info, err := files.Lstat(ctx, file)
	switch {
	case err != nil:
		return "", "", err
	case !info.Mode.IsRegular():
		return "", "", errBlameNotFile
	}
	found, ok := projects.Find(ctx, files, path.Dir(file))
	if !ok || !found.Git {
		return "", "", errBlameNoRepo
	}
	return found.Root, strings.TrimPrefix(file, strings.TrimSuffix(found.Root, "/")+"/"), nil
}

// readLines reads the first lines of a version. A line ends at "\n", and "\r" before it is no part of the line.
func readLines(ctx context.Context, files fsys.FS, root, rev, name string) ([]string, bool, error) {
	var data []byte
	var cut bool
	var err error
	if rev != "" {
		data, cut, err = git.Content(ctx, files, root, rev, name, blameBytes)
	} else {
		var e *excerpt.Excerpt
		if e, err = (excerpt.Source{Files: files, Path: path.Join(root, name)}).Head(ctx, blameBytes); err == nil {
			data, cut = e.Data, e.Info.Size > int64(len(e.Data))
		}
	}
	switch {
	case err != nil:
		return nil, false, err
	case excerpt.Binary(data):
		return nil, false, errBlameBinary
	}
	text := string(data)
	if i := strings.LastIndexByte(text, '\n'); cut && i >= 0 {
		text = text[:i+1] // the last line is only a part
	}
	if text == "" {
		return nil, false, errBlameEmpty
	}
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	if len(lines) > blameLines {
		lines, cut = lines[:blameLines], true
	}
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines, cut, nil
}

// takeText shows the lines and asks for the commits and the colours.
func (t *blameTab) takeText(msg blameText) tea.Cmd {
	v := msg.view
	if msg.ask != v.ask {
		return nil
	}
	if msg.err != nil {
		v.stop()
		v.phase, v.err, v.stop = blameFailed, msg.err, nil
		return nil
	}
	t.files, t.root, v.name = msg.files, msg.root, msg.name
	v.lines, v.cut, v.info, v.colors, v.phase = msg.lines, msg.cut, nil, nil, blameLoading
	v.at = max(min(v.at, len(v.lines)-1), 0)
	ctx, ask, files, root, rev := v.ctx, v.ask, t.files, t.root, v.rev
	return tea.Batch(t.colorize(v), t.area.shell.For(t, func() tea.Msg {
		got, err := git.Blame(ctx, files, root, rev, msg.name, len(msg.lines))
		return blamed{view: v, ask: ask, got: got, err: err}
	}))
}

// colorize colours the lines in the background, since that can take a while.
func (t *blameTab) colorize(v *blameView) tea.Cmd {
	name, text, ask := v.name, strings.Join(v.lines, "\n"), v.ask
	return t.area.shell.For(t, func() tea.Msg {
		return blameColors{view: v, ask: ask, colors: viewer.Colors(name, text)}
	})
}

// takeCommits names the commits of the lines. Where the file has changed since it was read, the lines are those of git.
func (t *blameTab) takeCommits(msg blamed) tea.Cmd {
	v := msg.view
	if msg.ask != v.ask {
		return nil
	}
	v.stop()
	v.stop = nil
	if msg.err != nil {
		v.phase, v.err = blameFailed, msg.err
		return nil
	}
	same := len(msg.got.Lines) == len(v.lines)
	lines := make([]string, len(msg.got.Lines))
	info := make([]*git.BlameCommit, len(lines))
	for i, l := range msg.got.Lines {
		lines[i], info[i] = strings.TrimSuffix(l.Text, "\r"), l.Commit
		same = same && lines[i] == v.lines[i]
	}
	v.phase, v.info, v.shallow = blameDone, info, msg.got.Shallow
	if same {
		return nil
	}
	v.lines, v.colors = lines, nil
	v.at = min(v.at, max(len(lines)-1, 0))
	return t.colorize(v)
}

// Reload implements tui.Worker. It reads the shown version again.
func (t *blameTab) Reload() tea.Cmd { return t.load(t.view()) }

// Workplace implements tui.Worker.
func (t *blameTab) Workplace() (tui.Workplace, bool) {
	if t.root == "" {
		return tui.Workplace{}, false
	}
	return tui.Workplace{Host: t.at.Host, Dir: t.root, Windows: t.files.Can(fsys.WindowsNames), Selected: []string{t.at.Path}}, true
}

// Selected implements tui.Selector: a new tab shows the file.
func (t *blameTab) Selected() (tui.Target, bool) {
	return tui.Target{Kind: t.area.File, Host: t.at.Host, Path: t.at.Path}, true
}

// Info implements tui.Tab.
func (t *blameTab) Info() tui.Info {
	return tui.Info{Target: t.at, Title: path.Base(t.at.Path), Place: t.at.Path}
}

// Close implements tui.Tab.
func (t *blameTab) Close() { t.stop() }

// Input implements tui.Tab.
func (t *blameTab) Input() kit.InputFocus { return kit.InputNavigation }

// Update implements tui.Tab.
func (t *blameTab) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case blameText:
		return t.takeText(msg)
	case blamed:
		return t.takeCommits(msg)
	case blameColors:
		if v := msg.view; msg.ask == v.ask && len(msg.colors) == len(v.lines) {
			v.colors = msg.colors
		}
	case blameCommit:
		return t.openCommit(msg)
	case repoChanged:
		if v := t.view(); msg.host == t.at.Host && msg.root == t.root && v.rev == "" {
			return t.load(v)
		}
	case tea.KeyPressMsg:
		return t.key(msg)
	case kit.ActionID:
		return t.act(msg)
	case kit.MouseResult:
		return t.mouse(msg)
	}
	return nil
}
