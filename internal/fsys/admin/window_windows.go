package admin

import (
	"errors"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	getConsoleWindow         = kernel32.NewProc("GetConsoleWindow")
	freeConsole              = kernel32.NewProc("FreeConsole")
	getProcessWindowStation  = user32.NewProc("GetProcessWindowStation")
	getUserObjectInformation = user32.NewProc("GetUserObjectInformationW")
	shellExecuteEx           = shell32.NewProc("ShellExecuteExW")
)

// Available returns nil where Open can show the window of Windows, and otherwise ErrElevated, ErrNotAdmin or ErrNoWindow.
func Available() error {
	token := windows.GetCurrentProcessToken()
	switch {
	case token.IsElevated():
		return ErrElevated
	case !heldBack(token):
		return ErrNotAdmin
	case !hasDesktop():
		return ErrNoWindow
	}
	return nil
}

// limited is TokenElevationTypeLimited: Windows keeps another token with more rights for the same user.
const limited = 3

// heldBack reports whether the user is an administrator from whom Windows keeps these rights until the person agrees.
func heldBack(token windows.Token) bool {
	var kind, size uint32
	if err := windows.GetTokenInformation(token, windows.TokenElevationType, (*byte)(unsafe.Pointer(&kind)), uint32(unsafe.Sizeof(kind)), &size); err != nil || kind != limited {
		return false
	}
	// Some other groups have rights that are held back as well.
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		return false
	}
	defer runtime.KeepAlive(groups)
	for _, g := range groups.AllGroups() {
		if g.Sid.Equals(admins) {
			return true
		}
	}
	return false
}

// hasDesktop reports whether a person can see what this process shows. Services have none, and neither have the programs
// that the SSH service starts. ShellExecuteEx would wait there for an answer that cannot come.
func hasDesktop() bool {
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil || session == 0 {
		return false
	}
	const (
		uoiFlags = 1 // UOI_FLAGS
		visible  = 1 // WSF_VISIBLE
	)
	var flags struct {
		inherit, reserved int32
		flags             uint32
	}
	station, _, _ := getProcessWindowStation.Call()
	ok, _, _ := getUserObjectInformation.Call(station, uoiFlags, uintptr(unsafe.Pointer(&flags)), unsafe.Sizeof(flags), 0)
	return ok != 0 && flags.flags&visible != 0
}

// launcher starts program with the rights of an administrator and returns its process, which the caller closes.
type launcher func(program string, args []string) (windows.Handle, error)

// shellExecuteInfo is SHELLEXECUTEINFOW.
type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	window     uintptr
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instance   uintptr
	idList     uintptr
	class      *uint16
	classKey   uintptr
	hotKey     uint32
	icon       uintptr
	process    windows.Handle
}

const (
	maskKeepProcess = 0x40  // SEE_MASK_NOCLOSEPROCESS
	maskNoAsync     = 0x100 // SEE_MASK_NOASYNC: the thread ends right after the call
	maskNoMessages  = 0x400 // SEE_MASK_FLAG_NO_UI: an error comes back instead of a message; the window is not one
)

// askWindows shows the window of Windows and waits for the answer. No argument may hold a space or a quote.
func askWindows(program string, args []string) (windows.Handle, error) {
	// The folder of the system is the one that nobody without more rights can put anything into.
	directory, err := windows.GetSystemDirectory()
	if err != nil {
		return 0, failed(err)
	}
	info := shellExecuteInfo{mask: maskKeepProcess | maskNoAsync | maskNoMessages, show: windows.SW_HIDE}
	info.size = uint32(unsafe.Sizeof(info))
	for _, text := range []struct {
		to   **uint16
		from string
	}{{&info.verb, "runas"}, {&info.file, program}, {&info.parameters, strings.Join(args, " ")}, {&info.directory, directory}} {
		if *text.to, err = windows.UTF16PtrFromString(text.from); err != nil {
			return 0, failed(err)
		}
	}
	// The window then belongs to the terminal and comes to the front with it.
	info.window, _, _ = getConsoleWindow.Call()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const alreadyThere = syscall.Errno(1) // S_FALSE
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err == nil || err == alreadyThere {
		defer windows.CoUninitialize()
	}
	ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0, windowError(err)
	}
	if info.process == 0 {
		return 0, failed(errors.New("Windows does not say which process it started"))
	}
	return info.process, nil
}

func windowError(err error) error {
	switch {
	case errors.Is(err, windows.ERROR_CANCELLED):
		return ErrDeclined
	case errors.Is(err, windows.ERROR_REQUIRES_INTERACTIVE_WINDOWSTATION):
		return ErrNoWindow
	case errors.Is(err, windows.ERROR_TIMEOUT):
		return ErrTimeout
	}
	return failed(err)
}
