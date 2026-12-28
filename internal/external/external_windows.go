package external

import (
	"debug/pe"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/castrowithcee/qatlas-kit/exteditor"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/local"
)

// SystemDefault says whether qfiles offers the default program of the system.
const SystemDefault = true

// Resolve finds the program of command, else of VISUAL or EDITOR as getenv tells them, else Notepad. A path with spaces
// stands in double quotes.
func Resolve(command string, getenv func(string) string) (exteditor.Editor, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	for _, value := range []string{command, getenv("VISUAL"), getenv("EDITOR")} {
		if value = strings.TrimSpace(value); value != "" {
			return named(value)
		}
	}
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return exteditor.Editor{}, err
	}
	return exteditor.Editor{Path: filepath.Join(dir, "notepad.exe")}, nil
}

func named(command string) (exteditor.Editor, error) {
	name, args, _ := strings.Cut(command, " ")
	if rest, quoted := strings.CutPrefix(command, `"`); quoted {
		name, args, _ = strings.Cut(rest, `"`)
	}
	at, err := local.LookPath(name)
	if err != nil {
		// Only to say why: this one also finds scripts.
		found, _ := exec.LookPath(name)
		for _, file := range []string{name, found} {
			if ending := strings.ToLower(filepath.Ext(strings.TrimRight(file, " ."))); ending == ".cmd" || ending == ".bat" {
				return exteditor.Editor{}, fmt.Errorf("%w: %s", ErrScript, name)
			}
		}
		return exteditor.Editor{}, fmt.Errorf("%w: %s: %w", exteditor.ErrNoEditor, name, err)
	}
	return exteditor.Editor{Path: at, Args: strings.FieldsFunc(args, func(r rune) bool { return r == ' ' })}, nil
}

// InTerminal reports whether the external editor e is a program of the console and not one with its own window.
func InTerminal(e exteditor.Editor) bool {
	f, err := pe.Open(e.Path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	var subsystem uint16
	switch header := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		subsystem = header.Subsystem
	case *pe.OptionalHeader64:
		subsystem = header.Subsystem
	}
	return subsystem == pe.IMAGE_SUBSYSTEM_WINDOWS_CUI
}

// executed are kinds of files that opening runs or installs, whatever the list of Windows says.
var executed = []string{".appinstaller", ".application", ".appref-ms", ".appx", ".appxbundle", ".bat", ".chm", ".cmd", ".com",
	".cpl", ".exe", ".hta", ".inf", ".jar", ".js", ".jse", ".lnk", ".msc", ".msi", ".msix", ".msixbundle", ".msp", ".pif",
	".ps1", ".psm1", ".py", ".pyw", ".reg", ".scr", ".settingcontent-ms", ".url", ".vbe", ".vbs", ".wsf", ".wsh"}

var assocIsDangerous = windows.NewLazySystemDLL("shlwapi.dll").NewProc("AssocIsDangerous")

// runs reports whether opening the file at path may run it.
func runs(path string) bool {
	// Windows drops dots and spaces at the end of a name.
	ending := strings.ToLower(filepath.Ext(strings.TrimRight(path, " .")))
	if ending == "" {
		return false
	}
	if slices.Contains(executed, ending) || slices.Contains(filepath.SplitList(strings.ToLower(os.Getenv("PATHEXT"))), ending) {
		return true
	}
	name, err := windows.UTF16PtrFromString(ending)
	if err != nil || assocIsDangerous.Find() != nil {
		return true
	}
	dangerous, _, _ := assocIsDangerous.Call(uintptr(unsafe.Pointer(name)))
	return dangerous != 0
}

// launch opens the file at path as a double click does. The path is a value of its own and no part of a command line.
func launch(path string) error {
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// Not the folder of the copy, which the program would hold as long as it runs.
	dir, err := windows.UTF16PtrFromString(workDir(""))
	if err != nil {
		return err
	}
	// Some extensions of the shell need COM.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err = windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE)
	// The error 1 is S_FALSE: COM was there already.
	if err == nil || errors.Is(err, syscall.Errno(1)) {
		defer windows.CoUninitialize()
	}
	return windows.ShellExecute(0, nil, file, nil, dir, windows.SW_SHOWNORMAL)
}

// private lets only the user and Windows itself into dir and what is made there, also where the temporary folder has
// been moved out of the profile.
func private(dir string) error {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;" + user.User.Sid.String() + ")(A;OICI;FA;;;SY)")
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

// checkName refuses a name that Windows would take for another file or a stream.
func checkName(name string) error { return fsys.WindowsName(path.Base(name)) }

// workDir is the folder of the system: a program that stays would keep the folder of the copy from going away, and would
// look for its libraries there.
func workDir(string) string {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return ""
	}
	return dir
}
