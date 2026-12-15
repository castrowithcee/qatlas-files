package fileops

import "strings"

// Problem says why a name cannot be used.
type Problem uint8

// The problems of a name.
const (
	OK Problem = iota
	Empty
	// Reserved is "." or "..".
	Reserved
	// Character is a slash in a name, a slash too many in a path or a zero byte.
	Character
	TooLong
)

// maxName is the limit of the usual file systems in bytes.
const maxName = 255

// CheckName says what is wrong with name as the name of one entry.
func CheckName(name string) Problem {
	switch {
	case name == "":
		return Empty
	case name == "." || name == "..":
		return Reserved
	case strings.ContainsAny(name, "/\x00"):
		return Character
	case len(name) > maxName:
		return TooLong
	}
	return OK
}

// CheckPath says what is wrong with name as a path below a folder, such as "a/b/c.txt".
func CheckPath(name string) Problem {
	if name == "" {
		return Empty
	}
	for _, one := range strings.Split(name, "/") {
		switch problem := CheckName(one); problem {
		case OK:
		case Empty:
			return Character
		default:
			return problem
		}
	}
	return OK
}

// Stem is the length in bytes of the part of a file name before its ending. The dot of ".profile" begins a name and
// no ending, and ".tar.gz" is one ending.
func Stem(name string) int {
	dot := strings.LastIndexByte(name, '.')
	if dot <= 0 {
		return len(name)
	}
	if rest, ok := strings.CutSuffix(name[:dot], ".tar"); ok && rest != "" {
		return len(rest)
	}
	return dot
}
