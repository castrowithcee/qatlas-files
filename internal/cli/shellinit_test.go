package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// TestShellInitChangesTheFolder runs the function of each shell with a stand-in for qfiles.
func TestShellInitChangesTheFolder(t *testing.T) {
	testwait.NotOnWindows(t, "the shells of shell-init are those of other systems")
	for shell, load := range map[string]string{"bash": `eval "$(cat "$INIT")"`, "zsh": `eval "$(cat "$INIT")"`, "fish": `source $INIT`} {
		t.Run(shell, func(t *testing.T) {
			path, err := exec.LookPath(shell)
			if err != nil {
				if os.Getenv("TEST_NEED_SHELLS") != "" {
					t.Fatalf("TEST_NEED_SHELLS is set, but %s is not installed", shell)
				}
				t.Skip(shell + " is not installed")
			}
			home, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			code, text, errOut := run(t, "shell-init", shell)
			if code != 0 {
				t.Fatalf("code %d, %s", code, errOut)
			}
			target := filepath.Join(home, "-it's a \"folder\" $HOME")
			program := "#!/bin/sh\nif [ \"$1\" = stay ]; then exit 4; fi\nprintf %s \"$TARGET\" >\"$" + LastFolderEnv + "\"\nexit 3\n"
			for name, text := range map[string]string{"init": text, "qfiles": program} {
				if err := os.WriteFile(filepath.Join(home, name), []byte(text), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			for _, dir := range []string{target, filepath.Join(home, "tmp")} {
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
			}
			status := "$?"
			if shell == "fish" {
				status = "$status"
			}
			script := load + "\nqfiles stay\necho " + status + "; pwd\nqfiles x\necho " + status + "; pwd"
			cmd := exec.Command(path, "-c", script)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "PATH=" + home + ":" + os.Getenv("PATH"), "TMPDIR=" + filepath.Join(home, "tmp"), "INIT=" + filepath.Join(home, "init"), "TARGET=" + target}
			out, err := cmd.CombinedOutput()
			if want := strings.Join([]string{"4", home, "3", target, ""}, "\n"); err != nil || string(out) != want {
				t.Errorf("got %q, %v, want %q", out, err, want)
			}
			if left, err := os.ReadDir(filepath.Join(home, "tmp")); err != nil || len(left) != 0 {
				t.Errorf("the function leaves %v, %v", left, err)
			}
		})
	}
}

func TestShellInitNeedsAKnownShell(t *testing.T) {
	for _, args := range [][]string{{"shell-init"}, {"shell-init", "tcsh"}} {
		if code, out, _ := run(t, args...); code == 0 || out != "" {
			t.Errorf("%q: code %d, output %q", args, code, out)
		}
	}
}

// TestShellInitChangesTheFolderOfPowerShell runs the function in each PowerShell with this test program as qfiles.
func TestShellInitChangesTheFolderOfPowerShell(t *testing.T) {
	shells := []string{"pwsh"}
	if runtime.GOOS == "windows" {
		shells = append(shells, "powershell")
	}
	for _, shell := range shells {
		t.Run(shell, func(t *testing.T) {
			path, err := exec.LookPath(shell)
			if err != nil {
				if os.Getenv("CI") != "" {
					t.Fatalf("%s is not installed", shell)
				}
				t.Skip(shell + " is not installed")
			}
			followsFolder(t, path)
		})
	}
}

// standIn puts the function of shell-init, this test program as qfiles and the folders of the test into a new one.
func standIn(t *testing.T) (home, target, tmp string) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	code, function, errOut := run(t, "shell-init", "powershell")
	if code != 0 {
		t.Fatalf("code %d, %s", code, errOut)
	}
	program, name := "qfiles", "-it's a \"folder\" [x] $HOME"
	if runtime.GOOS == "windows" {
		// Windows allows no quote in a name.
		program, name = "qfiles.exe", "-it's a [folder] $HOME"
	}
	target, tmp = filepath.Join(home, name), filepath.Join(home, "tmp")
	for file, text := range map[string][]byte{"init": []byte(function), program: self} {
		if err := os.WriteFile(filepath.Join(home, file), text, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{target, tmp} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return home, target, tmp
}

// followsFolder runs the function in the PowerShell at path.
func followsFolder(t *testing.T, path string) {
	t.Helper()
	home, target, tmp := standIn(t)
	script := "$ProgressPreference = 'SilentlyContinue'\n" +
		"Invoke-Expression (Get-Content -Raw -LiteralPath $env:INIT)\n" +
		"qfiles stay; $LASTEXITCODE; (Get-Location).ProviderPath\n" +
		"qfiles 'a b'; $LASTEXITCODE; (Get-Location).ProviderPath\n" +
		"\"<$env:" + LastFolderEnv + ">\""
	cmd := exec.Command(path, "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Dir = home
	cmd.Env = append(os.Environ(), "HOME="+home, "PATH="+home+string(os.PathListSeparator)+os.Getenv("PATH"),
		"TMPDIR="+tmp, "TMP="+tmp, "TEMP="+tmp, "INIT="+filepath.Join(home, "init"), "TARGET="+target,
		leaveEnv+"=1", "POWERSHELL_TELEMETRY_OPTOUT=1", "DOTNET_EnableDiagnostics=0", LastFolderEnv+"=")
	out, err := cmd.CombinedOutput()
	got := strings.ReplaceAll(string(out), "\r\n", "\n")
	if want := strings.Join([]string{"4", home, "3", target, "<>", ""}, "\n"); err != nil || got != want {
		t.Errorf("got %q, %v, want %q", got, err, want)
	}
	if left, err := filepath.Glob(filepath.Join(tmp, "*.tmp")); err != nil || len(left) != 0 {
		t.Errorf("the function leaves %v, %v", left, err)
	}
}
