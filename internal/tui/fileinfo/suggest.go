package fileinfo

import (
	"context"
	"slices"
	"strings"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// maxSuggestions is how many names a path field offers at once.
const maxSuggestions = 200

// Matching are the entries of dir that start with begin, written behind lead, for a field that asks for a path. Hidden
// ones need a typed dot, or a first letter where the system hides them by itself.
func Matching(ctx context.Context, files fsys.FS, dir, lead, begin string) []kit.Suggestion {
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
			if strings.HasPrefix(info.Name, begin) && (begin != "" || !info.Hidden && !strings.HasPrefix(info.Name, ".")) {
				out = append(out, kit.Suggestion{Text: lead + info.Name, Continues: info.Mode.IsDir()})
			}
		}
	}
	slices.SortFunc(out, func(a, b kit.Suggestion) int { return strings.Compare(a.Text, b.Text) })
	return out
}
