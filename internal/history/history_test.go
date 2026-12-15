package history

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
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
				if err := h.Visit(ctx, often, start.Add(time.Duration(i)*time.Second)); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	must(t, b.Visit(ctx, late, start.Add(time.Hour)))
	must(t, b.Close())
	frequent, err := a.Frequent(ctx, 1)
	if err != nil || len(frequent) != 1 || frequent[0] != (Entry{often, 40, start.Add(19 * time.Second)}) {
		t.Errorf("frequent %+v, %v", frequent, err)
	}
	recent, err := a.Recent(ctx, 9)
	if err != nil || len(recent) != 2 || recent[0].Location != late {
		t.Errorf("recent %+v, %v", recent, err)
	}
	must(t, a.Forget(ctx, late))
	if recent, _ := a.Recent(ctx, 9); len(recent) != 1 || recent[0].Location != often {
		t.Errorf("after forgetting: %+v", recent)
	}
	info, err := os.Stat(filepath.Join(dir, "history.db"))
	if err != nil || info.Mode().Perm() != 0o600 {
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
			must(t, h.Visit(ctx, fsys.Location{Path: path}, now.Add(-age)))
		}
	}
	visit("/old", 20, 30*24*time.Hour) // 5
	visit("/week", 12, 3*24*time.Hour) // 6
	visit("/today", 4, 5*time.Hour)    // 8
	visit("/now", 1, time.Minute)      // 4
	visit("/once", 1, 30*24*time.Hour)
	got, err := h.Ranked(ctx, 4, now)
	must(t, err)
	var paths []string
	for _, e := range got {
		paths = append(paths, e.Path)
	}
	if want := []string{"/today", "/week", "/old", "/now"}; !slices.Equal(paths, want) {
		t.Errorf("got %q, want %q", paths, want)
	}
}
