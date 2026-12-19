package winacl

import (
	"slices"
	"testing"

	"github.com/castrowithcee/qatlas-files/internal/fsys"
)

// bare is a list that does not tell what comes from the folder.
func bare(t *testing.T, aces ...ace) fsys.Security {
	s := state(t, false, aces...)
	s.AutoInherited = false
	return s
}

func TestMark(t *testing.T) {
	above := state(t, true, line(t, "deny", 3, 2, users), line(t, "allow", 3, 0x10000000, admins), line(t, "allow", 0xb, maskFull, creatorOwner), line(t, "allow", 2, 1, system))
	deny, full, mine := line(t, "deny", 0, 2, users), line(t, "allow", 0, maskFull, admins), line(t, "allow", 0, maskFull, me)
	own := line(t, "allow", 0, maskRead, known)
	for name, c := range map[string]struct {
		aces []ace
		want string
		shut bool
	}{
		"all":               {[]ace{deny, full, mine}, "1:10:2:" + users + " 0:10:1f01ff:" + admins + " 0:10:1f01ff:" + me, false},
		"twice":             {[]ace{full, full}, "0:10:1f01ff:" + admins + " 0:10:1f01ff:" + admins, false},
		"with one more":     {[]ace{full, own, mine}, "0:0:1200a9:" + known + " 0:10:1f01ff:" + admins + " 0:10:1f01ff:" + me, false},
		"almost":            {[]ace{full, line(t, "allow", 0, maskRead, admins)}, "0:0:1200a9:" + admins + " 0:10:1f01ff:" + admins, false},
		"none":              {[]ace{own}, "0:0:1200a9:" + known, true},
		"empty":             {nil, "", true},
		"a denial in front": {[]ace{deny, own, full}, "1:0:2:" + users + " 0:0:1200a9:" + known + " 0:0:1f01ff:" + admins, true},
	} {
		s := bare(t, c.aces...)
		got := Mark(s, above)
		if text(t, got) != c.want || got.Protected != c.shut {
			t.Errorf("%s: protected %v with\n%s, want\n%s", name, got.Protected, text(t, got), c.want)
		}
		// To see it does not write it, and a change writes what is seen.
		if same := Unseen(s, got, got); !slices.Equal(same.ACL, s.ACL) || same.Protected || same.AutoInherited {
			t.Errorf("%s: written without a change: %+v", name, same)
		}
		changed, err := Change{Add: []Entry{{SID: known, Mask: 1}}}.Of(got, nil)
		if err != nil || !Same(Unseen(s, got, changed), changed) {
			t.Errorf("%s: the change is lost: %v", name, err)
		}
	}
	marked := state(t, false, full)
	open := fsys.Security{Open: true}
	shut := bare(t, full)
	shut.Protected = true
	for _, s := range []fsys.Security{marked, open, shut, bare(t, line(t, "allow", 0x10, 1, system), full), {ACL: []byte{1}}} {
		if got := Mark(s, above); Unmarked(s) || !slices.Equal(got.ACL, s.ACL) || got.Protected != s.Protected {
			t.Errorf("%+v became %+v", s, got)
		}
	}
}

// TestRepeatedEntries has what NTFS leaves out, and a denial that stays.
func TestRepeatedEntries(t *testing.T) {
	a, b, deny := line(t, "allow", 0x10, 1, me), line(t, "allow", 0, 1, me), line(t, "deny", 0x10, 2, users)
	s := state(t, false, b, a, deny, a, deny, condition(t, 0), condition(t, 0))
	once := must[fsys.Security](t)(Stored(s))
	if want := state(t, false, b, a, deny, deny, condition(t, 0)); !slices.Equal(once.ACL, want.ACL) {
		t.Errorf("got %s", text(t, once))
	}
	if !Same(s, once) || Same(s, state(t, false, b, a, deny, condition(t, 0))) || Same(s, state(t, false, a, b, deny, deny, condition(t, 0))) {
		t.Error("the comparison is wrong")
	}
	// Two entries of a folder may come to the same for a file.
	above := state(t, true, line(t, "allow", 3, maskFull, me), line(t, "allow", 0xb, 0x10000000, creatorOwner))
	file := must[fsys.Security](t)(TakeOver(state(t, false), above))
	if want := "0:10:1f01ff:" + me; text(t, file) != want {
		t.Errorf("got %s, want %s", text(t, file), want)
	}
	whole := state(t, false, line(t, "allow", 0x10, maskFull, me), line(t, "allow", 0x10, maskFull, me))
	if got := must[fsys.Security](t)(TakeOver(whole, above)); !slices.Equal(got.ACL, whole.ACL) {
		t.Errorf("written without a need: %s", text(t, got))
	}
}
