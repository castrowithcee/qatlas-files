package command_test

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// doesEnv makes this test program do something else: tell its arguments, or wait.
const doesEnv = "QFILES_TEST_DOES"

func TestMain(m *testing.M) {
	switch os.Getenv(doesEnv) {
	case "tell":
		for _, arg := range os.Args[1:] {
			fmt.Println(base64.StdEncoding.EncodeToString([]byte(arg)))
		}
		os.Exit(3)
	case "wait":
		time.Sleep(10 * time.Minute)
	default:
		os.Exit(m.Run())
	}
}

// inEach runs check with every PowerShell of this device: Windows PowerShell and PowerShell 7.
func inEach(t *testing.T, check func(t *testing.T, run func(ctx context.Context, dir, line string, entries ...string) (string, int, error))) {
	t.Helper()
	for name, program := range powerShells(t) {
		t.Run(name, func(t *testing.T) {
			check(t, func(ctx context.Context, dir, line string, entries ...string) (string, int, error) {
				t.Helper()
				call, err := command.Typed(true, line, entries)
				if err != nil {
					t.Fatal(err)
				}
				call[slices.Index(call, fsys.PowerShell)] = program
				out := command.NewOutput()
				code, err := command.Run(ctx, local.New(), dir, call, out)
				return text(out), code, err
			})
		})
	}
}

// entries makes files with these names in a folder of their own. The first holds 0, the next 1.
func entries(t *testing.T, names ...string) (dir string, paths []string) {
	t.Helper()
	dir = fsys.ParsePath(t.TempDir())
	for i, name := range names {
		paths = append(paths, dir+"/"+name)
		if err := os.WriteFile(fsys.Native("", dir+"/"+name), []byte(fmt.Sprint(i)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, paths
}

// arrives fails unless each line of out is one of paths in base64.
func arrives(t *testing.T, out string, paths []string) {
	t.Helper()
	got := strings.Split(out, "\n")
	if len(got) != len(paths) {
		t.Errorf("%d lines for %d entries:\n%.1000s", len(got), len(paths), out)
		return
	}
	for i, p := range paths {
		if raw, err := base64.StdEncoding.DecodeString(got[i]); err != nil || string(raw) != fsys.Native("", p) {
			t.Errorf("%q arrives as %q, %v", p, raw, err)
		}
	}
}

// TestPowerShellHardNames hands over names that PowerShell would take apart, run or read as an option, to a function, a
// cmdlet and a program.
func TestPowerShellHardNames(t *testing.T) {
	names := []string{"two words", "it's", "$(New-Item ran)", "$HOME", "a;New-Item ran", "a&New-Item ran&b", "-Recurse", "-rf", "größe ÄÖ 日", "back`tick", "`$x", "[ab]",
		"%PATH%", "{}", "@x", "a,b", "(x)", "#x", "\u2018New-Item ran\u2019", "\u201cx\u201d", "\u2019; New-Item ran; \u2018"}
	if runtime.GOOS != "windows" {
		names = append(names, `a "quoted" b`, "line\nbreak")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	inEach(t, func(t *testing.T, run func(context.Context, string, string, ...string) (string, int, error)) {
		dir, paths := entries(t, names...)
		for line, wantCode := range map[string]int{
			"function f { foreach ($a in $args) { [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($a)) } }; f {}":             0,
			"Write-Output {} | ForEach-Object { [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($_)) }":                       0,
			"$env:" + doesEnv + " = 'tell'; & '" + strings.ReplaceAll(self, "'", "''") + "' {} # the program of this test ends with 3": 3,
		} {
			out, code, err := run(t.Context(), dir, line, paths...)
			if code != wantCode || err != nil {
				t.Errorf("%s: got %d, %v", line, code, err)
			}
			arrives(t, out, paths)
		}
		out, code, err := run(t.Context(), dir, "Write-Output {} | ForEach-Object { Get-Content -Raw -LiteralPath $_ }", paths...)
		if got := strings.Split(out, "\n"); len(got) != len(names) || got[0] != "0" || got[len(got)-1] != fmt.Sprint(len(names)-1) || code != 0 || err != nil {
			t.Errorf("the files hold %q, %d, %v", got, code, err)
		}
		if left, err := os.ReadDir(fsys.Native("", dir)); err != nil || len(left) != len(names) {
			t.Errorf("a name ran: %v, %v", left, err)
		}
	})
}

// TestPowerShellRefusesWhatReadsNames proves that no name reaches a program or a cmdlet that would read more in it.
func TestPowerShellRefusesWhatReadsNames(t *testing.T) {
	inEach(t, func(t *testing.T, run func(context.Context, string, string, ...string) (string, int, error)) {
		dir, paths := entries(t, "plain name", "a&echo ran", "100%", "[ab].txt", "a.txt")
		plain, joined, percent, brackets := paths[0], paths[1], paths[2], paths[3]
		// Both systems run it, each in its own way.
		text := "#!/bin/sh\necho got it\n"
		if runtime.GOOS == "windows" {
			text = "@echo got it\r\n"
		}
		if err := os.WriteFile(filepath.Join(fsys.Native("", dir), "show.cmd"), []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			line, entry, want string
			code              int
		}{
			{"./show.cmd {}", plain, "got it", 0},
			{"./show.cmd {}", joined, "qfiles: cmd.exe", 1},
			{"Set-Alias show ./show.cmd; show {}", percent, "qfiles: cmd.exe", 1},
			{"./show.cmd", joined, "got it", 0},
			{"Get-Item {} | ForEach-Object Name", plain, "plain name", 0},
			{"Get-Item {} | ForEach-Object Name", brackets, "qfiles: a name holds brackets", 1},
			{"gi {} | ForEach-Object Name", brackets, "qfiles: a name holds brackets", 1},
			{"Get-Item -LiteralPath {} | ForEach-Object Name", brackets, "[ab].txt", 0},
			{"Get-Item *.txt | ForEach-Object Name", brackets, "a.txt", 0},
		} {
			out, code, err := run(t.Context(), dir, c.line, c.entry)
			ran := strings.HasPrefix(c.want, "qfiles:") && strings.Contains(out, "got it")
			if !strings.Contains(out, c.want) || ran || code != c.code || err != nil {
				t.Errorf("%s with %s: got %q, %d, %v", c.line, c.entry, out, code, err)
			}
		}
	})
}

func TestPowerShellCodeAndBothStreams(t *testing.T) {
	inEach(t, func(t *testing.T, run func(context.Context, string, string, ...string) (string, int, error)) {
		dir, _ := entries(t)
		// Windows PowerShell does not start in such a folder by itself.
		dir += "/[a] folder"
		if err := os.Mkdir(fsys.Native("", dir), 0o700); err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			line string
			code int
			want []string
		}{
			{"'größe'; [Console]::Error.WriteLine('Fehler ü'); exit 3", 3, []string{"größe", "Fehler ü"}},
			{"Get-Item -LiteralPath nothing-here", 1, []string{"nothing-here"}},
			{"no-such-command", 1, []string{"no-such-command"}},
			{"'a' | | 'b'", 1, []string{"An empty pipe element"}},
			{"(Get-Location).Path", 0, []string{fsys.Native("", dir)}},
			{"\"<$env:QFILES_SCRIPT>\"", 0, []string{"<>"}},
			{"exit 0", 0, nil},
		} {
			out, code, err := run(t.Context(), dir, c.line)
			if code != c.code || err != nil || strings.Contains(out, "CLIXML") || strings.Contains(out, "snippet_") {
				t.Errorf("%s: got %q, %d, %v", c.line, out, code, err)
			}
			for _, want := range c.want {
				if !strings.Contains(out, want) {
					t.Errorf("%s: got %q, want %q in it", c.line, out, want)
				}
			}
		}
	})
}

// TestPowerShellValuesStayOneArgument hands a value of a snippet to a program, both as a snippet of qfiles and as the
// line of qfiles snip. Where PowerShell would take it apart, the program does not run.
func TestPowerShellValuesStayOneArgument(t *testing.T) {
	// Whether PowerShell before 7.3, or one told to be like it, would make several arguments of the value.
	values := map[string]bool{
		`a" "b`: true, `say "hi"`: true, `x y\`: true,
		`x\`: false, "it's": false, "$(New-Item ran)": false, "a; New-Item ran": false, "-Recurse": false,
	}
	for name, powershell := range powerShells(t) {
		t.Run(name, func(t *testing.T) {
			dir, _ := entries(t)
			for value, split := range values {
				old := name == "Windows PowerShell"
				handsOver(t, powershell, dir, "", value, split && old)
				handsOver(t, powershell, dir, "$PSNativeCommandArgumentPassing = 'Legacy'; ", value, split)
			}
			if left, err := os.ReadDir(fsys.Native("", dir)); err != nil || len(left) != 0 {
				t.Errorf("a value ran: %v, %v", left, err)
			}
		})
	}
}

// handsOver runs set and this program with value in both ways of a snippet.
func handsOver(t *testing.T, powershell, dir, set, value string, refused bool) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	snippet := set + "$env:" + doesEnv + " = 'tell'; & '" + strings.ReplaceAll(self, "'", "''") + "' {{v}}"
	v := snippets.Values{Named: map[string]string{"v": value}}
	call, err := command.PowerShellSnippet(snippet, v)
	if err != nil {
		t.Fatal(err)
	}
	line, _, err := snippets.LineFor(snippets.ShellPowerShell, snippet, v)
	if err != nil {
		t.Fatal(err)
	}
	confirmed, err := command.PowerShellLine(line)
	if err != nil {
		t.Fatal(err)
	}
	for what, call := range map[string][]string{"snippet " + set: call, "line " + set: confirmed} {
		call[slices.Index(call, fsys.PowerShell)] = powershell
		out := command.NewOutput()
		code, err := command.Run(t.Context(), local.New(), dir, call, out)
		got, want, wantCode := text(out), base64.StdEncoding.EncodeToString([]byte(value)), 3
		ok := got == want
		if refused {
			wantCode, ok = 1, strings.Contains(got, "qfiles: this PowerShell")
		}
		if !ok || code != wantCode || err != nil {
			t.Errorf("%s %q: got %q, %d, %v, refused %v", what, value, got, code, err, refused)
		}
	}
}
