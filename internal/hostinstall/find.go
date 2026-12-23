package hostinstall

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/release"
)

// The reasons to leave a host as it is; test for them with errors.Is.
var (
	// ErrForeign means that another program has the name of qfiles.
	ErrForeign = errors.New("is not qfiles")
	// ErrPackaged means that a package manager of the host looks after qfiles.
	ErrPackaged = errors.New("belongs to a package of the host")
	// ErrSystem means that there are no releases for the system of the host.
	ErrSystem = errors.New("has no releases of qfiles")
	// ErrNone means that qfiles is not installed.
	ErrNone = errors.New("qfiles is not installed")
)

// RefusedError names what stands in the way.
type RefusedError struct {
	// Kind is one of the errors above.
	Kind error
	// What is the path of the program, or the system.
	What string
}

func (e *RefusedError) Error() string { return fmt.Sprintf("%q %v", e.What, e.Kind) }
func (e *RefusedError) Unwrap() error { return e.Kind }

// Platform is an operating system and an architecture, in the words of Go where it has releases.
type Platform struct{ OS, Arch string }

func (p Platform) String() string { return p.OS + "/" + p.Arch }

// supported leaves out Windows, which has no shell for the installation.
func (p Platform) supported() bool { return p.OS != "windows" && release.Supported(p.OS, p.Arch) }

// platform reads what uname says.
func platform(system, machine string) Platform {
	p := Platform{strings.ToLower(system), machine}
	switch machine {
	case "x86_64":
		p.Arch = "amd64"
	case "aarch64":
		p.Arch = "arm64"
	}
	return p
}

// Found is what a host has.
type Found struct {
	System Platform
	// Home is the home directory of the user.
	Home string
	// Program is where qfiles lies, with every link followed, or what has its name. It is empty where nothing has.
	Program string
	// Version is the installed version, or "dev" for a development build. It is empty where Program is not qfiles.
	Version string
	// Packaged says that Program belongs to a package of the host.
	Packaged bool
	// called is the path that leads to Program.
	called string
}

// Installed reports whether the host has qfiles.
func (f Found) Installed() bool { return f.Version != "" }

// Place is where qfiles lies, or would come to lie.
func (f Found) Place() string {
	if f.Program != "" {
		return f.Program
	}
	return usual(f.Home)
}

// usual is where the installer for the shell puts qfiles as well.
func usual(home string) string { return path.Join(home, ".local/bin", release.Program) }

// Refusal says why nothing may be installed here, or nil.
func (f Found) Refusal() error {
	if !f.System.supported() {
		return &RefusedError{ErrSystem, f.System.String()}
	}
	return f.Foreign()
}

// Foreign says why what has the name of qfiles is nothing for this package to change, or nil.
func (f Found) Foreign() error {
	switch {
	case f.Program != "" && f.Version == "":
		return &RefusedError{ErrForeign, f.Program}
	case f.Packaged:
		return &RefusedError{ErrPackaged, f.Program}
	}
	return nil
}

const (
	// loginTime is how long the start files of the user may take, which can do anything.
	loginTime = 5 * time.Second
	findTime  = 30 * time.Second
	// maxSaid bounds what a program of the host may say.
	maxSaid = 64 << 10
)

// loginScript prints the environment of the login shell, the same way for every shell that knows both options.
const loginScript = `case ${SHELL##*/} in
sh | bash | dash | ash | ksh | zsh | fish) exec "$SHELL" -l -c env ;;
esac
exec env`

// findScript takes the folders to look in, and names the system, the home, and then the first qfiles there with the path
// behind its links, whether a package owns it, and the first line it says about its version.
const findScript = `uname -s
uname -m
printf '%s\n' "$HOME"
IFS=:
set -f
for d in ${1:-$PATH} "$HOME/.local/bin"; do
	f=$d/qfiles
	case $d in /*) ;; *) continue ;; esac
	[ -f "$f" ] && [ -x "$f" ] || continue
	real=$(readlink -f "$f" 2>/dev/null) || real=$f
	owned=no
	case $real in */Cellar/* | /nix/store/* | /gnu/store/* | /snap/*) owned=yes ;; esac
	for n in "$f" "$real"; do
		if dpkg-query -S "$n" || rpm -qf "$n" || pacman -Qo "$n" || apk info -W "$n"; then owned=yes; fi
	done >/dev/null 2>&1
	printf '%s\n' "$f" "$owned" "$("$f" version </dev/null 2>/dev/null | head -n 1)"
	exit 0
done`

// Find looks for qfiles on the host behind files. It changes nothing and asks nothing.
func Find(ctx context.Context, files fsys.FS) (Found, error) {
	ctx, stop := context.WithTimeout(fsys.Quiet(fsys.OwnRights(ctx)), findTime)
	defer stop()
	search, _, err := login(ctx, files)
	if err != nil {
		return Found{}, err
	}
	said, err := output(ctx, files, "sh", "-c", findScript, "sh", search)
	if err != nil {
		return Found{}, err
	}
	lines := strings.Split(strings.TrimSuffix(said, "\n"), "\n")
	if len(lines) != 3 && len(lines) != 6 || !strings.HasPrefix(lines[2], "/") {
		return Found{}, fmt.Errorf("the host does not say what it is: %q", said)
	}
	out := Found{System: platform(lines[0], lines[1]), Home: path.Clean(lines[2])}
	if len(lines) == 3 {
		// What has the name but cannot run is in the way as well.
		if _, err := files.Lstat(ctx, usual(out.Home)); err == nil {
			out.Program = usual(out.Home)
		} else if !errors.Is(err, fsys.ErrNotExist) {
			return Found{}, err
		}
		return out, nil
	}
	out.called, out.Packaged, out.Version = path.Clean(lines[3]), lines[4] == "yes", versionOf(lines[5])
	if out.Program, err = fsys.RealPath(ctx, files, out.called); err != nil {
		return Found{}, err
	}
	return out, nil
}

// versionOf reads the answer of "qfiles version", or returns "" for that of another program.
func versionOf(line string) string {
	version, ok := strings.CutPrefix(strings.TrimSpace(line), release.Program+" ")
	if _, _, number := numbers(version); !ok || !number && version != "dev" || strings.ContainsFunc(version, odd) {
		return ""
	}
	return version
}

// odd is true for what no version holds.
func odd(r rune) bool {
	return (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && !strings.ContainsRune(".-+", r)
}

// login returns the PATH and the name of the shell the user logs in with. Start files that fail or hang leave those of
// a command.
func login(ctx context.Context, files fsys.FS) (search, shell string, err error) {
	short, stop := context.WithTimeout(ctx, loginTime)
	defer stop()
	said, err := output(short, files, "sh", "-c", loginScript)
	if err != nil && (ctx.Err() != nil || errors.Is(err, fsys.ErrDisconnected)) {
		return "", "", err
	}
	for line := range strings.SplitSeq(said, "\n") {
		if v, ok := strings.CutPrefix(line, "PATH="); ok {
			search = v
		}
		if v, ok := strings.CutPrefix(line, "SHELL="); ok {
			shell = path.Base(v)
		}
	}
	return search, shell, nil
}

// PathLine is the line for a start file that lets the shell of the user find the program at place, or "" where it does so already.
func PathLine(ctx context.Context, files fsys.FS, home, place string) (string, error) {
	search, shell, err := login(fsys.Quiet(fsys.OwnRights(ctx)), files)
	dir := path.Dir(place)
	if err != nil || slices.Contains(strings.Split(search, ":"), dir) {
		return "", err
	}
	if rest, ok := strings.CutPrefix(fsys.ShortenHome(home, dir), "~"); ok {
		dir = "$HOME" + rest
	}
	if shell == "fish" {
		return `fish_add_path "` + dir + `"`, nil
	}
	return `export PATH="` + dir + `:$PATH"`, nil
}

// output runs a command and returns what it says.
func output(ctx context.Context, files fsys.FS, args ...string) (string, error) {
	var out, wrong limited
	code, err := files.Run(ctx, fsys.Command{Args: args, Stdout: &out, Stderr: &wrong})
	if err == nil && code != 0 {
		err = fmt.Errorf("%s ends with code %d", path.Base(args[0]), code)
	}
	if said := strings.TrimSpace(wrong.String()); err != nil && said != "" {
		err = fmt.Errorf("%w: %s", err, said)
	}
	return out.String(), err
}

// limited keeps the beginning of what is written.
type limited struct{ kept []byte }

func (l *limited) Write(p []byte) (int, error) {
	l.kept = append(l.kept, p[:min(len(p), maxSaid-len(l.kept))]...)
	return len(p), nil
}

func (l *limited) String() string { return string(l.kept) }
