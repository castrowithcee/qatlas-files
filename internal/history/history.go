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

// Entry is a visited place.
type Entry struct {
	fsys.Location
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
	db, err := sqlite.Open(filepath.Join(dir, "history.db"), sqlite.Options{Migrations: migrations, Label: "history"})
	if err != nil {
		return nil, err
	}
	return &History{db}, nil
}

// Close releases the database.
func (h *History) Close() error { return h.db.Close() }

// Visit counts a visit of l at the time now.
func (h *History) Visit(ctx context.Context, l fsys.Location, now time.Time) error {
	_, err := h.db.SQL().ExecContext(ctx, `INSERT INTO visits (host, path, count, last_visit) VALUES (?, ?, 1, ?)
		ON CONFLICT (host, path) DO UPDATE SET count = count + 1, last_visit = max(last_visit, excluded.last_visit)`,
		l.Host, l.Path, now.UnixMilli())
	return err
}

// Recent returns at most limit places, the last visited first.
func (h *History) Recent(ctx context.Context, limit int) ([]Entry, error) {
	return h.list(ctx, "last_visit DESC, count DESC, host, path", limit)
}

// Frequent returns at most limit places, the most visited first.
func (h *History) Frequent(ctx context.Context, limit int) ([]Entry, error) {
	return h.list(ctx, "count DESC, last_visit DESC, host, path", limit)
}

// ranked is how many of the last and of the most visited places Ranked looks at.
const ranked = 200

// Ranked returns at most limit places, the likeliest next one first: each visit counts more the more recent the last
// one is.
func (h *History) Ranked(ctx context.Context, limit int, now time.Time) ([]Entry, error) {
	recent, err := h.Recent(ctx, ranked)
	if err != nil {
		return nil, err
	}
	frequent, err := h.Frequent(ctx, ranked)
	if err != nil {
		return nil, err
	}
	all := recent
	for _, e := range frequent {
		if !slices.ContainsFunc(recent, func(r Entry) bool { return r.Location == e.Location }) {
			all = append(all, e)
		}
	}
	slices.SortStableFunc(all, func(a, b Entry) int { return cmp.Compare(b.score(now), a.score(now)) })
	return all[:min(limit, len(all))], nil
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

func (h *History) list(ctx context.Context, order string, limit int) ([]Entry, error) {
	rows, err := h.db.SQL().QueryContext(ctx, "SELECT host, path, count, last_visit FROM visits ORDER BY "+order+" LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Entry
	for rows.Next() {
		var e Entry
		var last int64
		if err := rows.Scan(&e.Host, &e.Path, &e.Count, &last); err != nil {
			return nil, err
		}
		e.Last = time.UnixMilli(last)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Forget removes l, such as a place that no longer exists.
func (h *History) Forget(ctx context.Context, l fsys.Location) error {
	_, err := h.db.SQL().ExecContext(ctx, "DELETE FROM visits WHERE host = ? AND path = ?", l.Host, l.Path)
	return err
}
