package folder

import (
	"context"
	"path"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const fieldPath kit.FieldID = "path"

// maxSuggestions is how many names the path field offers at once.
const maxSuggestions = 200

// askPath asks for a place, which may lie on another host.
func (t *Tab) askPath() tea.Cmd {
	p := t.here()
	from := p.wanted
	if p.browser != nil {
		from = p.at.location()
		from.Path = strings.TrimSuffix(from.Path, "/") + "/"
	}
	known := map[string]fsys.FS{}
	for _, one := range t.panes {
		if one.files != nil {
			known[one.at.host] = one.files
		}
	}
	return t.shell.AskForm(tui.FormPrompt{
		Title: textGoTitle, Yes: textGoYes,
		Fields: []kit.FormField{{ID: fieldPath, Kind: kit.FieldPath, Label: textPath, Hint: textPathHint, Value: kit.FormValue{Text: from.String()},
			Path: kit.PathSpec{Kind: kit.PathFiles}}},
		Complete: func(ctx context.Context, load kit.PathLoad) kit.PathResult {
			return kit.PathResult{Token: load.Token, Entries: suggest(ctx, known, from, load.Typed)}
		},
		Done: func(values map[kit.FieldID]kit.FormValue) tea.Cmd {
			loc, err := readPlace(values[fieldPath].Text, from)
			if err != nil {
				t.shell.Notify(kit.MessageError, err.Error())
				return nil
			}
			return p.open(loc, stepNew)
		},
	})
}

// readPlace reads typed as scp does. A path that begins with neither "/" nor "~" lies below from.
func readPlace(typed string, from fsys.Location) (fsys.Location, error) {
	loc, err := fsys.ParseLocation(strings.TrimSpace(typed))
	if err != nil || loc.Host != "" || strings.HasPrefix(loc.Path, "/") || strings.HasPrefix(loc.Path, "~") {
		return loc, err
	}
	return fsys.Location{Host: from.Host, Path: path.Join(from.Path, loc.Path)}, nil
}

// suggest lists the folder typed ends in. It asks only the hosts in known, since a connection while someone still
// types the name of a host would be a surprise.
func suggest(ctx context.Context, known map[string]fsys.FS, from fsys.Location, typed string) []kit.Suggestion {
	cut := strings.LastIndexAny(typed, "/:") + 1
	lead, begin := typed[:cut], typed[cut:]
	at := from
	if lead != "" {
		loc, err := readPlace(lead, from)
		if err != nil {
			return nil
		}
		at = loc
	}
	files := known[at.Host]
	if files == nil {
		return nil
	}
	dir, err := absolute(ctx, files, at.Path)
	if err != nil {
		return nil
	}
	return matching(ctx, files, dir, lead, begin)
}

// matching are the entries of dir that start with begin, written behind lead. Hidden ones need a typed dot.
func matching(ctx context.Context, files fsys.FS, dir, lead, begin string) []kit.Suggestion {
	listing, err := files.List(fsys.Quiet(ctx), dir)
	if err != nil {
		return nil
	}
	defer func() { _ = listing.Close() }()
	var out []kit.Suggestion
	for len(out) < maxSuggestions {
		infos, err := listing.Next(ctx)
		if err != nil {
			break
		}
		for _, info := range infos {
			if strings.HasPrefix(info.Name, begin) && (begin != "" || !strings.HasPrefix(info.Name, ".")) {
				out = append(out, kit.Suggestion{Text: lead + info.Name, Continues: info.Mode.IsDir()})
			}
		}
	}
	slices.SortFunc(out, func(a, b kit.Suggestion) int { return strings.Compare(a.Text, b.Text) })
	return out
}
