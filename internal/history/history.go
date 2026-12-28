// Package history remembers which places were visited on this device, how often and when last.
package history

import (
	"cmp"
	"context"
	"embed"
	"io/fs"
	"path/filepath"
	"slices"
	"time"

	"github.com/castrowithcee/qatlas-kit/sqlite"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

//go:embed migrations/*.sql
var scripts embed.FS

// Kind is what a place is. A folder and the project in it are two places.
type Kind string

const (
	Folder  Kind = "folder"
	File    Kind = "file"
	Project Kind = "project"
)

var kinds = []Kind{Folder, File, Project}

// Place is what someone visits.
type Place struct {
	fsys.Location
	Kind Kind
	// Tab is the kind of tab that showed the place, empty for a folder.
	Tab string
}

// Entry is a visited place.
type Entry struct {
	Place
	Count int
	Last  time.Time
}

// History is the open database. It is safe for concurrent use, also by several qfiles.
type History struct{ db *sqlite.DB }

// Open opens the history in the folder dir, Store.Local, and creates it if needed.
func Open(dir string) (*History, error) {
	migrations, err := fs.Sub(scripts, "migrations")
	if err != nil {
		return nil, err
	}
	db, err := sqlite.Open(filepath.Join(dir, DatabaseFile), sqlite.Options{Migrations: migrations, Label: "history"})
	if err != nil {
		return nil, err
	}
	return &History{db}, nil
}

// Close releases the database.
func (h *History) Close() error { return h.db.Close() }

// Visit counts a visit of p at the time now.
func (h *History) Visit(ctx context.Context, p Place, now time.Time) error {
	_, err := h.db.SQL().ExecContext(ctx, `INSERT INTO places (host, path, kind, tab, count, last_visit) VALUES (?, ?, ?, ?, 1, ?)
		ON CONFLICT (host, path, kind) DO UPDATE SET count = count + 1, tab = excluded.tab, last_visit = max(last_visit, excluded.last_visit)`,
		p.Host, p.Path, p.Kind, p.Tab, now.UnixMilli())
	return err
}

// Recent returns at most limit places of a kind, the last visited first.
func (h *History) Recent(ctx context.Context, kind Kind, limit int) ([]Entry, error) {
	return h.list(ctx, kind, "last_visit DESC, count DESC, host, path", limit)
}

// Frequent returns at most limit places of a kind, the most visited first.
func (h *History) Frequent(ctx context.Context, kind Kind, limit int) ([]Entry, error) {
	return h.list(ctx, kind, "count DESC, last_visit DESC, host, path", limit)
}

// ranked is how many of the last and of the most visited places of a kind Ranked looks at.
const ranked = 200

// Ranked returns the places of every kind in one order, the likeliest next one first: each visit counts more the more
// recent the last one is. limits is how many of each kind there are at most, so that none pushes out another.
func (h *History) Ranked(ctx context.Context, limits map[Kind]int, now time.Time) ([]Entry, error) {
	var out []Entry
	order := func(a, b Entry) int { return cmp.Compare(b.score(now), a.score(now)) }
	for _, kind := range kinds {
		all, err := h.Recent(ctx, kind, ranked)
		if err != nil {
			return nil, err
		}
		frequent, err := h.Frequent(ctx, kind, ranked)
		if err != nil {
			return nil, err
		}
		recent := all
		for _, e := range frequent {
			if !slices.ContainsFunc(recent, func(r Entry) bool { return r.Location == e.Location }) {
				all = append(all, e)
			}
		}
		slices.SortStableFunc(all, order)
		out = append(out, all[:min(limits[kind], len(all))]...)
	}
	slices.SortStableFunc(out, order)
	return out, nil
}

func (e Entry) score(now time.Time) float64 {
	weight := 0.25
	switch age := now.Sub(e.Last); {
	case age < time.Hour:
		weight = 4
	case age < 24*time.Hour:
		weight = 2
	case age < 7*24*time.Hour:
		weight = 0.5
	}
	return weight * float64(e.Count)
}

func (h *History) list(ctx context.Context, kind Kind, order string, limit int) ([]Entry, error) {
	rows, err := h.db.SQL().QueryContext(ctx, "SELECT host, path, kind, tab, count, last_visit FROM places WHERE kind = ? ORDER BY "+order+" LIMIT ?", kind, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Entry
	for rows.Next() {
		var e Entry
		var last int64
		if err := rows.Scan(&e.Host, &e.Path, &e.Kind, &e.Tab, &e.Count, &last); err != nil {
			return nil, err
		}
		e.Last = time.UnixMilli(last)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Forget removes the place of a kind at l, such as one that no longer exists.
func (h *History) Forget(ctx context.Context, l fsys.Location, kind Kind) error {
	_, err := h.db.SQL().ExecContext(ctx, "DELETE FROM places WHERE host = ? AND path = ? AND kind = ?", l.Host, l.Path, kind)
	return err
}
