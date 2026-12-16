package folder_test

import (
	"context"
	"io"
	"path"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

// clones gives f a git that clones, and returns what it was called with. With refuse it fails and says that.
func clones(f *memfs.FS, refuse *string) (calls *[]string) {
	before := f.Command
	calls = &[]string{}
	f.Command = func(ctx context.Context, cmd fsys.Command) (int, error) {
		target := cmd.Args[len(cmd.Args)-1]
		switch {
		case cmd.Args[0] == "rm":
			return 0, f.Remove(ctx, target)
		case !slices.Contains(cmd.Args, "clone"):
			return before(ctx, cmd)
		}
		*calls = append(*calls, strings.Join(cmd.Args, " "))
		_, _ = io.WriteString(cmd.Stderr, "Receiving objects:  45% (9/20)\r")
		if *refuse != "" {
			_, _ = io.WriteString(cmd.Stderr, *refuse)
			return 128, nil
		}
		return 0, f.Create(ctx, path.Join(target, "README"), 0o644, strings.NewReader("x"))
	}
	return calls
}

func TestGoldenClone(t *testing.T) {
	for _, width := range []string{"80-en", "80-de"} {
		s := start(t, hosts{"": host(t)}, 80, 24, data)
		if width == "80-de" {
			s.Command("language")
		}
		s.Press("@")
		s.Type("git@example.com:group/tool.git")
		s.Golden("clone-" + width)
	}
}

func TestCloneIsPinnedAndOpens(t *testing.T) {
	web, refuse := host(t), ""
	calls := clones(web, &refuse)
	s := start(t, hosts{"": host(t), "web1": web}, 120, 24, tui.Target{Host: "web1", Path: "/srv/data"})
	s.Press("@")
	s.Has("Clone a repository", "~/repos", "web1")
	s.Send(tea.PasteMsg{Content: "https://me:secretword@example.com/group/tool.git"})
	s.Has("https://example.com/group/tool.git", "tool")
	s.Lacks("secretword", "me:")
	s.Press("enter")
	s.WaitFor("README")
	if len(*calls) != 1 || !strings.Contains((*calls)[0], "-- https://example.com/group/tool.git "+memfs.HomeDir+"/repos/.qfiles-clone-") {
		t.Errorf("git ran as %q", *calls)
	}
	if strings.Contains((*calls)[0], "secretword") {
		t.Errorf("the list of processes shows the password: %q", *calls)
	}
	pinned, _, err := s.files.Projects.Load()
	if err != nil || len(pinned.Projects) != 1 || pinned.Projects[0].Path != "~/repos/tool" || pinned.Projects[0].Host != "web1" {
		t.Errorf("pinned is %+v, %v", pinned, err)
	}
}

func TestCloneChecksWhatIsTyped(t *testing.T) {
	device, refuse := host(t), ""
	calls := clones(device, &refuse)
	s := start(t, hosts{"": device}, 100, 24, data)
	s.Press("@", "enter")
	s.Has("It must begin with https:// or ssh://")
	s.Type("ext::id")
	s.Press("enter")
	s.Has("It must begin with https:// or ssh://")
	s.Press("esc", "@")
	s.Type("https://u:pw@example.com/arc")
	s.Lacks("pw@")
	s.Press("tab")
	for range "~/repos" {
		s.Press("backspace")
	}
	s.Press("enter")
	s.Has("The folder must begin with / or ~/.")
	s.Type("/srv/data")
	s.Press("tab")
	s.Type("hive")
	s.Press("enter")
	// The name is there already, so the prompt comes back with everything in it.
	s.Has("Clone a repository", "This name is taken.", "https://example.com/arc", "/srv/data")
	if len(*calls) != 0 {
		t.Errorf("git ran: %q", *calls)
	}
}

func TestCloneTakesTheClipboard(t *testing.T) {
	s := start(t, hosts{"": host(t)}, 100, 24, data)
	s.Press("@")
	s.Send(tea.ClipboardMsg{Content: "a password"})
	s.Lacks("a password")
	s.Send(tea.ClipboardMsg{Content: "https://x:token@example.com/tool.git\n"})
	s.Has("https://example.com/tool.git")
	s.Lacks("token")
	s.Send(tea.ClipboardMsg{Content: "https://example.com/other.git"})
	s.Lacks("other")
	s.Press("esc")
	s.Send(tea.ClipboardMsg{Content: "https://example.com/other.git"})
	s.Lacks("other")
}

func TestCloneThatFails(t *testing.T) {
	device, refuse := host(t), "fatal: repository not found\n"
	clones(device, &refuse)
	s := start(t, hosts{"": device}, 100, 30, data)
	s.Press("@")
	s.Type("git@example.com:tool")
	s.Press("enter")
	s.WaitFor("Not complete: clone tool")
	s.Command("jobs")
	s.Has("fatal: repository not found")
	s.Lacks("files done")
	if pinned, _, _ := s.files.Projects.Load(); len(pinned.Projects) != 0 {
		t.Errorf("pinned is %+v", pinned)
	}
	refuse = ""
	s.Press("s")
	s.WaitFor("README")
}
