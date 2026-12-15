package folder

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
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
		blocks = append(blocks, fit(t.preview(r.Styles, preview), preview, r.Height))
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
		where := p.wanted.Path
		if where == "" {
			where = "~"
		}
		say := p.tab.text(textOpening, p.tab.shell.HostName(p.wanted.Host))
		if p.err != nil {
			say = p.tab.text(textFailed, p.tab.reason(p.err))
		}
		lines := []string{"  " + styles.Render(kit.StyleTitle, styles.Truncate(kit.Escape(p.tab.shell.HostName(p.wanted.Host)+" "+where), max(width-2, 0))), ""}
		for text := range strings.SplitSeq(say, "\n") {
			for line := range strings.SplitSeq(ansi.Wrap(kit.Escape(strings.TrimSpace(text)), max(width-4, 1), ""), "\n") {
				lines = append(lines, "  "+line)
			}
		}
		return lines, []kit.Target{{Rect: kit.Rect{Width: width, Height: height}, Zone: kit.ZoneRows}}
	}
	p.browser.SetFocused(active)
	view, targets := p.browser.View(styles, width, height-1)
	return append(strings.Split(view, "\n"), p.status(styles, width, active)), targets
}

// status is the line under a folder: the selection, else what the columns may have no room for. The folder that is
// not active says that copies go there.
func (p *pane) status(styles kit.Styles, width int, active bool) string {
	text, style := "", kit.StyleHint
	switch n := len(p.picked.files) + len(p.picked.folders); {
	case n > 0:
		text, style = p.tab.text(textPicked, n, bytes(p.picked.size)), kit.StyleActive
		if folders := len(p.picked.folders); folders > 0 {
			text += " " + p.tab.text(textPickedFolders, folders)
		}
	case !active:
		text = p.tab.text(textDestination)
	default:
		if _, info, ok := p.marked(); ok && !info.NameOnly {
			text = rights(info.Mode) + " " + owner(info) + ":" + group(info)
			if info.Mode.IsRegular() {
				text += "  " + bytes(info.Size)
			}
			if p.me.readOnly(info) {
				text += "  " + p.tab.text(textReadOnly)
			}
			if _, word := p.gitState(info.Name); word != "" {
				text += "  Git: " + p.tab.text(word)
			}
		}
	}
	return "  " + styles.Render(style, styles.Truncate(kit.Escape(text), max(width-2, 0)))
}

// preview describes the marked entry.
func (t *Tab) preview(styles kit.Styles, width int) []string {
	p := t.here()
	_, info, ok := p.marked()
	if !ok {
		return nil
	}
	room := max(width-2, 0)
	lines := []string{" " + styles.Render(kit.StyleTitle, styles.Truncate(kit.Escape(info.Name), room)), ""}
	for _, f := range t.facts(p, info) {
		label := kit.Pad(t.text(f.label), 11)
		lines = append(lines, " "+styles.Render(kit.StyleHint, label)+" "+styles.Truncate(kit.Escape(f.value), max(room-12, 0)))
	}
	return lines
}

type fact struct {
	label kit.TextID
	value string
}

func (t *Tab) facts(p *pane, info fsys.Info) []fact {
	out := []fact{{textKind, t.text(kindText(info))}}
	if info.NameOnly {
		return out
	}
	if _, word := p.gitState(info.Name); word != "" {
		out = append(out, fact{textGit, t.text(word)})
	}
	if info.Link != "" {
		out = append(out, fact{textTarget, info.Link})
	}
	if info.Mode.IsRegular() {
		out = append(out, fact{kit.TextFileColSize, bytes(info.Size)})
	}
	access := rights(info.Mode)
	if p.me.readOnly(info) {
		access += ", " + t.text(textReadOnly)
	}
	return append(out, fact{kit.TextFileColModified, info.ModTime.Local().Format("2006-01-02 15:04:05")},
		fact{kit.TextFileColRights, access}, fact{kit.TextFileColOwner, owner(info)}, fact{kit.TextFileColGroup, group(info)})
}

func kindText(info fsys.Info) kit.TextID {
	switch kindOf(info.Mode) {
	case kit.FileDir:
		return textKindFolder
	case kit.FileLink:
		return textKindLink
	}
	if info.Mode.IsRegular() {
		return textKindFile
	}
	return textKindSpecial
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
