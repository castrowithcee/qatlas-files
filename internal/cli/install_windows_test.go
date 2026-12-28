package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/charmbracelet/x/ansi"
	"golang.org/x/crypto/ssh"
	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-kit/release/releasetest"

	"github.com/castrowithcee/qatlas-files/internal/release"
	"github.com/castrowithcee/qatlas-files/internal/releasefake"
	"github.com/castrowithcee/qatlas-files/internal/testwait"
)

// TestInstallScript installs with the command of the README, also over a program that runs.
func TestInstallScript(t *testing.T) {
	signer := releasetest.NewSigner(t)
	srv := serveStamped(t, signer, "v0.1.1", "v0.1.0")
	foreign := serveStamped(t, releasetest.NewSigner(t), "v0.1.1")
	command := installCommand(t, srv, "v0.1.1")
	for _, shell := range powerShells(t) {
		t.Run(filepath.Base(shell), func(t *testing.T) {
			t.Parallel()
			u := newWindowsUser(t, srv, signer, "me")
			refused := func() {
				t.Helper()
				code, said := u.end(u.powerShell(shell, command, "QFILES_INSTALL_BASE_URL="+foreign.Downloads()))
				// PowerShell breaks the message into lines, the newer one with a bar before each.
				words := strings.NewReplacer(" ", "", "\r", "", "\n", "", "|", "").Replace(ansi.Strip(said))
				if code == 0 || !strings.Contains(words, "signatureofchecksums.txtisinvalid") {
					t.Fatalf("a foreign signature: code %d, %s", code, said)
				}
			}
			install := func(version string) (int, string) {
				t.Helper()
				return u.end(u.powerShell(shell, command, "QFILES_VERSION="+version))
			}
			refused()
			for _, path := range []string{filepath.Dir(u.bin), u.path} {
				if _, err := os.Lstat(path); !os.IsNotExist(err) {
					t.Errorf("a foreign signature leaves %s, %v", path, err)
				}
			}

			if code, said := install("v0.1.0"); code != 0 {
				t.Fatalf("code %d, %s", code, said)
			}
			u.is("v0.1.0")
			u.onPath()
			refused()
			u.is("v0.1.0")

			end := u.stay("qfiles")
			if code, said := install(""); code != 0 {
				t.Fatalf("over a running program: code %d, %s", code, said)
			}
			u.is("v0.1.1")
			// The first program still runs under the name that the next installation needs. It may fail for that, but
			// must leave a whole installation.
			want := "v0.1.1"
			if code, said := install("v0.1.0"); code == 0 {
				want = "v0.1.0"
			} else {
				t.Logf("code %d, %s", code, said)
			}
			u.is(want)
			end()
			u.tidy()
			u.is(want)
			u.onPath()
		})
	}
}

// TestInstallScriptAsStandardUser installs as on a new computer: without the rights of an administrator, where scripts
// may not run, with the ssh-keygen of Windows and a home folder with a space and an umlaut.
func TestInstallScriptAsStandardUser(t *testing.T) {
	signer := releasetest.NewSigner(t)
	srv := serveStamped(t, signer, "v0.1.0")
	u := newWindowsUser(t, srv, signer, "Jörg Test")
	const users = "*S-1-5-32-545"
	if out, err := exec.Command("icacls", filepath.Dir(u.log), "/grant", users+":(OI)(CI)F", "/T", "/Q").CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v\n%s", err, out)
	}
	const refuseAdministrator = "if (([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent())." +
		"IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) { throw 'still an administrator' }; "
	openSSH := filepath.Join(os.Getenv("SystemRoot"), "System32", "OpenSSH")
	cmd := u.powerShell(powerShells(t)[0], refuseAdministrator+installCommand(t, srv, "v0.1.0"), "PATH="+openSSH+";"+os.Getenv("PATH"))
	cmd.Args = slices.Insert(cmd.Args, 1, "-ExecutionPolicy", "Restricted")
	cmd.SysProcAttr = &syscall.SysProcAttr{Token: standardUser(t)}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v, %s", err, out)
	}
	u.is("v0.1.0")
	u.onPath()
}

// installCommand is the one of the README, but with the script of the release tag from srv.
func installCommand(t *testing.T, srv *releasefake.Server, tag string) string {
	t.Helper()
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	const script = "https://github.com/" + release.Repository + "/releases/latest/download/install.ps1"
	for line := range strings.Lines(string(readme)) {
		if strings.HasPrefix(line, "irm "+script) {
			return strings.Replace(strings.TrimSpace(line), script, srv.Downloads()+"/download/"+tag+"/install.ps1", 1)
		}
	}
	t.Fatal("the README has no command for PowerShell")
	return ""
}

// windowsUser is a home folder to install in, with a file in place of the PATH of the user.
type windowsUser struct {
	*installation
	path string
}

func newWindowsUser(t *testing.T, srv *releasefake.Server, trusted ssh.Signer, name string) *windowsUser {
	t.Helper()
	p := newInstallation(t, srv, trusted, filepath.Join(name, "Programs", release.Program))
	root := filepath.Dir(p.log)
	home, temp := filepath.Join(root, name), filepath.Join(root, name, "Temp")
	if err := os.MkdirAll(temp, 0o755); err != nil {
		t.Fatal(err)
	}
	u := &windowsUser{installation: p, path: filepath.Join(root, "user-path")}
	// Without the last two the script would change the account that runs the test.
	p.env = append(p.env, "USERPROFILE="+home, "LOCALAPPDATA="+home, "TEMP="+temp, "TMP="+temp, "QFILES_VERSION=",
		"QFILES_INSTALL_BASE_URL="+srv.Downloads(), "QFILES_INSTALL_PREFIX="+filepath.Dir(p.bin), "QFILES_INSTALL_USER_PATH_FILE="+u.path)
	return u
}

// powerShell runs a command as if the person had typed it, for a while at most.
func (u *windowsUser) powerShell(shell, command string, env ...string) *exec.Cmd {
	ctx, cancel := context.WithTimeout(u.t.Context(), testwait.Scaled(time.Minute))
	u.t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-Command", command)
	cmd.Env = append(slices.Clone(u.env), env...)
	cmd.WaitDelay = time.Second // what it started may keep the output open
	return cmd
}

// onPath wants the folder of the program on the PATH of the user, once.
func (u *windowsUser) onPath() {
	u.t.Helper()
	if got, err := os.ReadFile(u.path); err != nil || string(got) != u.bin {
		u.t.Errorf("the PATH is %q, %v, want %q", got, err, u.bin)
	}
}

// standardUser is this account without the rights of an administrator.
func standardUser(t *testing.T) syscall.Token {
	t.Helper()
	const scopeUser, normalUser, levelOpen = 2, 0x20000, 1 // SAFER_SCOPEID_USER, SAFER_LEVELID_NORMALUSER, SAFER_LEVEL_OPEN
	advapi := windows.NewLazySystemDLL("advapi32.dll")
	var level windows.Handle
	if ok, _, err := advapi.NewProc("SaferCreateLevel").Call(scopeUser, normalUser, levelOpen, uintptr(unsafe.Pointer(&level)), 0); ok == 0 {
		t.Fatal(err)
	}
	defer func() { _, _, _ = advapi.NewProc("SaferCloseLevel").Call(uintptr(level)) }()
	var token syscall.Token
	if ok, _, err := advapi.NewProc("SaferComputeTokenFromLevel").Call(uintptr(level), 0, uintptr(unsafe.Pointer(&token)), 0, 0); ok == 0 {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = token.Close() })
	return token
}
