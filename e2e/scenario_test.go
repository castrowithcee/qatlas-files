package e2e

import (
	"bufio"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// section is one part of the scenario. A section with hosts runs only on Linux, where the containers are.
type section struct {
	name  string
	hosts bool
	// later is for what qfiles cannot do on Windows yet, or what the section proves only with means of Unix.
	later bool
	run   func(*testing.T, *scenario)
}

// register lists the sections in the order they run.
var register = []section{
	{name: "basics", run: sectionBasics},
	{name: "git", run: sectionGit},
	{name: "git-hosts", hosts: true, run: sectionGitHosts},
	{name: "project", later: true, run: sectionProject},
	{name: "project-hosts", hosts: true, run: sectionProjectHosts},
	{name: "clone", later: true, run: sectionClone},
	{name: "clone-hosts", hosts: true, run: sectionCloneHosts},
	{name: "sync", run: sectionSync},
	{name: "sync-hosts", hosts: true, run: sectionSyncHosts},
	{name: "hosts", hosts: true, run: sectionHosts},
	{name: "ssh", hosts: true, run: sectionSSH},
	{name: "keys", hosts: true, run: sectionKeys},
	{name: "sftp", hosts: true, run: sectionSFTP},
	{name: "sudo", hosts: true, run: sectionSudo},
	{name: "files", run: sectionFiles},
	{name: "rename", run: sectionRename},
	{name: "rename-hosts", hosts: true, run: sectionRenameHosts},
	{name: "shell", later: true, run: sectionShell},
	{name: "shell-hosts", hosts: true, run: sectionShellHosts},
	{name: "copy", run: sectionCopy},
	{name: "copy-hosts", hosts: true, run: sectionCopyHosts},
	{name: "archive", run: sectionArchive},
	{name: "archive-hosts", hosts: true, run: sectionArchiveHosts},
	{name: "checksum", run: sectionChecksum},
	{name: "checksum-hosts", hosts: true, run: sectionChecksumHosts},
	{name: "trash", run: sectionTrash},
	{name: "trash-hosts", hosts: true, run: sectionTrashHosts},
	{name: "permissions", hosts: true, run: sectionPermissions},
	{name: "search", run: sectionSearch},
	{name: "search-hosts", hosts: true, run: sectionSearchHosts},
	{name: "grep", run: sectionGrep},
	{name: "grep-hosts", hosts: true, run: sectionGrepHosts},
	{name: "viewer", run: sectionViewer},
	{name: "compare", hosts: true, run: sectionCompare},
	{name: "usage", run: sectionUsage},
	{name: "usage-hosts", hosts: true, run: sectionUsageHosts},
	{name: "editor", run: sectionEditor},
	{name: "editor-hosts", hosts: true, run: sectionEditorHosts},
	{name: "external", later: true, run: sectionExternal},
	{name: "external-hosts", hosts: true, run: sectionExternalHosts},
	{name: "recovery", run: sectionRecovery},
	{name: "recovery-hosts", hosts: true, run: sectionRecoveryHosts},
	{name: "update", later: true, run: sectionUpdate},
	{name: "update-hosts", hosts: true, run: sectionUpdateHosts},
	{name: "install-hosts", hosts: true, run: sectionInstallHosts},
}

// scenario is what the sections share.
type scenario struct {
	qfiles string // path of the program under test
	hosts  *hosts // nil when no selected section needs hosts
}

// selectSections returns the named sections in register order, or all, and the names the register lacks.
func selectSections(names []string) (selected []section, unknown []string) {
	for _, n := range names {
		if !slices.ContainsFunc(register, func(s section) bool { return s.name == n }) {
			unknown = append(unknown, n)
		}
	}
	for _, s := range register {
		if len(names) == 0 || slices.Contains(names, s.name) {
			selected = append(selected, s)
		}
	}
	return selected, unknown
}

func TestScenario(t *testing.T) {
	qfiles := os.Getenv("QFILES_E2E_BIN")
	if qfiles == "" {
		t.Skip("runs through e2e/run.sh")
	}
	selected, unknown := selectSections(strings.Fields(os.Getenv("QFILES_E2E_SECTIONS")))
	if len(unknown) > 0 {
		t.Fatalf("unknown sections: %q", unknown)
	}
	s := &scenario{qfiles: qfiles}
	containers := runtime.GOOS == "linux"
	if containers && slices.ContainsFunc(selected, func(s section) bool { return s.hosts }) {
		s.hosts = startHosts(t)
	}
	for _, sec := range selected {
		t.Run(sec.name, func(t *testing.T) {
			if sec.hosts && !containers {
				t.Skip("the hosts run only on Linux")
			}
			if sec.later {
				testwait.NotOnWindows(t, "qfiles cannot do this on Windows yet, or the section needs Unix")
			}
			sec.run(t, s)
		})
	}
}

// pathRules returns the sections of each pattern in paths.txt.
func pathRules(t *testing.T) map[string][]string {
	t.Helper()
	f, err := os.Open("paths.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rules := map[string][]string{}
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		if fields := strings.Fields(lines.Text()); len(fields) > 0 && !strings.HasPrefix(fields[0], "#") {
			rules[fields[0]] = fields[1:]
		}
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return rules
}

func TestPathRulesNameEverySection(t *testing.T) {
	used := map[string]bool{}
	for pattern, names := range pathRules(t) {
		if _, err := regexp.CompilePOSIX(pattern); err != nil {
			t.Error(err)
		}
		if _, unknown := selectSections(names); len(names) == 0 || len(unknown) > 0 {
			t.Errorf("%s: sections %q, unknown %q", pattern, names, unknown)
		}
		for _, n := range names {
			used[n] = true
		}
	}
	for _, s := range register {
		if !used[s.name] {
			t.Errorf("no path in paths.txt runs the section %s", s.name)
		}
	}
}

func TestPlanSelectsSectionsOfChangedPaths(t *testing.T) {
	for changed, want := range map[string]string{
		"README.md\nLICENSE\n":             "",
		"README.md\ninternal/cli/cli.go\n": "basics",
		"e2e/run.sh\n":                     "basics hosts ssh keys sftp sudo",
		"internal/release/release.go\n":    "update update-hosts install-hosts",
	} {
		cmd := exec.Command("sh", "plan.sh")
		cmd.Stdin = strings.NewReader(changed)
		out, err := cmd.Output()
		if got := strings.TrimSpace(string(out)); err != nil || got != want {
			t.Errorf("%q: sections %q, want %q, err %v", changed, got, want, err)
		}
	}
}
