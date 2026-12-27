package jobs_test

import (
	"context"
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
)

func TestContextMenu(t *testing.T) {
	var q jobs.Queue
	s := start(t, &q, 100)
	wait := func(ctx context.Context, _ *jobs.Progress) error { <-ctx.Done(); return ctx.Err() }
	q.Add(jobs.Spec{Title: title("broken"), Run: func(_ context.Context, p *jobs.Progress) error {
		p.Fail("/srv/one", fsys.ErrPermission)
		return nil
	}})
	s.WaitFor("Not complete: broken")
	first := q.Add(jobs.Spec{Title: title("first"), Run: wait, Hosts: []string{"a"}})
	s.WaitFor("first")
	q.Add(jobs.Spec{Title: title("second"), Run: wait, Hosts: []string{"b"}})
	s.WaitFor("second")
	s.Press("home")
	s.RightClick("  first")
	// A job that has nothing to tell yet does not open.
	if got := s.MenuNames(); !slices.Equal(got, []string{"cancel"}) {
		t.Errorf("the menu of a running job holds %q", got)
	}
	s.Press("x")
	s.WaitFor("Stopped: first")
	for _, j := range q.List() {
		if j.Active() == (j.ID == first) && j.State != jobs.Failed {
			t.Errorf("job %d is %v", j.ID, j.State)
		}
	}
	s.RightClick("  broken")
	if got := s.MenuNames(); !slices.Contains(got, "open") || slices.Contains(got, "cancel") {
		t.Errorf("the menu of a job that failed holds %q", got)
	}
	s.Press("enter")
	s.Has("/srv/one")
}
