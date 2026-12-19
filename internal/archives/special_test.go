//go:build unix

package archives

import (
	"context"
	"errors"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

func TestSpecialFilesStayOut(t *testing.T) {
	for _, host := range []string{"", "web"} {
		need(t, TarGz)
		p := newPlace(t)
		p.write(map[string]string{"in/a": "1"})
		must(t, syscall.Mkfifo(filepath.Join(p.dir, "in/pipe"), 0o600))
		spec := PackSpec{Host: host, Dir: p.dir, Name: "out", Paths: []string{p.dir + "/in"}, Format: TarGz, Programs: &Programs{}, Journal: p.journal,
			Connect: func(context.Context, string) (fsys.FS, error) { return p, nil }}
		work, queue := NewPack(spec), &jobs.Queue{}
		ended := make(chan jobs.Status, 1)
		id := queue.Add(jobs.Spec{Title: func() string { return "" }, Run: work.Run, Ended: func(s jobs.Status) { ended <- s }})
		s := <-ended
		if s.State != jobs.Failed || s.Err != nil || len(s.Failures) != 1 || !errors.Is(s.Failures[0].Err, fileops.ErrSpecial) || work.Made() != p.dir+"/out" {
			t.Errorf("%q: %+v", host, s)
		}
		if got := holds(t, p.FS, p.dir+"/out"); len(got) != 2 {
			t.Errorf("%q: %q", host, got)
		}
		queue.Retry(id)
		if s = <-ended; s.State != jobs.Done {
			t.Errorf("%q: again: %+v", host, s)
		}
		_, err := p.pack(t.Context(), host, "none", TarGz, "in/pipe")
		if !errors.Is(err, ErrNothing) {
			t.Errorf("%q: error %v", host, err)
		}
		p.only("in", "out")
	}
}
