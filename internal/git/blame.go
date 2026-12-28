package git

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// The reasons Blame and Content refuse.
var (
	// ErrNotTracked means that the commit holds no file of that name: it is new, ignored or not in Git at all.
	ErrNotTracked = errors.New("the file is not in the commit")
	// ErrNoCommits means that the repository has no commit yet.
	ErrNoCommits = errors.New("the repository has no commit yet")
)

// BlameCommit is the commit that last changed a line.
type BlameCommit struct {
	// ID is all zeros for a line that is not committed yet.
	ID, Author, Summary string
	When                time.Time
	// File is the name of the file at the commit. Previous and PreviousFile are the commit before it and the name of the
	// file there, empty for the first version of the file.
	File, Previous, PreviousFile string
	// Boundary says that the history ends at this commit: its first one, or the first one a shallow clone has.
	Boundary bool
}

// Uncommitted says that the lines belong to the working tree.
func (c *BlameCommit) Uncommitted() bool { return strings.Trim(c.ID, "0") == "" }

// BlameLine is a line of a file, without its line break, with the commit that last changed it.
type BlameLine struct {
	Text   string
	Commit *BlameCommit
}

// Blamed is the answer of Blame.
type Blamed struct {
	Lines []BlameLine
	// Shallow says that the clone lacks the older part of its history.
	Shallow bool
}

// fullID is a commit as git names it in full.
var fullID = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// blameSettings keep the configuration from changing or running anything in a blame: it marks revisions to skip, names
// a mailmap elsewhere and a program to check signatures. The files of revisions to skip give way only to the
// option --ignore-revs-file, since git sorts an empty setting before them.
var blameSettings = []string{"blame.markIgnoredLines=false", "blame.markUnblamableLines=false",
	"mailmap.file=", "mailmap.blob=", "log.showSignature=false"}

// blameBase is the commit a blame starts from: rev, or the one that is checked out.
func blameBase(ctx context.Context, files fsys.FS, root, rev string) (string, error) {
	if rev != "" {
		if !fullID.MatchString(rev) {
			return "", &Error{Text: "the commit " + strconv.Quote(rev) + " is not a full ID"}
		}
		return rev, nil
	}
	var out strings.Builder
	end, err := look(ctx, files, root, nil, &out, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	switch {
	case err != nil:
		return "", err
	case end.code == 1:
		return "", ErrNoCommits
	case end.code != 0:
		return "", end.refusal()
	}
	return strings.TrimSpace(out.String()), nil
}

// Blame returns the first lines of the file name, a path below root, as it was at the commit rev, or in the working
// tree where rev is empty. Each line has the commit that last changed it, and renames of the file are followed. Like
// Read it changes nothing and runs nothing of the repository.
func Blame(ctx context.Context, files fsys.FS, root, rev, name string, lines int) (Blamed, error) {
	ctx = fsys.OwnRights(ctx)
	base, err := blameBase(ctx, files, root, rev)
	if err != nil {
		return Blamed{}, err
	}
	// Without this check git says only that the path is missing, in the language of the host.
	listed, err := run(ctx, files, root, nil, "ls-tree", "-z", "--name-only", base, "--", name)
	if err != nil {
		return Blamed{}, err
	}
	if listed == "" {
		return Blamed{}, ErrNotTracked
	}
	settings, err := noFilters(ctx, files, root)
	if err != nil {
		return Blamed{}, err
	}
	args := []string{"blame", "--porcelain", "--no-textconv", "--ignore-revs-file=", "-L", "1," + strconv.Itoa(max(lines, 1))}
	if rev != "" {
		args = append(args, rev)
	}
	out, err := run(ctx, files, root, append(settings, blameSettings...), append(args, "--", name)...)
	if err != nil {
		return Blamed{}, err
	}
	b := parseBlame(out)
	for _, l := range b.Lines {
		if !l.Commit.Uncommitted() && l.Commit.Previous == "" {
			shallow, err := run(ctx, files, root, nil, "rev-parse", "--is-shallow-repository")
			b.Shallow = err == nil && strings.TrimSpace(shallow) == "true"
			break
		}
	}
	return b, nil
}

var blameHead = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64}) \d+ \d+(?: \d+)?$`)

// parseBlame reads the porcelain output of git blame. A commit gives its details only with its first line.
func parseBlame(out string) Blamed {
	var b Blamed
	known := map[string]*BlameCommit{}
	var cur *BlameCommit
	for text := range strings.Lines(out) {
		text = strings.TrimSuffix(text, "\n")
		if line, ok := strings.CutPrefix(text, "\t"); ok {
			if cur != nil {
				b.Lines = append(b.Lines, BlameLine{Text: line, Commit: cur})
			}
			cur = nil
			continue
		}
		if m := blameHead.FindStringSubmatch(text); m != nil && cur == nil {
			if known[m[1]] == nil {
				known[m[1]] = &BlameCommit{ID: m[1]}
			}
			cur = known[m[1]]
			continue
		}
		if cur == nil {
			continue
		}
		cur.set(strings.Cut(text, " "))
	}
	return b
}

// set takes one line of details, such as "author Bea".
func (c *BlameCommit) set(key, value string, _ bool) {
	switch key {
	case "author":
		c.Author = strings.ToValidUTF8(value, "\uFFFD")
	case "author-time":
		seconds, _ := strconv.ParseInt(value, 10, 64)
		c.When = time.Unix(seconds, 0)
	case "summary":
		c.Summary = strings.ToValidUTF8(value, "\uFFFD")
	case "previous":
		c.Previous, c.PreviousFile, _ = strings.Cut(value, " ")
		c.PreviousFile = unquote(c.PreviousFile)
	case "filename":
		c.File = unquote(value)
	case "boundary":
		c.Boundary = true
	}
}

// unquote reads a name as git writes it where it holds a quote, a control character or a byte beyond ASCII.
func unquote(name string) string {
	if !strings.HasPrefix(name, `"`) {
		return name
	}
	if plain, err := strconv.Unquote(name); err == nil {
		return plain
	}
	return name
}

// capped keeps the first limit bytes and then ends the command.
type capped struct {
	bytes.Buffer
	limit int
	full  bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.Len()+len(p) > c.limit {
		c.Buffer.Write(p[:c.limit-c.Len()])
		c.full = true
		return 0, errFull
	}
	return c.Buffer.Write(p)
}

// Content returns the first limit bytes of the file name as it was at the commit rev, and whether more follows.
func Content(ctx context.Context, files fsys.FS, root, rev, name string, limit int) (data []byte, cut bool, err error) {
	ctx = fsys.OwnRights(ctx)
	base, err := blameBase(ctx, files, root, rev)
	if err != nil {
		return nil, false, err
	}
	listed, err := run(ctx, files, root, nil, "ls-tree", "-z", base, "--", name)
	if err != nil {
		return nil, false, err
	}
	// Mode, type and ID stand before the name, which a tab separates from them.
	f := strings.Fields(strings.SplitN(listed, "\t", 2)[0])
	if len(f) != 3 || f[1] != "blob" || !fullID.MatchString(f[2]) {
		return nil, false, ErrNotTracked
	}
	out := &capped{limit: limit}
	end, err := look(ctx, files, root, nil, out, "cat-file", "blob", f[2])
	switch {
	case errors.Is(err, errFull):
	case err != nil:
		return nil, false, err
	case end.code != 0:
		return nil, false, end.refusal()
	}
	return out.Bytes(), out.full, nil
}
