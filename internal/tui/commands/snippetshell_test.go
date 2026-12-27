package commands_test

import (
	"context"
	"encoding/base64"
	"io"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-kit/snippets"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/store"
	"github.com/castrowithcee/qatlas-files/internal/tui/tuitest"
)

const shelled = `version: 1
snippets:
  - name: Sh count
    command: wc -l {}
    keys: {qfiles: "1"}
  - name: PS count
    command: Get-Item {}
    shell: powershell
    keys: {qfiles: "1"}
  - name: PS greet
    command: Write-Output {{who}}
    shell: powershell
  - name: PS only key
    command: Get-Date
    shell: powershell
    keys: {qfiles: "2"}
`

// deviceScreen is snippetScreen on a device and host that run Windows, or on ones that do not.
func deviceScreen(t *testing.T, windows bool) (s *screenWith, ran *fsys.Command) {
	t.Helper()
	f := host(t)
	f.Windows = windows
	ran = &fsys.Command{}
	f.Command = func(_ context.Context, c fsys.Command) (int, error) {
		if len(c.Args) < 4 {
			return 1, nil
		}
		*ran = c
		_, err := io.WriteString(c.Stdout, "done\n")
		return 0, err
	}
	term := tuitest.Plain
	term.Windows = windows
	s = &screenWith{}
	s.Screen, s.keep = startOn(t, term, f, "/srv", nil, false, func(keep *store.Store) {
		file, err := keep.Snippets()
		must(t, err)
		s.file = file.Path()
		must(t, os.WriteFile(s.file, []byte(shelled), 0o600))
	})
	return s, ran
}

// handed is what the call gives PowerShell as values.
func handed(t *testing.T, call []string) (values []string) {
	t.Helper()
	i := slices.IndexFunc(call, func(e string) bool { return strings.HasPrefix(e, snippets.PowerShellEnv+"=") })
	if i < 0 || !slices.Contains(call, fsys.PowerShell) || slices.Contains(call, "sh") {
		t.Fatalf("not a call of PowerShell: %q", call)
	}
	for _, item := range strings.Split(strings.TrimPrefix(call[i], snippets.PowerShellEnv+"="), ",") {
		if item == "" {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(item[1:])
		must(t, err)
		values = append(values, string(raw))
	}
	return values
}

func TestSnippetsOfTheShellOnly(t *testing.T) {
	for _, windows := range []bool{true, false} {
		s, _ := deviceScreen(t, windows)
		shown, hidden := []string{"Sh count"}, []string{"PS count", "PS greet", "PS only key"}
		if windows {
			shown, hidden = hidden, shown
		}
		s.Lacks("Snippet keys")
		s.Press("&")
		s.Has(shown...)
		s.Lacks(hidden...)
		s.Press("esc", ":")
		s.Type("count")
		s.Has("Snippet " + map[bool]string{true: "PS", false: "Sh"}[windows] + " count")
		s.Lacks("Snippet " + map[bool]string{true: "Sh", false: "PS"}[windows] + " count")
		s.Press("esc", "k")
		s.Press("/")
		s.Type("only")
		if windows {
			s.Has("PS only key")
		} else {
			s.Lacks("PS only key")
		}
	}
}

// A key that a snippet of each shell holds runs the one of the shell, and {} hands over the entries as Windows writes
// them, apart from the script.
func TestSnippetKeyRunsTheShell(t *testing.T) {
	s, ran := deviceScreen(t, true)
	s.Press("1")
	s.Has("done")
	entry := fsys.Native("", "/srv/-rf")
	if got := handed(t, ran.Args); !slices.Equal(got, []string{entry}) || strings.Contains(strings.Join(ran.Args, " "), "-rf") {
		t.Errorf("handed %q in %q", got, ran.Args)
	}

	s, ran = deviceScreen(t, false)
	s.Press("2")
	if ran.Args != nil {
		t.Errorf("ran %q", ran.Args)
	}
	s.Press("1")
	if want := []string{"sh", "-c", `wc -l "$@"`, "sh", "/srv/-rf"}; !slices.Equal(ran.Args, want) {
		t.Errorf("ran %q, want %q", ran.Args, want)
	}
}

// A value is never a part of the script, and entries the snippet does not ask for stay out.
func TestPowerShellSnippetValues(t *testing.T) {
	s, ran := deviceScreen(t, true)
	s.Press("&")
	s.Type("greet")
	s.Press("enter")
	s.Type(`a" SECRET; rm x`)
	s.Press("enter")
	s.Has("done")
	if got := handed(t, ran.Args); !slices.Equal(got, []string{`a" SECRET; rm x`}) || strings.Contains(strings.Join(ran.Args, " "), "SECRET") {
		t.Errorf("handed %q in %q", got, ran.Args)
	}
}

func TestSavingFromTheCommandTakesTheShell(t *testing.T) {
	for _, windows := range []bool{true, false} {
		s, _ := deviceScreen(t, windows)
		s.Press("!")
		s.Type("Get-Date")
		s.Press("ctrl+s")
		s.Type("fresh")
		s.Press("ctrl+s")
		s.Has("Saved the snippet fresh.")
		all := stored(t, s)
		if want := map[bool]string{true: snippets.ShellPowerShell}[windows]; all[len(all)-1].Shell != want {
			t.Errorf("windows %v: stored %+v", windows, all[len(all)-1])
		}
	}
}
