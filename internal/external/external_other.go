//go:build !windows

package external

import (
	"errors"

	"github.com/castrowithcee/qatlas-kit/exteditor"
)

// SystemDefault says whether qfiles offers the default program of the system.
const SystemDefault = false

// Resolve finds the program of command, else of VISUAL or EDITOR as getenv tells them, else an editor that is there.
func Resolve(command string, getenv func(string) string) (exteditor.Editor, error) {
	return exteditor.Resolve(command, getenv)
}

// InTerminal reports whether the external editor e needs the terminal of qfiles.
func InTerminal(exteditor.Editor) bool { return true }

func runs(string) bool { return false }

func launch(string) error { return errors.ErrUnsupported }

func private(string) error { return nil }

func checkName(string) error { return nil }

// workDir is where a program starts: beside the copy, so that what it writes there goes away with it.
func workDir(room string) string { return room }
