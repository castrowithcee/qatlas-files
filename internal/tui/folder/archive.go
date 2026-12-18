package folder

import (
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/archives"
	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	actArchive kit.ActionID = "folder.archive"

	fieldFormat kit.FieldID = "format"
)

func archiveActions() []tui.Action {
	pack := kit.Action{ID: actArchive, Level: kit.LevelLetter, DefaultKeys: []string{"M"}, Help: textArchive, Explain: textExplainArchive, Pages: []string{string(Kind)}}
	return []tui.Action{{Action: pack, Command: "make archive", Aliases: []string{"pack", "zip", "tar"}, Does: kit.CommandDo,
		Ready: func(t tui.Tab) kit.TextID {
			if p := t.(*Tab).here(); len(p.chosen()) == 0 {
				return p.unmarkedText(textNoEntry)
			}
			return ""
		},
		Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).askArchive() }}}
}

// askArchive asks for the name and format of an archive of the chosen entries, which goes into the shown folder.
func (t *Tab) askArchive() tea.Cmd {
	p := t.here()
	dir, paths := p.at.dir, p.chosen()
	name := path.Base(paths[0])
	if len(paths) > 1 {
		name = path.Base(path.Dir(paths[0]))
	}
	if name == "/" {
		name = "archive"
	}
	view, _, _ := t.opts.View.Load() // a file that cannot be read gives the defaults
	last := archives.Format(view.Archive)
	if !slices.Contains(archives.Formats, last) {
		last = archives.Formats[0]
	}
	var choices []kit.Choice
	for _, f := range archives.Formats {
		choices = append(choices, kit.Choice{ID: kit.ChoiceID(f), Text: "." + string(f)})
	}
	shown := typeable(name)
	return t.shell.AskForm(tui.FormPrompt{
		Screen: "folder/archive", Title: textArchiveTitle, Yes: textArchiveYes, Replace: len([]rune(shown)),
		Fields: []kit.FormField{
			{ID: fieldName, Kind: kit.FieldText, Label: textNameField, Hint: textArchiveHint, Value: kit.FormValue{Text: shown}},
			{ID: fieldFormat, Kind: kit.FieldChoice, Label: textArchiveFormat, Choices: choices, Value: kit.FormValue{Choice: kit.ChoiceID(last)}},
		},
		Check: func(values map[kit.FieldID]kit.FormValue) map[kit.FieldID]string {
			id := problemText(fileops.CheckName(values[fieldName].Text))
			whole, _ := archiveName(values)
			if id == "" {
				id = problemText(fileops.CheckName(whole))
			}
			if _, taken := p.infos[nameShown.Replace(whole)]; id == "" && taken && p.at.dir == dir {
				return map[kit.FieldID]string{fieldName: t.text(textArchiveTaken, whole)}
			}
			return p.wrongName(id)
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			whole, format := archiveName(values)
			t.keepFormat(format)
			t.pack(p.at.host, dir, whole, format, paths)
			return p.unselect()
		},
	})
}

// archiveName is the name with the ending of the format, which someone may have typed as well.
func archiveName(values map[kit.FieldID]kit.FormValue) (string, archives.Format) {
	format := archives.Format(values[fieldFormat].Choice)
	ending := "." + string(format)
	name := values[fieldName].Text
	if stem, ok := strings.CutSuffix(name, ending); ok && stem != "" {
		name = stem
	}
	return name + ending, format
}

func (t *Tab) keepFormat(f archives.Format) {
	if err := t.opts.View.Update(func(v *store.FolderView) error { v.Archive = string(f); return nil }); err != nil {
		t.shell.Notify(kit.MessageError, err.Error())
	}
}

// pack starts the job and marks the archive once it is there.
func (t *Tab) pack(host, dir, name string, format archives.Format, paths []string) {
	shell := t.shell
	work := archives.NewPack(archives.PackSpec{Host: host, Paths: paths, Dir: dir, Name: name, Format: format,
		Connect: t.opts.Connect, Programs: t.opts.Programs, Journal: t.opts.Journal})
	what := namer(shell, paths)
	t.start(jobs.Spec{Title: func() string { return shell.Text().Lookup(textArchiveJob, what(), name) }, Hosts: []string{host}, Run: work.Run,
		Ended: func(jobs.Status) {
			if at := work.Made(); at != "" {
				shell.Post(func() tea.Cmd {
					return shell.For(t, func() tea.Msg { return changed{host: host, dir: dir, at: at} })
				})
			}
		}}, map[fsys.Location]bool{{Host: host, Path: dir}: true})
}

const (
	textArchive        kit.TextID = "folder.archive"
	textExplainArchive kit.TextID = "folder.explain.archive"
	textArchiveTitle   kit.TextID = "folder.archive.title"
	textArchiveYes     kit.TextID = "folder.archive.yes"
	textArchiveHint    kit.TextID = "folder.archive.hint"
	textArchiveFormat  kit.TextID = "folder.archive.format"
	textArchiveTaken   kit.TextID = "folder.archive.taken"
	textArchiveJob     kit.TextID = "folder.job.archive"
)

func archiveEnglish() map[kit.TextID]string {
	return map[kit.TextID]string{
		textArchive:        "make archive",
		textExplainArchive: "Packs the selected entries into an archive in this folder.",
		textArchiveTitle:   "Make an archive",
		textArchiveYes:     "pack",
		textArchiveHint:    "The format adds the ending.",
		textArchiveFormat:  "Format",
		textArchiveTaken:   "%s is there already.",
		textArchiveJob:     "pack %s into %s",
	}
}

func archiveGerman() map[kit.TextID]string {
	return map[kit.TextID]string{
		textArchive:        "Archiv packen",
		textExplainArchive: "Packt die ausgewählten Einträge in ein Archiv in diesem Ordner.",
		textArchiveTitle:   "Archiv packen",
		textArchiveYes:     "Packen",
		textArchiveHint:    "Die Endung kommt vom Format.",
		textArchiveFormat:  "Format",
		textArchiveTaken:   "%s gibt es schon.",
		textArchiveJob:     "Packe %s in %s",
	}
}
