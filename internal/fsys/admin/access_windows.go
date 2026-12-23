package admin

import (
	"fmt"

	"golang.org/x/sys/windows"
)

const (
	// allAccess is PROCESS_ALL_ACCESS, and allToken TOKEN_ALL_ACCESS.
	allAccess = 0x1fffff
	allToken  = 0xf01ff
	// askerAccess also lets the user end qfiles.
	askerAccess = whoAccess | windows.PROCESS_TERMINATE
	// whoAccess lets others see who a process is and wait for its end.
	whoAccess = windows.PROCESS_QUERY_LIMITED_INFORMATION | windows.SYNCHRONIZE
)

func ownUser() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	return user.User.Sid.String(), nil
}

// Guard keeps other programs of this user out of this process from now on where it may ask for more rights later. Who gets a
// handle of it before keeps that, so it comes as early as possible. Open does not go on without it.
func Guard() {
	if Available() != nil {
		return
	}
	if user, err := ownUser(); err == nil {
		_ = restrict(user, askerAccess)
	}
}

// restrict leaves the programs of user, a SID, no more than access to this process, and those of everybody else nothing.
// Administrators and the system keep all: the process with more rights takes the secret from here, and the service behind the
// window of Windows works with the process that asks.
func restrict(user string, access uint32) error {
	return allow(windows.CurrentProcess(), user, access, access, allAccess)
}

// showToken lets the programs of user, a SID, read who this process runs as and which rights it has, and no more.
func showToken(user string) error {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.READ_CONTROL|windows.WRITE_DAC, &token); err != nil {
		return err
	}
	defer func() { _ = token.Close() }()
	return allow(windows.Handle(token), user, windows.TOKEN_QUERY, windows.READ_CONTROL, allToken)
}

// allow replaces the access list of object. Without the entry for the owner, that one could change the list again.
func allow(object windows.Handle, user string, access, owner, all uint32) error {
	sd, err := windows.SecurityDescriptorFromString(fmt.Sprintf("D:P(A;;%#x;;;%s)(A;;%#x;;;OW)(A;;%#x;;;SY)(A;;%#x;;;BA)", access, user, owner, all, all))
	if err != nil {
		return err
	}
	list, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetSecurityInfo(object, windows.SE_KERNEL_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, list, nil)
}
