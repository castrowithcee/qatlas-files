package main

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/castrowithcee/qatlas-kit/archtest"
)

const fileHint = "reach files and commands of a host only through internal/fsys"

// fileOwners may use the file functions of the operating system. A package that stores the own data of qfiles
// on this device, such as private copies for other programs, belongs here, a domain package never does. The release server of the scenario is no part of qfiles.
var fileOwners = []string{"main.go", "internal/fsys", "internal/store", "internal/recovery", "internal/external", "e2e/fakerelease"}

// osFiles are the functions of os that reach the file system or start a program.
var osFiles = []string{
	"Chdir", "Chmod", "Chown", "Chtimes", "CopyFS", "Create", "CreateTemp", "DirFS", "Lchown", "Link", "Lstat",
	"Mkdir", "MkdirAll", "MkdirTemp", "Open", "OpenFile", "OpenInRoot", "OpenRoot", "ReadDir", "ReadFile",
	"Readlink", "Remove", "RemoveAll", "Rename", "StartProcess", "Stat", "Symlink", "Truncate", "WriteFile",
}

func rules() []archtest.Rule {
	noOwners := archtest.Files{Under: []string{"."}, Except: fileOwners}
	return []archtest.Rule{
		{
			Name: "domain-knows-no-surface",
			Files: archtest.Files{Under: []string{"internal"}, Except: []string{"internal/cli", "internal/tui"},
				Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/cli/...", "internal/tui/..."),
			Hint:  "domain packages sit below the command line and the terminal interface and know neither",
		},
		{
			Name:  "fsys-knows-no-domain",
			Files: archtest.Files{Under: []string{"internal/fsys"}, Tests: archtest.WithTests},
			Check: archtest.AllowImports("internal/fsys/...", "internal/testwait"),
			Hint:  "the file access stands alone, so that other programs can use it",
		},
		{
			Name:  "cli-does-not-import-tui",
			Files: archtest.Files{Under: []string{"internal/cli"}, Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/tui/..."),
			Hint:  "main connects the two surfaces, they do not know each other",
		},
		{
			Name:  "tui-does-not-import-cli",
			Files: archtest.Files{Under: []string{"internal/tui"}, Tests: archtest.WithTests},
			Check: archtest.ForbidImports("internal/cli/..."),
			Hint:  "main connects the two surfaces, they do not know each other",
		},
		{Name: "files-only-through-fsys", Files: noOwners, Check: archtest.ForbidSelectors("os", osFiles...), Hint: fileHint},
		{
			Name: "paths-only-through-fsys", Files: noOwners, Hint: fileHint,
			Check: archtest.ForbidSelectors("path/filepath", "EvalSymlinks", "Glob", "Walk", "WalkDir"),
		},
		{
			Name: "commands-only-through-fsys", Files: noOwners, Hint: fileHint,
			Check: archtest.ForbidImportPaths(archtest.Exact("os/exec", "io/ioutil")),
		},
	}
}

// exceptions lists each use outside the owners with its reason.
func exceptions() []archtest.Exception {
	const manpage = "the manpage generator writes the pages into a directory of this device"
	const golden = "the test support compares screens with the golden files of the repository"
	var out []archtest.Exception
	add := func(file, reason string, items ...string) {
		for _, item := range items {
			out = append(out, archtest.Exception{Rule: "files-only-through-fsys", File: file, Item: item, Reason: reason})
		}
	}
	add("internal/cli/manpage.go", manpage, "os.MkdirTemp", "os.ReadFile", "os.RemoveAll")
	add("internal/cli/manpage_tree.go", manpage, "os.WriteFile")
	add("internal/tui/tuitest/tuitest.go", golden, "os.MkdirAll", "os.ReadFile", "os.WriteFile")
	add("internal/releasegate/main.go", "a tool of the release workflow, which takes its output from a file", "os.OpenFile")
	return append(out, archtest.Exception{Rule: "paths-only-through-fsys", File: "internal/cli/update.go", Item: "filepath.EvalSymlinks",
		Reason: "the update replaces the running program on this device, not a link to it"})
}

func TestArchitecture(t *testing.T) {
	archtest.Check(t, os.DirFS("."), rules(), exceptions())
}

// TestRulesCatchViolations proves that each rule fails on what it forbids and only there.
func TestRulesCatchViolations(t *testing.T) {
	const mod = "github.com/castrowithcee/qatlas-files"
	imports := func(path string) string { return "import _ \"" + path + "\"\n" }
	cases := []struct{ name, pkg, src, rule string }{
		{"domain imports tui", "trash", imports(mod + "/internal/tui"), "domain-knows-no-surface"},
		{"domain imports a package below tui", "trash", imports(mod + "/internal/tui/list"), "domain-knows-no-surface"},
		{"domain imports cli", "trash", imports(mod + "/internal/cli"), "domain-knows-no-surface"},
		{"file access imports a domain package", "fsys", imports(mod + "/internal/trash"), "fsys-knows-no-domain"},
		{"cli imports tui", "cli", imports(mod + "/internal/tui"), "cli-does-not-import-tui"},
		{"tui imports cli", "tui", imports(mod + "/internal/cli"), "tui-does-not-import-cli"},
		{"domain opens a file", "trash", "import \"os\"\nvar _, _ = os.Open(\"x\")\n", "files-only-through-fsys"},
		{"domain opens a file under an alias", "trash", "import o \"os\"\nvar _, _ = o.Open(\"x\")\n", "files-only-through-fsys"},
		{"tui walks a directory", "tui", "import \"path/filepath\"\nvar _ = filepath.WalkDir\n", "paths-only-through-fsys"},
		{"domain starts a command", "trash", imports("os/exec"), "commands-only-through-fsys"},
		{"file access opens a file", "fsys", "import \"os\"\nvar _, _ = os.Open(\"x\")\n", ""},
		{"file access starts a command", "fsys", imports("os/exec"), ""},
		{"domain reads the environment", "trash", "import \"os\"\nvar _ = os.Getenv(\"x\")\n", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fsys := fstest.MapFS{
				"go.mod":  {Data: []byte("module " + mod + "\n")},
				"main.go": {Data: []byte("package main\n")},

				"e2e/fakerelease/main.go": {Data: []byte("package main\n")},
			}
			for _, p := range []string{"cli", "tui", "fsys", "store", "recovery", "external", "trash"} {
				src := "package " + p + "\n"
				if p == c.pkg {
					src += c.src
				}
				fsys["internal/"+p+"/a.go"] = &fstest.MapFile{Data: []byte(src)}
			}
			findings, err := archtest.Find(fsys, rules()...)
			if err != nil {
				t.Fatal(err)
			}
			if c.rule == "" {
				if len(findings) != 0 {
					t.Fatalf("want no finding, got %+v", findings)
				}
				return
			}
			if len(findings) != 1 || !strings.Contains(findings[0].Rule, c.rule) {
				t.Fatalf("want one finding of %s, got %+v", c.rule, findings)
			}
		})
	}
}
