package release

import (
	"strconv"
	"strings"
)

// Compare orders two release versions such as v0.1.0 and v0.1.0-rc.2 by semantic versioning: a pre-release is older
// than its release. It returns -1, 0 or 1. A part that is no number or no version sorts as the lowest.
func Compare(a, b string) int {
	coreA, preA, _ := strings.Cut(strings.TrimPrefix(a, "v"), "-")
	coreB, preB, _ := strings.Cut(strings.TrimPrefix(b, "v"), "-")
	if c := compareIdentifiers(coreA, coreB); c != 0 {
		return c
	}
	switch {
	case preA == preB:
		return 0
	case preA == "":
		return 1
	case preB == "":
		return -1
	}
	return compareIdentifiers(preA, preB)
}

// compareIdentifiers compares dot-separated identifiers: numbers by value and below text, a shorter list below a
// longer one that begins the same.
func compareIdentifiers(a, b string) int {
	partsA, partsB := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(partsA) && i < len(partsB); i++ {
		if c := compareIdentifier(partsA[i], partsB[i]); c != 0 {
			return c
		}
	}
	return cmpInt(len(partsA), len(partsB))
}

func compareIdentifier(a, b string) int {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return cmpInt(na, nb)
	case errA == nil:
		return -1
	case errB == nil:
		return 1
	}
	return strings.Compare(a, b)
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
