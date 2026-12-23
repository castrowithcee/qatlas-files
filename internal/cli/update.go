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

	"github.com/castrowithcee/qatlas-files/internal/formats"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
	"github.com/castrowithcee/qatlas-files/internal/hostinstall"
	"github.com/castrowithcee/qatlas-files/internal/release"
)

const migrateCommand = release.MigrateCommand

// selfUpdateHost is everything the self-update takes from the machine. Production code never changes it; tests
// replace it so that no real release server, key or installed file is involved.
var selfUpdateHost = struct {
	api        func() string
	keys       func() []ssh.PublicKey
	executable func() (string, error)
}{release.API, release.TrustedKeys, os.Executable}

func newUpdateClient() (*selfupdate.Client, error) {
	exe, err := programPath()
	if err != nil {
		return nil, err
	}
	return &selfupdate.Client{
		RepositoryAPI:  strings.TrimRight(selfUpdateHost.api(), "/"),
		CurrentVersion: version,
		MinimumVersion: release.MinimumVersion,
		ArchiveName:    release.ArchiveName,
		UserAgent:      release.Program + "/" + version,
		Namespace:      release.Namespace,
		SignatureAsset: release.SignatureAsset,
		TrustedKeys:    selfUpdateHost.keys(),
		ProgramName:    release.Program,
		Companions:     manpageCompanions(exe),
		Executable:     exe,
		// The kit runs this step in the new program after every install, with the previous version appended.
		TransitionArgs:   []string{"update", migrateCommand},
		ValidateRollback: validateRollback,
	}, nil
}

// programPath is the running program itself, also where a link such as a short name has started it.
func programPath() (string, error) {
	exe, err := selfUpdateHost.executable()
	if err != nil {
		return "", fmt.Errorf("cannot find the running program: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// linkShortNames makes qsn and qsnip beside a released program and returns those that something else has.
func linkShortNames(ctx context.Context) []string {
	exe, err := programPath()
	// A build from source gets none.
	if err != nil || version == "dev" {
		return nil
	}
	taken := hostinstall.LinkShortNames(ctx, local.New(), fsys.ParsePath(exe))
	for i, name := range taken {
		taken[i] = fsys.Native("", name)
	}
	return taken
}

// cleanUp removes the programs that an earlier update or installation moved aside, because Windows keeps a program
// while it runs. One that still runs stays until the next time.
func cleanUp() {
	if exe, err := programPath(); err == nil && version != "dev" {
		_ = selfupdate.CleanupLeftovers(exe)
	}
}

// manpageCompanions is the manpage of the release, installed beside the program where the installer put it:
// <prefix>/bin/qfiles and <prefix>/share/man/man1. A program outside a bin folder has no known manpage place, and
// Windows has no manpages.
func manpageCompanions(exe string) []selfupdate.Companion {
	bin := filepath.Dir(exe)
	if filepath.Base(bin) != "bin" || runtime.GOOS == "windows" {
		return nil
	}
	man := filepath.Join(filepath.Dir(bin), "share", "man", "man1", filepath.Base(release.ManEntry))
	return []selfupdate.Companion{{Entry: release.ManEntry, Path: man}}
}

// noUpdateCheck names the variable that, when not empty, keeps the interface from asking for a newer release.
const noUpdateCheck = "QFILES_NO_UPDATE_CHECK"

// NewerRelease returns the function that names the newest release of the update channel when it is newer than this
// program, and "" otherwise. It is nil in a development build and when the person switched the check off.
func NewerRelease() func(context.Context) (string, error) {
	updater, err := newUpdateClient()
	if err != nil || version == "dev" || os.Getenv(noUpdateCheck) != "" {
		return nil
	}
	return func(ctx context.Context) (string, error) {
		updater.Channel = updateChannel()
		latest, err := updater.Check(ctx)
		if err != nil || !latest.UpdateAvailable || latest.Latest == skippedRelease() {
			return "", err
		}
		return latest.Latest, nil
	}
}

const updateLong = "update installs the newest release of the update channel, or the release named with --version, which may be\n" +
	"a release candidate or an older release. The channel is chosen in the settings for this device: stable, the\n" +
	"default, takes stable releases only, and release candidates, which may contain errors, takes both, the newest\n" +
	"first. Going back to stable never installs an older release: the installed one stays until a newer stable\n" +
	"release is out. --version and 'change version' work the same in both channels.\n" +
	"update verifies the signature over the checksums of the release against the key built into qfiles, then the\n" +
	"checksum of the archive, before it changes anything; any failure leaves the installation unchanged. Then it\n" +
	"replaces the program and its manpage, and the newly installed program runs the transitions of its release for\n" +
	"the stored state, each once. If one fails, it is taken back and the previous program is put back. With --check\n" +
	"it only reports the installed version and the release it would install.\n" +
	"On Windows there is no manpage, and what was running stays beside the program under a name with .old in it until\n" +
	"the next start of the interface or of update.\n" +
	"Before it installs an older release, it looks at the data stored on this device. What that release cannot read\n" +
	"stays on the disk, and the question names it: the release runs without it. Where the change would lose data, it is\n" +
	"refused and nothing changes.\n" +
	"After a change to an older release, qfiles does not offer the release it left again, neither at the start nor with\n" +
	"update, only a newer one. update says that the release is skipped; --version still installs it. A release of\n" +
	"qfiles from before this does not know that and may offer it.\n" +
	"The interface looks for a newer release of the channel when it starts and says so; a non-empty " + noUpdateCheck + "\n" +
	"switches that off. There U looks for the newest release of the channel at any time and installs it in the same\n" +
	"way after a question. The command 'change version' lists the releases to choose from, the ten newest stable ones, newer\n" +
	"release candidates and the installed one, and installs the chosen one in the same way, also an older one.\n" +
	"A development build cannot update; install a release first."

func newUpdateCommand(program *cobracli.Program) *cobra.Command {
	var tag string
	var check bool
	var gate *cobracli.Gate
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update qfiles to the newest release of its channel or to the one named with --version",
		Long:  updateLong,
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return runUpdate(c, program, gate, tag, check)
		},
	}
	cmd.Flags().StringVar(&tag, "version", "", "Release to install, such as v1.2.3 or v1.2.3-rc.1; default: the newest release of the update channel")
	cmd.Flags().BoolVar(&check, "check", false, "Report what would be installed, change nothing")
	gate = program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.AddCommand(newMigrateCommand(program), newLinksCommand())
	return cmd
}

func runUpdate(c *cobra.Command, program *cobracli.Program, gate *cobracli.Gate, tag string, check bool) error {
	cleanUp()
	updater, target, skipped, err := findRelease(c.Context(), tag)
	if err != nil {
		var te *selfupdate.TargetError
		if errors.As(err, &te) {
			return &cli.Failure{Code: output.CodeUsage, Usage: true, Message: err.Error(),
				NextStep: "Run 'qfiles update --check' to see the release that update would install."}
		}
		return updateFailure(err)
	}
	if target.Current {
		return emitUpdate(c, program, updateReport{installed: version, target: version, checkOnly: check, skipped: skipped})
	}
	report, err := planChange(target)
	if err == nil {
		err = lossError(target.Version, report.Lost)
	}
	if err != nil {
		return updateFailure(err)
	}
	if check {
		return emitUpdate(c, program, updateReport{installed: version, target: target.Version, available: true, checkOnly: true})
	}
	return gate.Run(cobracli.Request{Question: updateQuestion(updater.Consequences(target), report.Stays)}, func() error {
		return installUpdate(c, program, updater, target)
	})
}

// findRelease looks up the release tag, or the newest one of the update channel without a tag. The target is Current
// where there is nothing to install. skipped is the newest release where qfiles does not offer it, because it was left
// for an older one; naming it with a tag installs it all the same.
func findRelease(ctx context.Context, tag string) (updater *selfupdate.Client, target selfupdate.Target, skipped string, err error) {
	updater, err = newUpdateClient()
	if err != nil {
		return nil, selfupdate.Target{}, "", err
	}
	if tag == "" {
		updater.Channel = updateChannel()
		latest, err := updater.Check(ctx)
		current := selfupdate.Target{Entry: selfupdate.Entry{Version: version, Current: true}}
		if err != nil || !latest.UpdateAvailable {
			return updater, current, "", err
		}
		if latest.Latest == skippedRelease() {
			return updater, current, latest.Latest, nil
		}
		tag = latest.Latest
	}
	target, err = updater.Target(ctx, tag)
	return updater, target, "", err
}

// updateQuestion words the question from what installing does on this platform now. unreadable is the data that the
// release cannot read and leaves where it is.
func updateQuestion(q selfupdate.Consequences, unreadable []formats.Finding) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Update qfiles from %s to %s.", version, q.Version)
	if q.Older {
		b.WriteString(" This is an older release than the one running.")
	}
	if q.Prerelease {
		b.WriteString(" This is a release candidate.")
	}
	if len(unreadable) > 0 {
		fmt.Fprintf(&b, " %s cannot read %s. That data stays on the disk and the release runs without it.", q.Version, holds(unreadable))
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
	if err := rememberLeft(version, prepared.Version()); err != nil {
		_, _ = fmt.Fprintf(stderr, "warning: %v\n", err)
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
	// skipped is the newest release, which qfiles does not offer because it was left for an older one.
	skipped string
}

// named is version as the person reads it, with a release candidate called so.
func named(version string) string {
	if release.Candidate(version) {
		return version + " (release candidate)"
	}
	return version
}

func emitUpdate(c *cobra.Command, program *cobracli.Program, r updateReport) error {
	w := c.OutOrStdout()
	if program.Format() == output.FormatTable {
		target, skipped := named(r.target), named(r.skipped)
		switch {
		case !r.available && r.skipped != "":
			_, err := fmt.Fprintf(w, "qfiles %s is up to date; %s is skipped because you left it for an older release.\n"+
				"Install it with 'qfiles update --version %s'.\n", r.installed, skipped, r.skipped)
			return err
		case !r.available:
			_, err := fmt.Fprintf(w, "qfiles %s is up to date\n", r.installed)
			return err
		case r.checkOnly:
			_, err := fmt.Fprintf(w, "qfiles %s can be updated to %s\n", r.installed, target)
			return err
		}
		_, err := fmt.Fprintf(w, "qfiles updated from %s to %s\n", r.installed, target)
		return err
	}
	fields := []output.Field{
		{Name: "installed", Value: r.installed},
		{Name: "version", Value: r.target},
		{Name: "update_available", Value: r.available && r.checkOnly},
		{Name: "updated", Value: r.available && !r.checkOnly},
	}
	if r.skipped != "" {
		fields = append(fields, output.Field{Name: "skipped", Value: r.skipped})
	}
	// It speaks of the release the report is about: the one that can be or was installed, else the skipped one.
	if r.available && release.Candidate(r.target) || release.Candidate(r.skipped) {
		fields = append(fields, output.Field{Name: "release_candidate", Value: true})
	}
	return output.Encode(w, program.Format(), output.Object{Fields: fields})
}
