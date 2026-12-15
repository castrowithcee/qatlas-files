package history

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/store"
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
	often, late := store.Location{Path: "~/often"}, store.Location{Host: "web1", Path: "/late"}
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
