package search

import (
	"testing"

	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

func TestPointAtAResult(t *testing.T) {
	l, root := results{rows: []row{{path: "a"}, {path: "b"}}}, fsys.Location{Host: "web1", Path: "/srv"}
	r := kit.MouseResult{Item: l.rows[1].item(), Menu: true}
	first, ok := l.pointAt(r, root)
	if !ok || l.mark != 1 {
		t.Fatalf("got %v, %v, mark %d", first, ok, l.mark)
	}
	l.set([]row{{path: "new"}, {path: "newer"}, {path: "b"}})
	if again, ok := l.pointAt(r, root); !ok || again != first || l.mark != 2 {
		t.Errorf("got %v, %v, mark %d", again, ok, l.mark)
	}
	l.set([]row{{path: "a"}, {path: "c"}})
	if _, ok := l.pointAt(r, root); ok {
		t.Error("a result that is gone is still there")
	}
	if _, ok := l.pointAt(kit.MouseResult{Item: "1", Menu: true}, root); ok {
		t.Error("the place of a row names a result")
	}
}
