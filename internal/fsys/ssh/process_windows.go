package ssh

import (
	"errors"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ownLogins says that the ssh of this system cannot share a connection.
const ownLogins = true

// tie is a job that holds ssh with everything it starts. Windows ends them all once the last handle of the job closes,
// which happens with the end of qfiles whatever ends it.
type tie struct {
	mu  sync.Mutex
	job windows.Handle
}

// tied is the command for startTied.
func tied(program string, args []string) *exec.Cmd {
	cmd := exec.Command(program, args...)
	cmd.SysProcAttr = ownSession()
	// It belongs to the job before it can start anything.
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_SUSPENDED
	return cmd
}

func startTied(cmd *exec.Cmd) (*tie, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	t := &tie{job: job}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		t.release()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		t.release()
		return nil, err
	}
	if err := t.take(uint32(cmd.Process.Pid)); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.release()
		return nil, err
	}
	return t, nil
}

// startAtTerminal runs cmd at the terminal of qfiles and returns what comes after its end. It shares the console, so it
// gets the keys while qfiles reads none.
func startAtTerminal(cmd *exec.Cmd) (release func(), err error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_SUSPENDED}
	t, err := startTied(cmd)
	if err != nil {
		return nil, err
	}
	return t.release, nil
}

// take puts the waiting process into the job and lets it run.
func (t *tie) take(pid uint32) error {
	process, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	if err := windows.AssignProcessToJobObject(t.job, process); err != nil {
		return err
	}
	return resume(pid)
}

// resume starts the only thread of a process that waits. The call that starts a process does not hand it over.
func resume(pid uint32) error {
	all, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPTHREAD, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(all)
	entry := windows.ThreadEntry32{Size: uint32(unsafe.Sizeof(windows.ThreadEntry32{}))}
	for err = windows.Thread32First(all, &entry); err == nil; err = windows.Thread32Next(all, &entry) {
		if entry.OwnerProcessID != pid {
			continue
		}
		thread, err := windows.OpenThread(windows.THREAD_SUSPEND_RESUME, false, entry.ThreadID)
		if err != nil {
			return err
		}
		defer windows.CloseHandle(thread)
		_, err = windows.ResumeThread(thread)
		return err
	}
	return errors.Join(errors.New("the process has no thread"), err)
}

// quit and kill end ssh with everything it started. Windows has no way to ask a program without a window.
func (t *tie) quit() { t.kill() }

func (t *tie) kill() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.job != 0 {
		_ = windows.TerminateJobObject(t.job, 1)
	}
}

// release comes after the end of ssh and takes what it left behind.
func (t *tie) release() {
	t.mu.Lock()
	defer t.mu.Unlock()
	_ = windows.CloseHandle(t.job)
	t.job = 0
}

// ownSession keeps a program away from the terminal of qfiles. Its console has no window, and what it starts shares
// that one instead of opening its own.
func ownSession() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}
