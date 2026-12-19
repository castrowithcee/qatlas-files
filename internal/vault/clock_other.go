//go:build !windows

package vault

import "time"

// now is the time of a change.
func now() time.Time { return time.Now().UTC() }
