package vault

import (
	"time"

	"golang.org/x/sys/windows"
)

// now is the time of a change. time.Now ticks only every 0.5 to 15 ms on Windows, so two changes could get the same
// time and lose their order.
func now() time.Time {
	var t windows.Filetime
	windows.GetSystemTimePreciseAsFileTime(&t)
	return time.Unix(0, t.Nanoseconds()).UTC()
}
