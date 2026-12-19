package history

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/castrowithcee/qatlas-kit/sqlite"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestVisits(t *testing.T) {
	ctx, dir := context.Background(), filepath.Join(t.TempDir(), "local")
	// Two open histories stand for two running qfiles.
	a, err := Open(dir)
	must(t, err)
	defer func() { _ = a.Close() }()
	b, err := Open(dir)
	must(t, err)
	often, late := fsys.Location{Path: "~/often"}, fsys.Location{Host: "web1", Path: "/late"}
	start := time.UnixMilli(1_700_000_000_000)
	var wg sync.WaitGroup
	for _, h := range []*History{a, b} {
		wg.Go(func() {
			for i := range 20 {
				if err := h.Visit(ctx, Place{Location: often, Kind: Folder}, start.Add(time.Duration(i)*time.Second)); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	must(t, b.Visit(ctx, Place{Location: late, Kind: Folder}, start.Add(time.Hour)))
	must(t, b.Close())
	frequent, err := a.Frequent(ctx, Folder, 1)
	if err != nil || len(frequent) != 1 || frequent[0] != (Entry{Place{often, Folder, ""}, 40, start.Add(19 * time.Second)}) {
		t.Errorf("frequent %+v, %v", frequent, err)
	}
	recent, err := a.Recent(ctx, Folder, 9)
	if err != nil || len(recent) != 2 || recent[0].Location != late {
		t.Errorf("recent %+v, %v", recent, err)
	}
	must(t, a.Forget(ctx, late, Folder))
	if recent, _ := a.Recent(ctx, Folder, 9); len(recent) != 1 || recent[0].Location != often {
		t.Errorf("after forgetting: %+v", recent)
	}
	info, err := os.Stat(filepath.Join(dir, "history.db"))
	if err != nil || testwait.OpenToOthers(info) {
		t.Errorf("mode %v, %v", info.Mode(), err)
	}
}

func TestRanked(t *testing.T) {
	ctx, now := context.Background(), time.UnixMilli(1_700_000_000_000)
	h, err := Open(t.TempDir())
	must(t, err)
	defer func() { _ = h.Close() }()
	visit := func(path string, count int, age time.Duration) {
		for range count {
			must(t, h.Visit(ctx, Place{Location: fsys.Location{Path: path}, Kind: Folder}, now.Add(-age)))
		}
	}
	visit("/old", 20, 30*24*time.Hour) // 5
	visit("/week", 12, 3*24*time.Hour) // 6
	visit("/today", 4, 5*time.Hour)    // 8
	visit("/now", 1, time.Minute)      // 4
	visit("/once", 1, 30*24*time.Hour)
	got, err := h.Ranked(ctx, map[Kind]int{Folder: 4}, now)
	must(t, err)
	var paths []string
	for _, e := range got {
		paths = append(paths, e.Path)
	}
	if want := []string{"/today", "/week", "/old", "/now"}; !slices.Equal(paths, want) {
		t.Errorf("got %q, want %q", paths, want)
	}
}

func TestFilesPushOutNoFolder(t *testing.T) {
	ctx, now := context.Background(), time.UnixMilli(1_700_000_000_000)
	h, err := Open(t.TempDir())
	must(t, err)
	defer func() { _ = h.Close() }()
	in := fsys.Location{Path: "/srv"}
	must(t, h.Visit(ctx, Place{in, Folder, ""}, now.Add(-30*24*time.Hour)))
	must(t, h.Visit(ctx, Place{in, Project, "project"}, now.Add(-time.Hour)))
	for i := range 500 {
		must(t, h.Visit(ctx, Place{fsys.Location{Path: fmt.Sprintf("/srv/%d", i)}, File, "editor"}, now))
	}
	// The last tab of a file counts, not the first.
	must(t, h.Visit(ctx, Place{fsys.Location{Path: "/srv/7"}, File, "viewer"}, now))
	got, err := h.Ranked(ctx, map[Kind]int{Folder: 5, File: 5, Project: 5}, now)
	must(t, err)
	if len(got) != 7 || got[0].Path != "/srv/7" || got[0].Tab != "viewer" || got[0].Count != 2 || got[5].Kind != Project || got[6].Kind != Folder {
		t.Errorf("got %+v", got)
	}
	must(t, h.Forget(ctx, in, Project))
	if left, _ := h.Recent(ctx, Folder, 5); len(left) != 1 {
		t.Errorf("forgetting a project takes its folder: %+v", left)
	}
}

// TestHistoryOfAnEarlierFormat opens a history that knows only folders.
func TestHistoryOfAnEarlierFormat(t *testing.T) {
	dir := t.TempDir()
	first, err := scripts.ReadFile("migrations/0001_visits.sql")
	must(t, err)
	db, err := sqlite.Open(filepath.Join(dir, "history.db"), sqlite.Options{Migrations: fstest.MapFS{"0001_visits.sql": {Data: first}}, Label: "history"})
	must(t, err)
	_, err = db.SQL().Exec("INSERT INTO visits VALUES ('web1', '/etc', 3, 1700000000000), ('', '/srv', 1, 1700000001000)")
	must(t, err)
	must(t, db.Close())
	h, err := Open(dir)
	must(t, err)
	defer func() { _ = h.Close() }()
	got, err := h.Recent(t.Context(), Folder, 9)
	want := []Entry{{Place{fsys.Location{Path: "/srv"}, Folder, ""}, 1, time.UnixMilli(1_700_000_001_000)},
		{Place{fsys.Location{Host: "web1", Path: "/etc"}, Folder, ""}, 3, time.UnixMilli(1_700_000_000_000)}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %+v, %v", got, err)
	}
}
