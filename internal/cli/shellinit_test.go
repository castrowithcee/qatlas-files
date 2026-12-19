package cli

import (
	"os"
	"os/exec"
	"path/filepath"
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
