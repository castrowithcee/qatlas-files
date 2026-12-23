package folder

import (
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

// The widths from which each part has room. The list drops its columns by itself as it gets narrow.
const (
	previewFrom      = 100
	previewSplitFrom = 160
	splitFrom        = 60
)

// columns are the widths of the folders and of the preview, 0 for what does not show. One cell parts each two.
func (t *Tab) columns(width int) (folders [2]int, preview int) {
	if t.view.Preview {
		switch {
		case t.split && width >= previewSplitFrom:
			preview = width / 4
		case !t.split && width >= previewFrom:
			preview = min(width*2/5, 60)
		}
	}
	if preview > 0 {
		width -= preview + 1
	}
	if !t.split || width < splitFrom {
		folders[t.active] = width
		return folders, preview
	}
	folders[0] = (width - 1) / 2
	folders[1] = width - 1 - folders[0]
	return folders, preview
}

// Draw implements tui.Tab.
func (t *Tab) Draw(r tui.Room) (string, []kit.Target) {
	t.width = r.Width
	folders, preview := t.columns(r.Width)
	var blocks [][]string
	var targets []kit.Target
	x := 0
	for i, width := range folders {
		if width == 0 {
			continue
		}
		lines, inner := t.panes[i].draw(r.Styles, width, r.Height, i == t.active)
		blocks = append(blocks, fit(lines, width, r.Height))
		targets = append(targets, kit.OffsetTargets(ofPane(i, inner), x, 0)...)
		x += width + 1
	}
	if preview > 0 {
		blocks = append(blocks, fit(t.drawPreview(r.Styles, preview, r.Height), preview, r.Height))
	}
	line := r.Styles.Render(kit.StyleHint, "│")
	if r.Styles.Charset() == kit.CharsetASCII {
		line = r.Styles.Render(kit.StyleHint, "|")
	}
	rows := make([]string, r.Height)
	for y := range rows {
		cells := make([]string, len(blocks))
		for i, b := range blocks {
			cells[i] = b[y]
		}
		rows[y] = strings.Join(cells, line)
	}
	return strings.Join(rows, "\n"), targets
}

// fit makes lines exactly height lines of width cells.
func fit(lines []string, width, height int) []string {
	out := make([]string, height)
	for i := range out {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		out[i] = kit.Pad(kit.Clip(line, width), width)
	}
	return out
}

func (p *pane) draw(styles kit.Styles, width, height int, active bool) ([]string, []kit.Target) {
	if p.browser == nil {
		where := fsys.Native(p.wanted.Host, p.wanted.Path)
		if where == "" {
			where = "~"
		}
		say := p.tab.text(textOpening, p.tab.shell.HostName(p.wanted.Host))
		if p.err != nil {
			say = p.tab.text(textFailed, p.tab.reason(p.err))
		}
		head, _ := p.tab.shell.PlaceLine(styles, "  "+styles.Render(kit.StyleTitle, kit.Escape(p.tab.shell.HostName(p.wanted.Host)+" "+where)), nil, "", tui.Branch{}, width)
		lines := []string{head, ""}
		for text := range strings.SplitSeq(say, "\n") {
			for line := range strings.SplitSeq(ansi.Wrap(kit.Escape(strings.TrimSpace(text)), max(width-4, 1), ""), "\n") {
				lines = append(lines, "  "+line)
			}
		}
		return lines, []kit.Target{{Rect: kit.Rect{Width: width, Height: height}, Zone: kit.ZoneRows}}
	}
	p.height = height - 1
	p.browser.SetFocused(active)
	view, targets := p.browser.View(styles, width, height-1)
	lines := append(strings.Split(view, "\n"), p.status(styles, width, active))
	first := func(t kit.Target) bool { return t.Rect.Y == 0 && t.Rect.Height == 1 }
	var path []kit.Target
	for _, t := range targets {
		if first(t) {
			path = append(path, t)
		}
	}
	note := ""
	if p.at.archive != "" {
		note = p.tab.text(textInArchive)
	}
	lines[0], path = p.tab.shell.PlaceLine(styles, lines[0], path, note, p.branch(), width-1)
	return lines, append(slices.DeleteFunc(targets, first), path...)
}

// status is the line under a folder: the selection, else what the columns may have no room for. The folder that is
// not active says that copies go there.
func (p *pane) status(styles kit.Styles, width int, active bool) string {
	text, style := "", kit.StyleHint
	switch n := len(p.picked.files) + len(p.picked.folders); {
	case n > 0:
		text, style = p.tab.text(textPicked, n, fileinfo.Size(p.picked.size)), kit.StyleActive
		if folders := len(p.picked.folders); folders > 0 {
			text += " " + p.tab.text(textPickedFolders, folders)
		}
	case !active:
		text = p.tab.text(textDestination)
	case p.lost != "" && !p.browser.Loading():
		text, style = p.tab.text(textGone), kit.StyleWarn
	default:
		_, info, ok := p.marked()
		if ok && info.Mode&fs.ModeIrregular != 0 {
			text, style = p.tab.text(fileinfo.TextUnsafe), kit.StyleFail
		} else if ok && !info.NameOnly {
			var say []string
			say = append(say, p.rightsLine(info)...)
			if info.Mode.IsRegular() {
				say = append(say, fileinfo.Size(info.Size))
			}
			if p.at.archive == "" && p.me.readOnly(info) {
				say = append(say, p.tab.text(fileinfo.TextReadOnly))
			}
			text = strings.Join(say, "  ")
			if _, word := p.gitState(info.Name); word != "" {
				text += "  Git: " + p.tab.text(word)
			}
		}
	}
	return "  " + styles.Render(style, styles.Truncate(kit.Escape(text), max(width-2, 0)))
}

// drawPreview describes the marked entry and shows the start of its content.
func (t *Tab) drawPreview(styles kit.Styles, width, height int) []string {
	p := t.here()
	_, info, ok := p.marked()
	if !ok {
		return nil
	}
	room := max(width-2, 0)
	lines := []string{" " + styles.Render(kit.StyleTitle, styles.Truncate(kit.Escape(info.Name), room)), ""}
	var git []fileinfo.Fact
	if _, word := p.gitState(info.Name); word != "" {
		git = append(git, fileinfo.Fact{Label: textGit, Value: t.text(word)})
	}
	for _, line := range fileinfo.Draw(styles, t.shell.Text(), info, p.at.archive == "" && p.me.readOnly(info) && !p.sees(), room, git...) {
		lines = append(lines, " "+line)
	}
	for _, line := range fileinfo.DrawFacts(styles, t.shell.Text(), p.rightsFacts(info), room) {
		lines = append(lines, " "+line)
	}
	lines = append(lines, "")
	for _, line := range t.preview.Draw(t.shell, styles, t.shell.Text(), t.shell.Hosts(), room, height-len(lines)) {
		lines = append(lines, " "+line)
	}
	return lines
}

// The lists of both folders name their targets alike, and the wheel reports a zone alone. So each folder gets a zone
// of its own.
const paneZone = "folder."

// bareAction marks an action without an item, which the frame would run without saying where the click was.
const bareAction = "\x00folder"

func ofPane(i int, targets []kit.Target) []kit.Target {
	for j := range targets {
		targets[j].Zone = kit.FocusZone(paneZone + strconv.Itoa(i))
		if targets[j].Action != "" && targets[j].Item == "" {
			targets[j].Item = bareAction
		}
	}
	return targets
}

// fromPane is the result as the list of folder i expects it.
func fromPane(r kit.MouseResult) (int, kit.MouseResult, bool) {
	n, ok := strings.CutPrefix(string(r.Zone), paneZone)
	i, err := strconv.Atoi(n)
	if !ok || err != nil {
		return 0, r, false
	}
	r.Zone = kit.ZoneRows
	if r.Item == bareAction {
		r.Item = ""
	}
	return i, r, true
}
