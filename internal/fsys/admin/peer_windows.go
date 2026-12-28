package admin

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-kit/localipc"
)

var (
	errProgram = errors.New("it runs another program")
	errOther   = errors.New("it is another process")
	errUser    = errors.New("it runs as another user")
)

// sameProgram returns nil where process runs the program file of this one, which has to be the one this process started from.
func sameProgram(process windows.Handle) error {
	own, replaced, err := localipc.ProgramReplaced()
	if err == nil && replaced {
		err = localipc.ErrProgramReplaced
	}
	if err != nil {
		return err
	}
	name := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(name))
	if err := windows.QueryFullProcessImageName(process, 0, &name[0], &size); err != nil {
		return fmt.Errorf("%w: %w", errProgram, err)
	}
	path := windows.UTF16ToString(name[:size])
	mine, err := os.Stat(own)
	theirs, theirErr := os.Stat(path)
	if err := errors.Join(err, theirErr); err != nil {
		return fmt.Errorf("%w: %w", errProgram, err)
	}
	if !strings.EqualFold(filepath.Clean(own), filepath.Clean(path)) || !os.SameFile(mine, theirs) {
		return errProgram
	}
	return nil
}

// isAdmin returns nil where the group of the administrators gives the process of token its rights, instead of only taking some
// away, and otherwise ErrNotAdmin or what kept it from looking.
func isAdmin(token windows.Token) error {
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return err
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		return err
	}
	defer runtime.KeepAlive(groups)
	for _, g := range groups.AllGroups() {
		const both = windows.SE_GROUP_ENABLED | windows.SE_GROUP_USE_FOR_DENY_ONLY
		if g.Sid.Equals(admins) && g.Attributes&both == windows.SE_GROUP_ENABLED && token.IsElevated() {
			return nil
		}
	}
	return ErrNotAdmin
}

// checkServer looks at the process with more rights, which the window has started.
func checkServer(process windows.Handle) error {
	if err := sameProgram(process); err != nil {
		return err
	}
	var token windows.Token
	if err := windows.OpenProcessToken(process, windows.TOKEN_QUERY, &token); err != nil {
		return fmt.Errorf("its rights cannot be read: %w", err)
	}
	defer func() { _ = token.Close() }()
	return isAdmin(token)
}

// checkAsker looks at the process that made pipe. It has to be the one of the invitation, which the caller holds open as
// parent, and its user the one of the invitation. The token of another user is mostly closed, even to an administrator. The
// owner of the pipe says the same and can be read.
func (i invitation) checkAsker(pipe, parent windows.Handle) error {
	var pid uint32
	if err := windows.GetNamedPipeServerProcessId(pipe, &pid); err != nil {
		return err
	}
	if pid != i.pid {
		return errOther
	}
	about, err := windows.GetSecurityInfo(pipe, windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := about.Owner()
	if err != nil {
		return err
	}
	if owner == nil || owner.String() != i.user {
		return errUser
	}
	return sameProgram(parent)
}
