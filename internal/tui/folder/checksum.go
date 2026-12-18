package folder

import (
	"context"
	"errors"
	"path"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/checksum"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

const actChecksum kit.ActionID = "folder.checksum"

// maxSums is how many checksums the dialog shows. Copying takes all.
const maxSums = 100

func checksumActions() []tui.Action {
	return []tui.Action{{
		Action:  kit.Action{ID: actChecksum, Level: kit.LevelLetter, Help: textChecksum, Explain: textExplainChecksum, Pages: []string{string(Kind)}},
		Command: "checksum", Aliases: []string{"sha256", "hash"}, Does: kit.CommandDo,
		Run: func(t tui.Tab) tea.Cmd { return t.(*Tab).checksum() },
		Ready: func(t tui.Tab) kit.TextID {
			p := t.(*Tab).here()
			paths := p.chosen()
			if len(paths) == 0 {
				return p.unmarkedText(textNoEntry)
			}
			if at, info, ok := p.marked(); ok && len(paths) == 1 && paths[0] == at.Path && info.Mode.IsDir() {
				return textOnlyFiles
			}
			return ""
		},
	}}
}

// checksum computes the checksums of the chosen files in a job and then shows them.
func (t *Tab) checksum() tea.Cmd {
	p, shell, connect := t.here(), t.shell, t.opts.Connect
	host, dir, paths := p.at.host, p.at.dir, p.chosen()
	on := shell.HostName(host)
	what := namer(shell, paths)
	var results []checksum.Result
	t.opts.Jobs.Add(jobs.Spec{Title: func() string { return shell.Text().Lookup(textChecksumTitle, what()) }, Hosts: []string{host},
		Run: func(ctx context.Context, progress *jobs.Progress) error {
			files, err := connect(ctx, host)
			if err == nil {
				results, err = checksum.Sum(ctx, files, host != "", paths, progress)
			}
			return err
		},
		Ended: func(s jobs.Status) {
			if s.State == jobs.Done || len(s.Failures) > 0 {
				showSums(shell, on, dir, results)
			}
		}})
	return p.unselect()
}

// showSums shows the results until the person closes them or copies the checksums.
func showSums(s *tui.Shell, on, dir string, results []checksum.Result) {
	text := s.Text()
	p := tui.Prompt{Screen: "folder/checksum", Title: textChecksumsTitle, Yes: kit.TextKeyCopy, No: kit.TextHelpClose,
		Question: text.Lookup(textChecksumsOf, len(results), on), Consequence: text.Lookup(textChecksumsCopy)}
	var known []checksum.Result
	for i, r := range results {
		if r.Err == nil {
			known = append(known, r)
		}
		if i >= maxSums {
			continue
		}
		p.Details = append(p.Details, below(dir, r.Path))
		if r.Err != nil {
			p.Details = append(p.Details, "  "+sumReason(s, r.Err))
			continue
		}
		// The dialog is narrower than a checksum.
		half := len(r.Sum) / 2
		p.Details = append(p.Details, "  "+r.Sum[:half], "  "+r.Sum[half:])
	}
	if more := len(results) - maxSums; more > 0 {
		p.Details = append(p.Details, text.Lookup(textAndMore, more))
	}
	if len(known) == 0 {
		p.Notice, p.Consequence = true, ""
	}
	if _, err := s.Ask(context.Background(), p); err == nil {
		s.Post(func() tea.Cmd { return s.Copy(sumText(dir, known)) })
	}
}

func sumReason(s *tui.Shell, err error) string {
	switch {
	case errors.Is(err, fsys.ErrUnsupported):
		return s.Text().Lookup(textOnlyFiles)
	case errors.Is(err, fsys.ErrChanged):
		return s.Text().Lookup(textSumChanged)
	}
	return strings.Join(strings.Fields(fileinfo.Reason(s.Text(), s.Hosts(), err)), " ")
}

// below is name as seen from dir.
func below(dir, name string) string {
	if rest, ok := strings.CutPrefix(name, strings.TrimSuffix(dir, "/")+"/"); ok {
		return rest
	}
	return path.Clean(name)
}

var escapeName = strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`)

// sumText is the checksum alone for one file, and for several what sha256sum writes and checks.
func sumText(dir string, results []checksum.Result) string {
	if len(results) == 1 {
		return results[0].Sum
	}
	var out strings.Builder
	for _, r := range results {
		name := below(dir, r.Path)
		if escaped := escapeName.Replace(name); escaped != name {
			name = escaped
			out.WriteString(`\`)
		}
		out.WriteString(r.Sum + "  " + name + "\n")
	}
	return out.String()
}
