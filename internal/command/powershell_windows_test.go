package command_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-files/internal/command"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// powerShells are those of this device by name. The runners of the CI have both.
func powerShells(t *testing.T) map[string]string {
	t.Helper()
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{"Windows PowerShell": filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe")}
	newest, err := local.PowerShell()
	if err != nil {
		t.Fatal(err)
	}
	if strings.EqualFold(filepath.Base(newest), "pwsh.exe") {
		out["PowerShell 7"] = newest
	} else if os.Getenv("CI") != "" {
		t.Fatalf("PowerShell 7 is missing, found %s", newest)
	}
	return out
}

// TestWhichPowerShell asks each for its version, and the one a line gets without a choice for the newest.
func TestWhichPowerShell(t *testing.T) {
	inEach(t, func(t *testing.T, run func(context.Context, string, string, ...string) (string, int, error)) {
		dir, _ := entries(t)
		out, code, err := run(t.Context(), dir, "$PSVersionTable.PSVersion.Major")
		if old := strings.HasSuffix(t.Name(), "Windows_PowerShell"); (out == "5") != old || code != 0 || err != nil {
			t.Errorf("got the version %q, %d, %v", out, code, err)
		}
	})
	dir, _ := entries(t)
	call, err := command.Typed(true, "$PSVersionTable.PSVersion.Major", nil)
	if err != nil {
		t.Fatal(err)
	}
	out := command.NewOutput()
	code, err := command.Run(t.Context(), local.New(), dir, call, out)
	if _, both := powerShells(t)["PowerShell 7"]; (text(out) != "5") != both || code != 0 || err != nil {
		t.Errorf("without a choice: %d, %v, two versions here: %v", code, err, both)
	}
}

func running(pid int) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	state, err := windows.WaitForSingleObject(h, 0)
	return err == nil && state == uint32(windows.WAIT_TIMEOUT)
}

// TestStopEndsWhatTheCommandStarted stops a command that has started two programs: one shares its console and output, and
// one has a console of its own.
func TestStopEndsWhatTheCommandStarted(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for name, program := range powerShells(t) {
		t.Run(name, func(t *testing.T) {
			dir, _ := entries(t)
			start := "(Start-Process -PassThru -FilePath '" + strings.ReplaceAll(self, "'", "''") + "' "
			line := "$env:" + doesEnv + " = 'wait'; $PID; " + start + "-NoNewWindow).Id; " + start + "-WindowStyle Hidden).Id; 'started'; Start-Sleep 600"
			call, err := command.Typed(true, line, nil)
			if err != nil {
				t.Fatal(err)
			}
			call[slices.Index(call, fsys.PowerShell)] = program
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			out, ended := command.NewOutput(), make(chan error, 1)
			go func() {
				_, err := command.Run(ctx, local.New(), dir, call, out)
				ended <- err
			}()
			var lines []string
			for more := true; more && !slices.Contains(lines, "started"); {
				var next []string
				next, more = out.Take()
				lines = append(lines, next...)
			}
			if len(lines) != 4 {
				t.Fatalf("the command says %q", lines)
			}
			var pids []int
			for _, l := range lines[:3] {
				pid, err := strconv.Atoi(l)
				if err != nil || !running(pid) {
					t.Fatalf("%q does not run, %v", l, err)
				}
				pids = append(pids, pid)
			}
			stop()
			select {
			case err := <-ended:
				if !errors.Is(err, context.Canceled) {
					t.Errorf("got %v", err)
				}
			case <-time.After(testwait.Scaled(20 * time.Second)):
				t.Fatal("the command does not end")
			}
			testwait.Until(t, 10*time.Second, "the end of what it started", func() bool { return !slices.ContainsFunc(pids, running) })
		})
	}
}
