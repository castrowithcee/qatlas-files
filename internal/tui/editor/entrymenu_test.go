package editor_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestContextMenuOfUnsaved(t *testing.T) {
	h := newHome(t, device(t, map[string]string{conf: config}))
	must(t, os.MkdirAll(h.dir, 0o700))
	for name, file := range map[string]string{"one": "/srv/one.conf", "two": "/srv/two.conf"} {
		text := `{"format":1,"kept":"` + when.Format(time.RFC3339) + `","path":"` + file + `"}`
		must(t, os.WriteFile(filepath.Join(h.dir, name+".a.json"), []byte(text), 0o600))
	}
	p := h.start("")
	p.Press("home")
	p.RightClick("two.conf")
	if got := p.MenuNames(); !slices.Equal(got, []string{"restore", "compare", "discard"}) {
		t.Errorf("the menu holds %q", got)
	}
	p.Press("d")
	p.Has("two.conf?")
	p.Wait(time.Second)
	p.Press("y")
	p.Has("one.conf")
	p.Lacks("two.conf")
	h.left(1)
}
