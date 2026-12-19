// Package first takes the environment away from the process with more rights before another package can use it.
//
// The user, and with it every program of the user, decides what the environment of a process holds that Windows starts
// with more rights. Some libraries read it as soon as the program starts, and one of them then looks for a program in the
// folders it names. Go starts packages whose imports are ready in the order of their paths. This one imports next to
// nothing, so it is ready before any package that has a library below it.
package first

import (
	"os"
	"runtime"
)

// Mark is the first argument of the process with more rights. No help names it, since a person has no use for it.
const Mark = "--files-for-qfiles"

// Marked reports whether the arguments are those of that process, which only Windows has.
func Marked(args []string) bool { return runtime.GOOS == "windows" && len(args) > 0 && args[0] == Mark }

func init() {
	if len(os.Args) > 0 && Marked(os.Args[1:]) {
		os.Clearenv()
	}
}
