package jobs_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/git"
	"github.com/castrowithcee/qatlas-files/internal/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
	jobstab "github.com/castrowithcee/qatlas-files/internal/tui/jobs"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

func start(t *testing.T, q *jobs.Queue, width int) *tuitest.Screen {
	t.Helper()
	return tuitest.New(t, tuitest.Plain, width, 24, tui.Options{Areas: []func(*tui.Shell) tui.Area{jobstab.Area(q)}})
}

func title(text string) func() string { return func() string { return text } }

func TestGoldenJobs(t *testing.T) {
	var q jobs.Queue
	hold, half := make(chan struct{}), make(chan struct{})
	defer close(hold)
	s := start(t, &q, 80)
	s.Golden("none-80-en")
	q.Add(jobs.Spec{Title: title("copy site to web1:/srv"), Run: func(_ context.Context, p *jobs.Progress) error {
		p.Plan(300, 4<<30)
		p.Planned()
		for range 12 {
			p.File()
		}
		for i, err := range []error{fsys.ErrPermission, fsys.ErrChanged, fileops.ErrSpecial, fsys.ErrNotExist, fsys.ErrPermission,
			fsys.ErrPermission, fsys.ErrPermission, fsys.ErrPermission, fsys.ErrPermission} {
			p.Fail(fmt.Sprintf("/home/me/site/part %d", i), err)
		}
		return nil
	}})
	s.WaitFor("Not complete: copy site")
	s.Golden("failed-80-en")
	s.Press("enter")
	s.Golden("failures-80-en")
	s.Press("esc")

	q.Add(jobs.Spec{Title: title("move logs to /mnt/backup"), Run: func(_ context.Context, p *jobs.Progress) error {
		p.Plan(40, 1<<20)
		p.Planned()
		p.Work("/var/log/nginx/access.log")
		p.File()
		p.Add(1 << 19)
		close(half)
		<-hold
		return nil
	}})
	<-half
	s.Command("jobs")
	s.WaitFor("jobs: 1, 50%")
	s.Press("home")
	s.Golden("running-80-en")
	s.Command("language")
	s.Golden("running-80-de")
	s = start(t, &q, 120)
	s.Press("home")
	s.WaitFor("jobs: 1, 50%")
	s.Golden("running-120-en")
}

// TestOutput shows what a program said to a job, and its refusal only once.
func TestOutput(t *testing.T) {
	var q jobs.Queue
	s := start(t, &q, 80)
	q.Add(jobs.Spec{Title: title("push main"), Run: func(_ context.Context, p *jobs.Progress) error {
		p.Step("", 0)
		for i := range 30 {
			p.Say(fmt.Sprintf("line %d", i))
		}
		p.Say("a hook said no")
		return &git.Error{Text: "a hook said no"}
	}})
	s.WaitFor("Not complete: push main")
	s.Command("jobs")
	s.Press("home")
	s.Golden("output-80-en")
	s.Press("enter")
	s.Has("Output", "line 0")
	s.Press("pgdown")
	s.Has("a hook said no")
}

// TestFailedLogin names the words of git and what helps.
func TestFailedLogin(t *testing.T) {
	var q jobs.Queue
	s := start(t, &q, 120)
	q.Add(jobs.Spec{Title: title("clone tool"), Run: func(context.Context, *jobs.Progress) error {
		return &git.Error{Text: "git@example.com: Permission denied (publickey).", Kind: git.ErrLogin}
	}})
	s.WaitFor("Not complete: clone tool")
	s.Command("jobs")
	s.Press("home", "enter")
	s.Has("Permission denied (publickey).", "ssh-keygen")
}

func TestActions(t *testing.T) {
	var q jobs.Queue
	s := start(t, &q, 100)
	s.Press("x")
	s.Has("The marked job has ended.")
	runs := 0
	q.Add(jobs.Spec{Title: title("first"), Run: func(ctx context.Context, _ *jobs.Progress) error {
		if runs++; runs == 1 {
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}})
	s.WaitFor("running")
	s.Press("E")
	s.Has("No job has ended.")
	s.Press("s")
	s.Has("Only a job that failed or was stopped can go on.")
	s.Press("x")
	s.WaitFor("Stopped: first")
	s.Press("s")
	s.WaitFor("Done: first")
	s.Press("E")
	s.Has("No job ran yet.")
}
