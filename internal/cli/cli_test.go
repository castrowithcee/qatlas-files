package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut, nil, nil)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	if code, out, _ := run(t, "version"); code != 0 || out != "qfiles "+version+"\n" {
		t.Fatalf("code %d, output %q", code, out)
	}
	code, out, _ := run(t, "--output", "json", "version")
	var got map[string]string
	if err := json.Unmarshal([]byte(out), &got); code != 0 || err != nil || got["version"] != version {
		t.Fatalf("code %d, output %q, err %v", code, out, err)
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}} {
		if code, out, _ := run(t, args...); code != 0 || !strings.Contains(out, "about") || !strings.Contains(out, "manpage") {
			t.Errorf("%q: code %d, output %q", args, code, out)
		}
	}
	if code, out, _ := run(t, "help", "about"); code != 0 || !strings.Contains(out, "file manager for the terminal") {
		t.Errorf("topic: code %d, output %q", code, out)
	}
}

func TestPlaceOpensTheInterface(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	here = fsys.ParsePath(here)
	top := "" // where a path that begins with a slash counts from, which is the drive on Windows
	if drive, _, ok := fsys.Volume(here); ok {
		top = "/" + drive
	}
	for _, c := range []struct {
		args       []string
		code       int
		host, path string
	}{
		{nil, 0, "", here},
		{[]string{"sub/../file"}, 0, "", path.Join(here, "file")},
		{[]string{"/etc"}, 0, "", top + "/etc"},
		{[]string{"./a:b"}, 0, "", path.Join(here, "a:b")},
		{[]string{"/a:b"}, 0, "", top + "/a:b"},
		{[]string{"web1:/srv"}, 0, "web1", "/srv"},
		{[]string{"root@web1:"}, 0, "root@web1", ""},
		{[]string{"[::1]:logs"}, 0, "::1", "logs"},
		{[]string{"--", "-oProxyCommand=x:/"}, 2, "", ""},
		{[]string{":x"}, 0, "", path.Join(here, ":x")},
		{[]string{"a", "b"}, 2, "", ""},
	} {
		var out, errOut bytes.Buffer
		var host, at string
		opened := false
		code := Run(c.args, &out, &errOut, func(h, p string) error { host, at, opened = h, p, true; return nil }, nil)
		if code != c.code || opened != (c.code == 0) || host != c.host || at != c.path {
			t.Errorf("%q: code %d, opened %v, host %q, path %q, stderr %q", c.args, code, opened, host, at, errOut.String())
		}
	}
	if code, _, errOut := run(t, "/etc"); code != 2 || !strings.Contains(errOut, "terminal") {
		t.Errorf("without a terminal: code %d, stderr %q", code, errOut)
	}
}

func TestManpage(t *testing.T) {
	code, out, errOut := run(t, "manpage")
	if code != 0 || !strings.Contains(out, `.TH "QFILES" "1"`) || !strings.Contains(out, "file manager for the terminal") {
		t.Fatalf("code %d, output %.200q, stderr %q", code, out, errOut)
	}
	dir := t.TempDir()
	if code, out, errOut := run(t, "manpage", "--dir", dir); code != 0 || out != "" {
		t.Fatalf("code %d, output %q, stderr %q", code, out, errOut)
	}
	page, err := os.ReadFile(filepath.Join(dir, "qfiles.1"))
	if err != nil || string(page) != out {
		t.Fatalf("the page in --dir differs from standard output, err %v", err)
	}
}

func TestManpageTreeEscapesRoff(t *testing.T) {
	root := &cobra.Command{Use: "demo", Short: "Demo tool"}
	root.PersistentFlags().Bool("dry-run", false, "Do nothing")
	root.AddCommand(&cobra.Command{Use: "go", Short: ".starts with a dot \\ and 'x", Run: func(*cobra.Command, []string) {}})
	dir := t.TempDir()
	if err := manpageTree(root, dir); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "demo.1"))
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	for _, want := range []string{`.TH "DEMO" "1"`, "demo go", `\-\-dry\-run`, "\n" + `\&.starts with a dot \e and 'x`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
}
