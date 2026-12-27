package folder_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/memfs"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
	"github.com/castrowithcee/qatlas-files/internal/tui"
)

const (
	me    = "/C:/Users/me"
	notes = me + "/notes.txt"
	// shut is read-only.
	shut = me + "/closed.txt"
)

var mine = tui.Target{Path: notes}

// grant changes the rights of an entry beside the interface.
func grant(t *testing.T, f *memfs.FS, name string, c winacl.Change) {
	t.Helper()
	was, err := f.Security(t.Context(), name)
	must(t, err)
	folder, err := f.Security(t.Context(), name[:strings.LastIndex(name, "/")])
	must(t, err)
	now, err := c.Of(was, &folder)
	must(t, err)
	must(t, f.SetSecurity(t.Context(), name, was, now))
}

// list writes the entries of name by account, level in hex and where they come from.
func list(t *testing.T, f *memfs.FS, name string) string {
	t.Helper()
	s, err := f.Security(t.Context(), name)
	must(t, err)
	entries, err := winacl.Entries(s)
	must(t, err)
	var out []string
	for _, e := range entries {
		one := map[bool]string{true: "-", false: "+"}[e.Deny] + fmt.Sprintf("%x", e.Mask) + " " + map[string]string{memfs.User: "user", memfs.Other: "other",
			memfs.Administrator: "admins", memfs.System: "system", memfs.Users: "users", memfs.Everyone: "everyone"}[e.SID]
		if e.Scope != 0 {
			one += fmt.Sprintf(" %x", e.Scope)
		}
		if e.Inherited {
			one += " inherited"
		}
		out = append(out, one)
	}
	return strings.Join(out, ", ")
}

func wantList(t *testing.T, f *memfs.FS, name, want string) {
	t.Helper()
	if got := list(t, f, name); got != want {
		t.Errorf("%s has\n%s, want\n%s", name, got, want)
	}
}

const (
	fromFolder   = "+1f01ff system inherited, +1f01ff admins inherited, +1f01ff user inherited"
	fromFolderIn = "+1f01ff system 3 inherited, +1f01ff admins 3 inherited, +1f01ff user 3 inherited"
	// finer is none of the levels.
	finer = 0x120081
)

// tabs goes n fields on.
func (s screen) tabs(n int) {
	for range n {
		s.Press("tab")
	}
}

// choose steps to the next choice that shows text, first those below and then from the top on.
func (s screen) choose(text string) {
	for i := range 16 {
		if i == 8 {
			s.Press("enter", "home", "enter")
		} else {
			s.Choose(1)
		}
		if strings.Contains(s.Text(), text) {
			return
		}
	}
	s.Has(text)
}

func TestGoldenSecurity(t *testing.T) {
	f := windowsHost(t)
	must(t, f.Mkdir(t.Context(), me+"/plans", 0o755))
	must(t, f.Create(t.Context(), me+"/plans/a.txt", 0o644, strings.NewReader("a")))
	grant(t, f, me+"/plans", winacl.Change{Add: []winacl.Entry{{SID: memfs.Other, Mask: winacl.Read.Mask(false), Scope: winacl.Everything}, {SID: memfs.Users, Mask: finer, Scope: winacl.Files | winacl.NotHere}}})
	for _, name := range []string{me, me + "/plans", notes, shut} {
		must(t, f.SetModTime(t.Context(), name, when))
	}
	s := start(t, hosts{"": f}, 100, 40, tui.Target{Path: me})
	s.Press("home", "a")
	s.Golden("security-folder-100-en")
	s.Press("pgdown", "tab")
	s.Golden("security-access-100-en")
	s.choose("allow modify: HOST")
	s.Press("pgdown")
	s.Type("users; nobody")
	s.Press("ctrl+s")
	s.Has("nobody: The host does not know this name.")
	s.Golden("security-new-100-en")
	s.Press("esc")
	s.Command("language")
	s.Press("a", "pgdown")
	s.Golden("security-access-100-de")
	for _, size := range [][2]int{{60, 24}, {40, 14}} {
		s := start(t, hosts{"": f}, size[0], size[1], tui.Target{Path: me})
		s.Press("home", "a", "pgdown", "tab")
		s.Golden(fmt.Sprintf("security-access-%d-en", size[0]))
	}
	// The name is cut in the field of a narrow terminal, but stands below it in full.
	s = start(t, hosts{"": f}, 40, 14, tui.Target{Path: me})
	s.Press("home", "a", "pgdown", "tab")
	s.Choose(2)
	s.Has("Now: allow read:", `HOST\other.`)
	s.Golden("security-changed-40-en")
}

func TestSecurityOfOneFile(t *testing.T) {
	f := windowsHost(t)
	s := start(t, hosts{"": f}, 100, 40, mine)
	s.Press("a")
	s.Has("Owner and attributes", `HOST\user`)
	s.Press("right", "right", "space", "tab", "pgdown", "pgdown")
	s.Type("other;USERS")
	s.tabs(1)
	s.choose("deny read")
	s.Press("ctrl+s")
	// The user is one of the users.
	s.Has("Take rights away from yourself? Entries: 1")
	s.Press("y")
	s.WaitFor("Done: permissions of notes.txt")
	wantList(t, f, notes, "-200a9 other, -200a9 users, "+fromFolder)
	// The screen follows.
	s.WaitFor("--S ")
	s.Press("a", "pgdown", "tab")
	s.choose("remove")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of notes.txt")
	wantList(t, f, notes, "-200a9 users, "+fromFolder)
	s.Press("a", "ctrl+s")
	s.Has("Nothing to change.")
	s.Press("alt+z", "y")
	s.WaitFor("Done: undo")
	wantList(t, f, notes, "-200a9 other, -200a9 users, "+fromFolder)
}

func TestInheritedEntriesChangeOnlyThroughTheInheritance(t *testing.T) {
	f := windowsHost(t)
	s := start(t, hosts{"": f}, 100, 40, mine)
	s.Press("a", "pgdown", "tab", "right", "right")
	s.Has("Inherited", `allow full: NT AUTHORITY\SYSTEM`, "Comes from the folder and changes there.")
	s.Press("ctrl+s")
	s.Has("Nothing to change.")
	s.Press("a", "pgdown")
	s.choose("off, keep entries")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of notes.txt")
	wantList(t, f, notes, strings.ReplaceAll(fromFolder, " inherited", ""))
	s.Press("a", "pgdown")
	s.Has("stays off")
	s.choose(" on ")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of notes.txt")
	if got := list(t, f, notes); !strings.HasSuffix(got, fromFolder) {
		t.Errorf("nothing comes from the folder: %s", got)
	}
}

// TestUntouchedEntriesStay changes one entry beside a finer one and one with a condition.
func TestUntouchedEntriesStay(t *testing.T) {
	f := windowsHost(t)
	grant(t, f, notes, winacl.Change{Add: []winacl.Entry{{SID: memfs.Other, Mask: winacl.Read.Mask(false)}, {SID: memfs.Users, Mask: finer}}})
	s := start(t, hosts{"": f}, 100, 40, mine)
	s.Press("a", "pgdown", "tab")
	s.choose(`allow full: HOST\other`)
	s.Has(`Now: allow read: HOST\other.`)
	s.tabs(1)
	s.Has(`allow special: BUILTIN\Users`, "Finer rights than read, modify or full.")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of notes.txt")
	if got := list(t, f, notes); !strings.Contains(got, fmt.Sprintf("+%x users", finer)) || !strings.Contains(got, "+1f01ff other") || strings.Contains(got, "+1200a9") {
		t.Errorf("got %s", got)
	}
	s.Press("a", "pgdown", "tab")
	s.choose("allow read: BUILTIN")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of notes.txt")
	if got := list(t, f, notes); strings.Contains(got, fmt.Sprintf("+%x users", finer)) || !strings.Contains(got, "+1200a9 users") {
		t.Errorf("got %s", got)
	}
}

func TestSecurityOfSeveralEntries(t *testing.T) {
	f := windowsHost(t)
	grant(t, f, notes, winacl.Change{Owner: memfs.Other, Add: []winacl.Entry{{SID: memfs.Other, Mask: winacl.Read.Mask(false)}, {SID: memfs.Users, Mask: finer}}})
	s := start(t, hosts{"": f}, 100, 40, tui.Target{Path: me})
	s.Press("home", "space", "down", "space", "a")
	// Only closed.txt is read-only.
	s.Has("mixed, stays: read-only", "stays as it is")
	s.Press("right", "right", "space", "pgdown", "tab")
	s.Has("only some")
	s.choose("allow read: HOST")
	s.Has("only some. All")
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of 2 entries")
	wantList(t, f, shut, "+1200a9 other, "+fromFolder)
	for name, want := range map[string]fsys.Security{notes: {Owner: memfs.Other, Attributes: fsys.SystemEntry}, shut: {Owner: memfs.User, Attributes: fsys.SystemEntry | fsys.ReadOnly}} {
		if got, err := f.Security(t.Context(), name); err != nil || got.Owner != want.Owner || got.Attributes != want.Attributes {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	if got := list(t, f, notes); !strings.Contains(got, fmt.Sprintf("+%x users", finer)) {
		t.Errorf("got %s", got)
	}
}

// TestFileAndFolderShareALine has the same entry at a folder, where it counts for what is inside, and at a file.
func TestFileAndFolderShareALine(t *testing.T) {
	f := windowsHost(t)
	must(t, f.Mkdir(t.Context(), me+"/plans", 0o755))
	must(t, f.Create(t.Context(), me+"/plans/a.txt", 0o644, strings.NewReader("a")))
	for _, name := range []string{me + "/plans", notes} {
		grant(t, f, name, winacl.Change{Add: []winacl.Entry{{SID: memfs.Other, Mask: winacl.Read.Mask(false), Scope: winacl.Everything}}})
	}
	s := start(t, hosts{"": f}, 100, 40, tui.Target{Path: me})
	s.Press("home", "space", "end", "space", "a", "pgdown")
	s.Has(`allow read: HOST\other`, `allow full: HOST\user`)
	s.Lacks("only")
	s.tabs(1)
	s.choose(`allow modify: HOST\other`)
	s.Press("ctrl+s")
	s.WaitFor("Done: permissions of 2 entries")
	wantList(t, f, me+"/plans", "+1301bf other 3, "+fromFolderIn)
	wantList(t, f, me+"/plans/a.txt", "+1301bf other inherited, "+fromFolder)
	wantList(t, f, notes, "+1301bf other, "+fromFolder)
}

// TestOwnerOfTheContent gives what is in a folder the owner the folder has already.
func TestOwnerOfTheContent(t *testing.T) {
	f := windowsHost(t)
	grant(t, f, notes, winacl.Change{Owner: memfs.Other})
	s := start(t, hosts{"": f}, 100, 40, tui.Target{Path: "/C:/Users"})
	s.Press("home", "a", "space", "tab", "tab")
	s.Has("stays as it is")
	s.Type("user")
	s.Press("ctrl+s")
	s.Has("Change 3 entries?", `Owner: HOST\user`)
	s.Click("apply ]")
	s.WaitFor("Done: permissions of me")
	if got, err := f.Security(t.Context(), notes); err != nil || got.Owner != memfs.User {
		t.Errorf("got %+v, %v", got, err)
	}
}

// TestOwnerOnWindows also has a host that fails once, which the next try gets over.
func TestOwnerOnWindows(t *testing.T) {
	f := windowsHost(t)
	s := start(t, hosts{"": f}, 100, 40, mine)
	s.Press("a", "tab")
	for range `HOST\user` {
		s.Press("backspace")
	}
	s.Has("stays as it is")
	s.Type("admin")
	s.Has("admin_", `  BUILTIN\Administrators `)
	for range "admin" {
		s.Press("backspace")
	}
	s.Type("other")
	fail := true
	f.Before = func(_ context.Context, op fsys.Op, _ string) error {
		if op == fsys.OpAccounts && fail {
			fail = false
			return errors.New("no answer")
		}
		return nil
	}
	s.Press("enter")
	s.Has("no answer")
	s.Type("s")
	s.Press("ctrl+s")
	s.Has("The host does not know this name.")
	s.Press("backspace")
	s.Click("apply ]")
	s.WaitFor("Done: permissions of notes.txt")
	s.WaitFor(`HOST\other`)
	if got, err := f.Security(t.Context(), notes); err != nil || got.Owner != memfs.Other {
		t.Errorf("got %+v, %v", got, err)
	}
}

func TestGoldenSecurityOfTheContent(t *testing.T) {
	f := windowsHost(t)
	for _, name := range []string{me, notes, shut, "/C:/Users"} {
		must(t, f.SetModTime(t.Context(), name, when))
	}
	// With a host the path looks alike on every system.
	s := start(t, hosts{"pc": f}, 100, 40, tui.Target{Host: "pc", Path: "/C:/Users"})
	s.WaitFor(`HOST\user`)
	s.Press("home", "a", "space")
	s.Has("mixed, stays: read-only, hidden, system")
	s.tabs(1)
	s.Press("right", "space", "pgdown")
	s.choose("off, drop entries")
	s.Has("Only for the chosen entries.")
	s.Press("pgdown")
	s.Type("users")
	s.Press("ctrl+s")
	s.Has("Change 3 entries?", "Folders: 1, files: 2. Undo takes it back.", "Attributes on: hidden", "Inheritance: off, drop entries", `New entry: allow read: BUILTIN\Users`)
	s.Golden("security-ask-100-en")
	s.Press("y")
	// The next question is of its own: enter is no yes.
	s.Has("Take rights away from yourself? Entries: 3", "The first one: pc:/C:/Users/me")
	s.Golden("security-losing-100-en")
	s.Press("enter")
	s.Has("Take rights away from yourself?")
	s.Press("esc")
	wantList(t, f, me, fromFolderIn)
	s.Press("a", "pgdown")
	s.choose("off, drop entries")
	s.Press("pgdown")
	s.Type("users")
	s.Press("ctrl+s")
	s.Has("Take rights away from yourself? Entries: 3")
	s.Press("y")
	s.WaitFor("Done: permissions of me")
	wantList(t, f, me, "+1200a9 users 3")
	wantList(t, f, notes, "+1200a9 users inherited")
	s.WaitFor("read")
	s.Press("alt+z", "y")
	s.WaitFor("Done: undo")
	wantList(t, f, me, fromFolderIn)
	wantList(t, f, notes, fromFolder)
}

// TestOnlyRowsOnTheScreenAreAsked has far more entries than fit.
func TestOnlyRowsOnTheScreenAreAsked(t *testing.T) {
	f := windowsHost(t)
	must(t, f.Mkdir(t.Context(), "/C:/many", 0o755))
	for i := range 300 {
		must(t, f.Create(t.Context(), fmt.Sprintf("/C:/many/%03d.txt", i), 0o644, strings.NewReader("")))
	}
	var mu sync.Mutex
	asked := map[string]bool{}
	f.Before = func(_ context.Context, op fsys.Op, name string) error {
		mu.Lock()
		defer mu.Unlock()
		if op == fsys.OpSecurity {
			asked[name] = true
		}
		return nil
	}
	s := start(t, hosts{"": f}, 140, 30, tui.Target{Path: "/C:/many"})
	s.WaitFor("--- full")
	check := func(first string) {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		if !asked["/C:/many/"+first] || len(asked) > 30 {
			t.Errorf("asked for %d entries, %s among them: %v", len(asked), first, asked["/C:/many/"+first])
		}
		clear(asked)
	}
	check("000.txt")
	s.Press("end")
	s.WaitFor("299.txt")
	check("299.txt")
}
