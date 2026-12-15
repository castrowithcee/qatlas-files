package fsys

import (
	"fmt"
	"strings"
)

// Location is a place on a host.
type Location struct {
	// Host is a name ssh understands, with user and port where needed; empty means this device.
	Host string
	// Path may be relative: to the home directory on a host, to the working directory on this device.
	Path string
}

// Local reports whether the place is on this device.
func (l Location) Local() bool { return l.Host == "" }

// String writes the place so that ParseLocation returns it again: "host:path", "[user@host:port]:path", or the
// path alone on this device, with "./" in front where it would read as a host.
func (l Location) String() string {
	switch {
	case strings.Contains(l.Host, ":"):
		return "[" + l.Host + "]:" + l.Path
	case l.Host != "":
		return l.Host + ":" + l.Path
	}
	if host, _ := splitHost(l.Path); host != "" {
		return "./" + l.Path
	}
	return l.Path
}

// ParseLocation reads what String writes. As with scp, a colon before the first slash ends a host, so a local
// name with a colon needs "./" in front. Brackets around the host keep a port or an IPv6 address together.
func ParseLocation(s string) (Location, error) {
	host, path := splitHost(s)
	if host == "" && path == "" {
		return Location{}, fmt.Errorf("%w: empty location", ErrInvalid)
	}
	if strings.ContainsRune(path, 0) {
		return Location{}, fmt.Errorf("%w: %q", ErrInvalid, path)
	}
	if host != "" {
		if err := checkHost(host); err != nil {
			return Location{}, err
		}
	}
	return Location{Host: host, Path: path}, nil
}

// splitHost returns an empty host for a path of this device.
func splitHost(s string) (host, path string) {
	head, _, _ := strings.Cut(s, "/")
	if strings.HasPrefix(head, "[") {
		if i := strings.Index(head, "]:"); i > 1 {
			return s[1:i], s[i+2:]
		}
	}
	if i := strings.IndexByte(head, ':'); i > 0 {
		return s[:i], s[i+1:]
	}
	return "", s
}

// checkHost refuses what ssh could take for an option and what no host name holds.
func checkHost(host string) error {
	bad := strings.HasPrefix(host, "-") || strings.ContainsFunc(host, func(r rune) bool {
		return r <= ' ' || r == 0x7f || strings.ContainsRune("[]/", r)
	})
	if bad {
		return fmt.Errorf("%w: host %q (put ./ in front of a local name with a colon)", ErrInvalid, host)
	}
	return nil
}
