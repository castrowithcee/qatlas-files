package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"
	"github.com/castrowithcee/qatlas-kit/selfupdate"

	"github.com/castrowithcee/qatlas-files/internal/release"
)

// minimumVersion is the oldest release that can be installed.
const minimumVersion = "v0.1.0"

// migrateCommand is the arguments' second word of the transition step. Every older installation calls the new
// program with "update migrate <previous version>", so it never changes.
const migrateCommand = "migrate"

// selfUpdateHost is everything the self-update takes from the machine. Production code never changes it; tests
// replace it so that no real release server, key or installed file is involved.
var selfUpdateHost = struct {
	api        func() string
	keys       func() []ssh.PublicKey
	executable func() (string, error)
}{release.API, release.TrustedKeys, os.Executable}

// errNoWindows stands in for an update until there are releases for Windows.
var errNoWindows = errors.New("there are no releases of qfiles for Windows yet")

func newUpdateClient() (*selfupdate.Client, error) {
	if runtime.GOOS == "windows" && version != "dev" {
		return nil, errNoWindows
	}
	exe, err := selfUpdateHost.executable()
	if err != nil {
		return nil, fmt.Errorf("cannot find the running program: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return &selfupdate.Client{
		RepositoryAPI:  strings.TrimRight(selfUpdateHost.api(), "/"),
		CurrentVersion: version,
		MinimumVersion: minimumVersion,
		ArchiveName:    release.ArchiveName,
		UserAgent:      release.Program + "/" + version,
		Namespace:      release.Namespace,
		SignatureAsset: release.SignatureAsset,
		TrustedKeys:    selfUpdateHost.keys(),
		ProgramName:    release.Program,
		Companions:     manpageCompanions(exe),
		Executable:     exe,
		// The kit runs this step in the new program after every install, with the previous version appended.
		TransitionArgs: []string{"update", migrateCommand},
		// No release has changed stored state yet, so an older one is accepted as it is. Check here what the older
		// program has to read once that changes.
		ValidateRollback: func(context.Context, *selfupdate.Prepared) error { return nil },
	}, nil
}

// manpageCompanions is the manpage of the release, installed beside the program where the installer put it:
// <prefix>/bin/qfiles and <prefix>/share/man/man1. A program outside a bin folder has no known manpage place.
func manpageCompanions(exe string) []selfupdate.Companion {
	bin := filepath.Dir(exe)
	if filepath.Base(bin) != "bin" {
		return nil
	}
	man := filepath.Join(filepath.Dir(bin), "share", "man", "man1", filepath.Base(release.ManEntry))
	return []selfupdate.Companion{{Entry: release.ManEntry, Path: man}}
}

// noUpdateCheck names the variable that, when not empty, keeps the interface from asking for a newer release.
const noUpdateCheck = "QFILES_NO_UPDATE_CHECK"

// NewerRelease returns the function that names the newest stable release when it is newer than this program, and ""
// otherwise. It is nil in a development build and when the person switched the check off.
func NewerRelease() func(context.Context) (string, error) {
	updater, err := newUpdateClient()
	if err != nil || version == "dev" || os.Getenv(noUpdateCheck) != "" {
		return nil
	}
	return func(ctx context.Context) (string, error) {
		latest, err := updater.Check(ctx)
		if err != nil || !latest.UpdateAvailable {
			return "", err
		}
		return latest.Latest, nil
	}
}

const updateLong = "update installs the newest stable release of qfiles, or the release named with --version, which may be a\n" +
	"release candidate or an older release. It verifies the signature over the checksums of the release against the key\n" +
	"built into qfiles, then the checksum of the archive, before it changes anything; any failure leaves the\n" +
	"installation unchanged. Then it replaces the program and its manpage, and the newly installed program runs the\n" +
	"transitions of its release for the stored state, each once. If one fails, it is taken back and the previous\n" +
	"program is put back. With --check it only reports the installed version and the release it would install.\n" +
	"The interface looks for a newer release when it starts and says so; a non-empty " + noUpdateCheck + "\n" +
	"switches that off. There U looks for the newest stable release at any time and installs it in the same way after\n" +
	"a question. A development build cannot update; install a release first."

func newUpdateCommand(program *cobracli.Program) *cobra.Command {
	var tag string
	var check bool
	var gate *cobracli.Gate
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update qfiles to the newest stable release or to the one named with --version",
		Long:  updateLong,
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return runUpdate(c, program, gate, tag, check)
		},
	}
	cmd.Flags().StringVar(&tag, "version", "", "Release to install, such as v1.2.3 or v1.2.3-rc.1; default: the newest stable release")
	cmd.Flags().BoolVar(&check, "check", false, "Report what would be installed, change nothing")
	gate = program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.AddCommand(newMigrateCommand(program))
	return cmd
}

func runUpdate(c *cobra.Command, program *cobracli.Program, gate *cobracli.Gate, tag string, check bool) error {
	updater, target, err := findRelease(c.Context(), tag)
	if err != nil {
		var te *selfupdate.TargetError
		if errors.As(err, &te) {
			return &cli.Failure{Code: output.CodeUsage, Usage: true, Message: err.Error(),
				NextStep: "Run 'qfiles update --check' to see the newest stable release."}
		}
		return updateFailure(err)
	}
	if target.Current {
		return emitUpdate(c, program, updateReport{installed: version, target: version, checkOnly: check})
	}
	if check {
		return emitUpdate(c, program, updateReport{installed: version, target: target.Version, available: true, checkOnly: true})
	}
	return gate.Run(cobracli.Request{Question: updateQuestion(updater.Consequences(target))}, func() error {
		return installUpdate(c, program, updater, target)
	})
}

// findRelease looks up the release tag, or the newest stable one without a tag. The target is Current where there is
// nothing to install.
func findRelease(ctx context.Context, tag string) (*selfupdate.Client, selfupdate.Target, error) {
	updater, err := newUpdateClient()
	if err != nil {
		return nil, selfupdate.Target{}, err
	}
	if tag == "" {
		latest, err := updater.Check(ctx)
		if err != nil || !latest.UpdateAvailable {
			return updater, selfupdate.Target{Entry: selfupdate.Entry{Version: version, Current: true}}, err
		}
		tag = latest.Latest
	}
	target, err := updater.Target(ctx, tag)
	return updater, target, err
}

// updateQuestion words the question from what installing does on this platform now.
func updateQuestion(q selfupdate.Consequences) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Update qfiles from %s to %s.", version, q.Version)
	if q.Older {
		b.WriteString(" This is an older release than the one running.")
	}
	if q.Prerelease {
		b.WriteString(" This is a pre-release.")
	}
	if q.OtherProcesses > 0 {
		fmt.Fprintf(&b, " %d other qfiles processes keep running the old version until they restart.", q.OtherProcesses)
	}
	return b.String()
}

func installUpdate(c *cobra.Command, program *cobracli.Program, updater *selfupdate.Client, target selfupdate.Target) error {
	ctx, stderr := c.Context(), c.ErrOrStderr()
	prepared, err := updater.Prepare(ctx, target)
	if err != nil {
		return updateFailure(err)
	}
	updater.TransitionStderr = stderr
	unfinished, err := installRelease(ctx, updater, prepared)
	if err != nil {
		return updateFailure(err)
	}
	if unfinished != nil {
		_, _ = fmt.Fprintf(stderr, "warning: the transitions of the new release did not all run: %v\n"+
			"Run 'qfiles update %s' to retry.\n", unfinished, migrateCommand)
	}
	return emitUpdate(c, program, updateReport{installed: version, target: target.Version, available: true})
}

// installRelease puts a verified release in place. unfinished is why its transitions did not all run although the
// program is installed; they can run again.
func installRelease(ctx context.Context, updater *selfupdate.Client, prepared *selfupdate.Prepared) (unfinished, err error) {
	result, err := updater.InstallPrepared(ctx, prepared)
	var te *selfupdate.TransitionError
	if errors.As(err, &te) && !te.Reverted && result.Updated {
		return te.Err, nil
	}
	return nil, err
}

// updateFailure is a failed update or release lookup; the message says whether the installation changed.
func updateFailure(err error) error {
	message := "update: " + err.Error()
	if errors.Is(err, selfupdate.ErrDevelopmentBuild) {
		message = "update: self-update is unavailable in a development build; install a tagged release first"
	}
	return &cli.Failure{Code: output.CodeRuntime, Message: message, Cause: err,
		NextStep: "Read the message: the installation is unchanged unless it says otherwise. Fix the cause, then run the command again."}
}

// updateReport is the outcome: installed and target version, whether a release differs and whether it was only
// checked.
type updateReport struct {
	installed, target    string
	available, checkOnly bool
}

func emitUpdate(c *cobra.Command, program *cobracli.Program, r updateReport) error {
	w := c.OutOrStdout()
	if program.Format() == output.FormatTable {
		switch {
		case !r.available:
			_, err := fmt.Fprintf(w, "qfiles %s is up to date\n", r.installed)
			return err
		case r.checkOnly:
			_, err := fmt.Fprintf(w, "qfiles %s can be updated to %s\n", r.installed, r.target)
			return err
		}
		_, err := fmt.Fprintf(w, "qfiles updated from %s to %s\n", r.installed, r.target)
		return err
	}
	return output.Encode(w, program.Format(), output.Object{Fields: []output.Field{
		{Name: "installed", Value: r.installed},
		{Name: "version", Value: r.target},
		{Name: "update_available", Value: r.available && r.checkOnly},
		{Name: "updated", Value: r.available && !r.checkOnly},
	}})
}
