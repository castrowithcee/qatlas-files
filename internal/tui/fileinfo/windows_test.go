package fileinfo_test

import (
	"errors"
	"testing"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"

	"github.com/castrowithcee/qatlas-files/internal/fileops"
	"github.com/castrowithcee/qatlas-files/internal/fsys"
	"github.com/castrowithcee/qatlas-files/internal/fsys/winacl"
	"github.com/castrowithcee/qatlas-files/internal/tui/fileinfo"
)

func translator(t *testing.T, lang i18n.Lang) kit.Translator {
	text, err := kit.NewTranslator(lang, fileinfo.Texts(), nil)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestRightsCellIsCalmWithoutRights(t *testing.T) {
	text, info := translator(t, i18n.English), fsys.Info{Attributes: fsys.ReadOnly | fsys.SystemEntry}
	for _, c := range []struct {
		d    *fileops.Described
		want string
	}{{nil, "R-S"}, {&fileops.Described{Err: errors.New("denied")}, "R-S ?"}, {&fileops.Described{Access: 0x1f01ff}, "R-S full"}, {&fileops.Described{}, "R-S none"}} {
		if got := fileinfo.RightsCell(text, info, c.d); got != c.want {
			t.Errorf("RightsCell = %q, want %q", got, c.want)
		}
	}
}

func TestEntryTextTellsLevelAndOrigin(t *testing.T) {
	names := map[string]string{"S-1": `PC\me`}
	e := winacl.Entry{SID: "S-1", Mask: winacl.Modify.Mask(false), Inherited: true}
	if got, want := fileinfo.EntryText(translator(t, i18n.English), names, e), `allow PC\me: modify, inherited`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	e.Deny, e.Inherited, e.SID = true, false, "S-9"
	if got, want := fileinfo.EntryText(translator(t, i18n.German), names, e), `verweigern S-9: Ändern, eigen`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
