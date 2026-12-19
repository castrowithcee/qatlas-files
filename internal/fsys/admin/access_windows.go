package admin

import (
	"fmt"
	"runtime"

	"golang.org/x/sys/windows"
)

const (
	// allAccess is PROCESS_ALL_ACCESS.
	allAccess = 0x1fffff
	// askerAccess also lets the user end qfiles.
	askerAccess = whoAccess | windows.PROCESS_TERMINATE
	// whoAccess lets others see who a process is and wait for its end.
	whoAccess = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.SYNCHRONIZE
)

func ownUser() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid.Copy()
}

// Guard keeps other programs of this user out of this process from now on where it may ask for more rights later. Who gets a
// handle of it before keeps that, so it comes as early as possible. Open does not go on without it.
func Guard() {
	if Available() == nil {
		_ = restrict(askerAccess)
	}
}

// restrict leaves the programs of this user that have no more rights no more than access to this process. Administrators
// and the system keep all: the process with more rights takes the secret from here, and the service behind the window of
// Windows works with the process that asks.
func restrict(access uint32) error {
	user, err := ownUser()
	if err != nil {
		return err
	}
	// Without the entry for the owner, the user could change this list again.
	sd, err := windows.SecurityDescriptorFromString(fmt.Sprintf("D:P(A;;%#x;;;%s)(A;;%#x;;;OW)(A;;%#x;;;SY)(A;;%#x;;;BA)",
		access, user, access, allAccess, allAccess))
	if err != nil {
		return err
	}
	list, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(windows.CurrentProcess(), windows.SE_KERNEL_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil)
}

// showUser lets the programs of this user read who this process runs as. Whether they can without it depends on how the
// process was started, and the one that asks trusts only what it can read.
func showUser() error {
	user, err := ownUser()
	if err != nil {
		return err
	}
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.READ_CONTROL|windows.WRITE_DAC, &token); err != nil {
		return err
	}
	defer func() { _ = token.Close() }()
	sd, err := windows.GetSecurityInfo(windows.Handle(token), windows.SE_KERNEL_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	old, _, err := sd.DACL()
	if err != nil || old == nil {
		return err // Without a list everybody can read it.
	}
	list, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{{
		AccessPermissions: windows.TOKEN_QUERY, AccessMode: windows.GRANT_ACCESS,
		Trustee: windows.TRUSTEE{TrusteeForm: windows.TRUSTEE_IS_SID, TrusteeType: windows.TRUSTEE_IS_USER, TrusteeValue: windows.TrusteeValueFromSID(user)},
	}}, old)
	runtime.KeepAlive(user) // The entry holds it as a number.
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(windows.Handle(token), windows.SE_KERNEL_OBJECT, windows.DACL_SECURITY_INFORMATION, nil, nil, list, nil)
}
