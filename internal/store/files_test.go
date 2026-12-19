package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "files"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestDefaultsAndPrivateFiles(t *testing.T) {
	s := open(t)
	config, _, err := s.Config.Load()
	if err != nil || !reflect.DeepEqual(config, Config{Sudo: Minutes(5), Standard: BuiltIn, CloneDir: "~/repos", SuggestProjects: true, VaultMinutes: 15}) {
		t.Fatalf("got %+v, %v", config, err)
	}
	if err := errors.Join(
		s.Config.Update(func(c *Config) error { c.Sudo = UntilQuit; return nil }),
		s.Favorites.Update(func(f *Favorites) error {
			f.Favorites = append(f.Favorites, Favorite{Location: Location{Path: "~/a"}, Kind: Folder})
			return nil
		}),
		s.Projects.Update(func(p *Projects) error {
			p.Projects = append(p.Projects, Project{Location: Location{Host: "web1", Path: "~"}})
			return nil
		}),
		s.Tabs.Update(func(all *Tabs) error {
			all.Tabs = append(all.Tabs, Tab{Location: Location{Host: "web1", Path: "~"}, Kind: "project"})
			return nil
		}),
		s.Appearance.Update(func(a *Appearance) error { a.Theme = "x"; return nil }),
		s.FolderView.Update(func(v *FolderView) error { v.Sort, v.Columns = "size", []string{"owner"}; return nil }),
	); err != nil {
		t.Fatal(err)
	}
	if config, _, _ := s.Config.Load(); config.Sudo != UntilQuit {
		t.Errorf("got %+v", config)
	}
	if projects, _, err := s.Projects.Load(); err != nil || projects.Projects[0].Path != "~" {
		t.Errorf("got %+v, %v", projects, err)
	}
	err = filepath.WalkDir(s.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if testwait.OpenToOthers(info) {
			t.Errorf("%s has mode %v", path, info.Mode())
		}
		if strings.HasSuffix(path, ".yaml") && !strings.HasPrefix(read(t, path), "version: ") {
			t.Errorf("%s has no version:\n%s", path, read(t, path))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path, local := range map[string]bool{s.Config.Path(): false, s.Favorites.Path(): false, s.Projects.Path(): false, s.Tabs.Path(): false, s.Appearance.Path(): true, s.FolderView.Path(): true, s.Suggested.Path(): true} {
		if strings.HasPrefix(path, s.Local()+string(filepath.Separator)) != local {
			t.Errorf("%s: below local is not %v", path, local)
		}
	}
}

func TestFileOfAnEarlierReleaseHasTheTimeOfTheVault(t *testing.T) {
	s := open(t)
	write(t, s.Config.Path(), "version: 1\nsudo_duration: 1h\n")
	if c, _, err := s.Config.Load(); err != nil || c.VaultIdle() != 15*time.Minute {
		t.Errorf("a file without the time of the vault gives %v, %v", c.VaultIdle(), err)
	}
}

func TestFolderView(t *testing.T) {
	s := open(t)
	if err := s.FolderView.Update(func(v *FolderView) error {
		v.Sort, v.Columns, v.Archive = "size", []string{"owner"}, "tar.gz"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if view, _, err := s.FolderView.Load(); err != nil || view.Sort != "size" || view.Archive != "tar.gz" || !slices.Equal(view.Columns, []string{"owner"}) || !view.Preview {
		t.Errorf("got %+v, %v", view, err)
	}
	for _, wrong := range []FolderView{{Sort: "colour"}, {Sort: "name", Columns: []string{"colour"}}, {Sort: "name", Archive: "rar"}} {
		if err := s.FolderView.Update(func(v *FolderView) error { *v = wrong; return nil }); err == nil {
			t.Errorf("%+v is accepted", wrong)
		}
	}
}

func TestChangeKeepsWhatThePersonWrote(t *testing.T) {
	s := open(t)
	write(t, s.Config.Path(), "# my settings\nclone_dir: ~/src # short\n\n# the future\nunknown: [1, 2]\n# how long\nsudo_duration: 1h\n")
	if err := s.Config.Update(func(c *Config) error { c.Sudo = Minutes(10); return nil }); err != nil {
		t.Fatal(err)
	}
	got := read(t, s.Config.Path())
	for _, want := range []string{"# my settings", "clone_dir: ~/src # short", "# the future\nunknown: [1, 2]", "# how long\nsudo_duration: 10m"} {
		if !strings.Contains(got, want) {
			t.Errorf("lost %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "editor") {
		t.Errorf("a value nobody changed was written:\n%s", got)
	}

	write(t, s.Favorites.Path(), `version: 1
favorites:
  # the logs
  - path: /var/log
    host: web1
    name: Logs # often
    colour: red
  - path: ~
    tags: [home]
  # gone soon
  - path: /tmp
`)
	err := s.Favorites.Update(func(f *Favorites) error {
		list := f.Favorites
		if len(list) != 3 || list[1].Path != "~" || list[1].Kind != Folder {
			t.Fatalf("got %+v", list)
		}
		list[0].Name = "All logs"
		f.Favorites = []Favorite{list[1], list[0], {Location: Location{Path: "/etc/hosts"}, Kind: SingleFile}}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	got = read(t, s.Favorites.Path())
	for _, want := range []string{"# the logs\n  - path: /var/log", "name: All logs # often", "colour: red", "tags: [home]", "path: /etc/hosts\n    kind: file"} {
		if !strings.Contains(got, want) {
			t.Errorf("lost %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "/tmp") || strings.Index(got, "home") > strings.Index(got, "/var/log") {
		t.Errorf("wrong entries:\n%s", got)
	}
	if list, _, err := s.Favorites.Load(); err != nil || len(list.Favorites) != 3 {
		t.Errorf("got %+v, %v", list, err)
	}
}

func TestChangeTouchesNoOtherEntry(t *testing.T) {
	s := open(t)
	write(t, s.Config.Path(), "clone_dir: &dir ~/repos # here\nother: *dir\n")
	if err := s.Config.Update(func(c *Config) error { c.CloneDir = "~/src"; return nil }); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s.Config.Path()); !strings.Contains(got, "clone_dir: ~/src # here") || !strings.Contains(got, "other: ~/repos") {
		t.Errorf("got:\n%s", got)
	}
	for name, c := range map[string]struct {
		text   string
		change func(*Favorites)
		want   string
	}{
		"alias":  {"favorites:\n  - &a {path: /x}\n  - *a\n", func(f *Favorites) { f.Favorites[0].Name = "mine" }, "  - {path: /x, name: mine}\n  - {path: /x}\n"},
		"double": {"favorites:\n  - path: /x # one\n  - path: /x # two\n    name: n\n", func(f *Favorites) { f.Favorites = f.Favorites[1:] }, "  - path: /x # two\n    name: n\n"},
		"moved":  {"favorites:\n  # why\n  - path: /x\n    colour: red\n", func(f *Favorites) { f.Favorites[0].Path = "/y" }, "  # why\n  - path: /y\n    colour: red\n"},
	} {
		write(t, s.Favorites.Path(), c.text)
		if err := s.Favorites.Update(func(f *Favorites) error { c.change(f); return nil }); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if got := read(t, s.Favorites.Path()); got != "version: 1\nfavorites:\n"+c.want {
			t.Errorf("%s:\n%s", name, got)
		}
	}
}

func TestFileOfCommentsAloneKeepsThem(t *testing.T) {
	s := open(t)
	write(t, s.Config.Path(), "# only a note\n")
	if err := s.Config.Update(func(c *Config) error { c.Editor = "nano"; return nil }); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s.Config.Path()); !strings.Contains(got, "# only a note") || !strings.Contains(got, "editor: nano") {
		t.Errorf("got:\n%s", got)
	}
}

func TestBrokenFilesGiveDefaultsAndStayUntouched(t *testing.T) {
	for name, c := range map[string]struct {
		text string
		line int
	}{
		"syntax":         {"version: 1\neditor: [\n", 0},
		"type":           {"version: 1\neditor: {a: b}\n", 2},
		"sudo":           {"version: 1\n\nsudo_duration: 5 parsecs\n", 3},
		"sudo seconds":   {"sudo_duration: 30s\n", 1},
		"sudo negative":  {"sudo_duration: -5m\n", 1},
		"clone folder":   {"editor: vi\nclone_dir: repos\n", 2},
		"vault minutes":  {"editor: vi\nvault_lock_minutes: 1441\n", 2},
		"version":        {"editor: vi\nversion: one\n", 2},
		"twice":          {"editor: vi\neditor: nano\n", 2},
		"no mapping":     {"- a\n", 1},
		"two documents":  {"editor: vi\n---\neditor: nano\n", 0},
		"control in key": {"editor: \"a\\u0007b\"\n", 1},
	} {
		t.Run(name, func(t *testing.T) {
			s := open(t)
			write(t, s.Config.Path(), c.text)
			config, rev, err := s.Config.Load()
			var broken *FormatError
			if !errors.As(err, &broken) || c.line != 0 && broken.Line != c.line || broken.Path != s.Config.Path() {
				t.Errorf("got %v, want line %d", err, c.line)
			}
			if name == "syntax" && broken.Line == 0 {
				t.Errorf("no line in %v", err)
			}
			if !reflect.DeepEqual(config, configFormat.defaults()) {
				t.Errorf("got %+v instead of the defaults", config)
			}
			change := func(c *Config) error { c.Editor = "nano"; return nil }
			if s.Config.Update(change) == nil || s.Config.UpdateFrom(rev, change) == nil {
				t.Error("a broken file was written")
			}
			if got := read(t, s.Config.Path()); got != c.text {
				t.Errorf("the file changed:\n%s", got)
			}
			if len(s.Check()) != 1 {
				t.Errorf("check found %v", s.Check())
			}
		})
	}
}

func TestBrokenEntriesNameTheirLine(t *testing.T) {
	s := open(t)
	for text, line := range map[string]int{
		"favorites:\n  - path: /a\n  - host: web1\n":   3,
		"favorites:\n  - path: /a\n    kind: socket\n": 3,
		"favorites:\n  - /a\n":                         2,
	} {
		write(t, s.Favorites.Path(), text)
		var broken *FormatError
		if _, _, err := s.Favorites.Load(); !errors.As(err, &broken) || broken.Line != line {
			t.Errorf("%q: got %v, want line %d", text, err, line)
		}
	}
}

func TestNewerVersionIsNeverWritten(t *testing.T) {
	s := open(t)
	const text = "version: 3\neditor: vi\n"
	write(t, s.Config.Path(), text)
	var newer *NewerError
	if _, _, err := s.Config.Load(); !errors.As(err, &newer) || newer.Found != 3 || newer.Known != 2 {
		t.Errorf("got %v", err)
	}
	if err := s.Config.Update(func(c *Config) error { c.Editor = "nano"; return nil }); !errors.As(err, &newer) {
		t.Errorf("got %v", err)
	}
	if got := read(t, s.Config.Path()); got != text {
		t.Errorf("the file changed:\n%s", got)
	}
}

func TestConfigKeepsTheEditorOfVersion1(t *testing.T) {
	for text, want := range map[string]StandardEditor{
		"version: 1\neditor: nano # mine\n": External, "editor: \"\"\n": BuiltIn, "version: 1\n": BuiltIn,
		"version: 2\neditor: nano\n": BuiltIn,
	} {
		s := open(t)
		write(t, s.Config.Path(), text)
		if c, _, err := s.Config.Load(); err != nil || c.Standard != want {
			t.Errorf("%q: got %q, %v", text, c.Standard, err)
		}
		if err := s.Config.Update(func(c *Config) error { c.VaultMinutes = 7; return nil }); err != nil {
			t.Fatal(err)
		}
		if c, _, err := s.Config.Load(); err != nil || c.Standard != want || !strings.Contains(read(t, s.Config.Path()), "version: 2\n") {
			t.Errorf("%q became %v\n%s", text, err, read(t, s.Config.Path()))
		}
	}
}

func TestProgramsToOpenWith(t *testing.T) {
	s := open(t)
	write(t, s.Config.Path(), `version: 2
open_with:
  # pictures
  - name: GIMP
    command: gimp -n
    files: ["*.png", "*.JPG"]
  - {name: less, command: less, terminal: true, view_only: true}
`)
	c, _, err := s.Config.Load()
	want := []Program{{Name: "GIMP", Command: "gimp -n", Files: []string{"*.png", "*.JPG"}}, {Name: "less", Command: "less", Terminal: true, ViewOnly: true}}
	if err != nil || !reflect.DeepEqual(c.Programs, want) {
		t.Fatalf("got %+v, %v", c.Programs, err)
	}
	for name, takes := range map[string]bool{"a.PNG": true, "b.jpg": true, "png": false} {
		if c.Programs[0].Takes(name) != takes || !c.Programs[1].Takes(name) {
			t.Errorf("%s: want %v", name, takes)
		}
	}
	if err := s.Config.Update(func(c *Config) error { c.Editor = "nano"; return nil }); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s.Config.Path()); !strings.Contains(got, "# pictures") || !strings.Contains(got, "gimp -n") {
		t.Errorf("got:\n%s", got)
	}
	for text, line := range map[string]int{
		"version: 2\nopen_with:\n  - name: a\n":                                                          3,
		"version: 2\nopen_with:\n  - {name: a, command: b}\n  - {name: a, command: b, files: [\"[\"]}\n": 4,
		"version: 2\nstandard_editor: vi\n":                                                              2,
	} {
		write(t, s.Config.Path(), text)
		var broken *FormatError
		if _, _, err := s.Config.Load(); !errors.As(err, &broken) || broken.Line != line {
			t.Errorf("%q: got %v, want line %d", text, err, line)
		}
	}
}

func TestEveryOlderVersionComesDirectly(t *testing.T) {
	type doc struct {
		Third string `yaml:"third"`
	}
	rename := func(from, to string) func(*yaml.Node) error {
		return func(root *yaml.Node) error {
			if i := keyIndex(root, from); i >= 0 {
				root.Content[i].Value = to
			}
			return nil
		}
	}
	file, err := newFile(filepath.Join(t.TempDir(), "doc.yaml"), format[doc]{
		defaults:   func() doc { return doc{} },
		migrations: []func(*yaml.Node) error{rename("first", "second"), rename("second", "third")},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"first: x # why\n", "version: 1\nfirst: x # why\n", "version: 2\nsecond: x # why\n", "version: 3\nthird: x # why\n"} {
		write(t, file.Path(), text)
		if got, _, err := file.Load(); err != nil || got.Third != "x" {
			t.Errorf("%q: got %+v, %v", text, got, err)
		}
		if read(t, file.Path()) != text {
			t.Errorf("%q: reading wrote the file", text)
		}
		if err := file.Update(func(d *doc) error { d.Third = "z"; return nil }); err != nil {
			t.Fatal(err)
		}
		if got := read(t, file.Path()); got != "version: 3\nthird: z # why\n" {
			t.Errorf("%q became\n%s", text, got)
		}
	}
}

func TestChangeFromOutsideIsNeverOverwritten(t *testing.T) {
	s := open(t)
	for _, first := range []string{"", "editor: vi\n"} {
		if first != "" {
			write(t, s.Config.Path(), first)
		}
		_, seen, err := s.Config.Load()
		if err != nil {
			t.Fatal(err)
		}
		const byHand = "editor: micro\n"
		write(t, s.Config.Path(), byHand)
		change := func(c *Config) error { c.Editor = "nano"; return nil }
		if err := s.Config.UpdateFrom(seen, change); !errors.Is(err, ErrChanged) {
			t.Errorf("got %v", err)
		}
		if got := read(t, s.Config.Path()); got != byHand {
			t.Errorf("the change by hand is gone:\n%s", got)
		}
		_, seen, _ = s.Config.Load()
		if err := s.Config.UpdateFrom(seen, change); err != nil {
			t.Error(err)
		}
		if err := os.Remove(s.Config.Path()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTwoInstancesWriteAtOnce(t *testing.T) {
	a := open(t)
	b, err := Open(a.dir)
	if err != nil {
		t.Fatal(err)
	}
	const each = 10
	var wg sync.WaitGroup
	for name, s := range map[string]*Store{"a": a, "b": b} {
		wg.Go(func() {
			for i := range each {
				err := s.Favorites.Update(func(f *Favorites) error {
					f.Favorites = append(f.Favorites, Favorite{Location: Location{Path: "/" + name + strconv.Itoa(i)}, Kind: Folder})
					return nil
				})
				if err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if f, _, err := a.Favorites.Load(); err != nil || len(f.Favorites) != 2*each {
		t.Errorf("%d favorites, %v", len(f.Favorites), err)
	}
}

func TestIgnoreFileIsWrittenOnce(t *testing.T) {
	s := open(t)
	path := filepath.Join(s.dir, ".gitignore")
	write(t, path, "mine\n")
	if _, err := Open(s.dir); err != nil || read(t, path) != "mine\n" {
		t.Errorf("got %q, %v", read(t, path), err)
	}
}

func TestPinnedTabs(t *testing.T) {
	s := open(t)
	write(t, s.Tabs.Path(), "tabs:\n  # at home\n  - path: ~\n  - {host: web1, path: /etc, kind: viewer}\n")
	all, _, err := s.Tabs.Load()
	want := []Tab{{Location: Location{Path: "~"}, Kind: "folder"}, {Location: Location{Host: "web1", Path: "/etc"}, Kind: "viewer"}}
	if err != nil || !slices.Equal(all.Tabs, want) {
		t.Fatalf("got %+v, %v", all, err)
	}
	if err := s.Tabs.Update(func(all *Tabs) error { slices.Reverse(all.Tabs); return nil }); err != nil {
		t.Fatal(err)
	}
	if got := read(t, s.Tabs.Path()); !strings.Contains(got, "# at home\n  - path:") {
		t.Errorf("the comment left its entry:\n%s", got)
	}
	write(t, s.Tabs.Path(), "tabs:\n  - kind: folder\n")
	if _, _, err := s.Tabs.Load(); err == nil {
		t.Error("a tab without a path is accepted")
	}
}
