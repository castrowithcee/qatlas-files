package tui

import (
	"cmp"
	"slices"

	kit "github.com/castrowithcee/qatlas-kit/tui"
	"github.com/castrowithcee/qatlas-kit/tui/icons"
	"github.com/castrowithcee/qatlas-kit/uiprefs"
)

// ownSymbols are for the icons the kit has no symbol for, so that every kind of tab shows one in any font.
var ownSymbols = map[kit.IconName]string{
	icons.FileAlert: "↺", icons.Stack: "◆", icons.FileDiff: "±", icons.Clock: "↺", icons.FileText: "≡", icons.Server: "⇄",
	icons.Terminal: "›", icons.Vault: "■", icons.ZoomIn: "◉", icons.Trash: "♲",
}

// filesIcon is that of the area with the tabs.
const filesIcon = icons.Folder

// loadIcons takes the icons in use. All of them would cost noticeable time at every start.
func (s *Shell) loadIcons() error {
	used := []kit.IconName{filesIcon}
	for _, k := range s.kinds {
		used = append(used, k.Icon)
	}
	for _, icon := range icons.General() {
		if slices.Contains(used, icon.Name) {
			icon.Symbol = cmp.Or(ownSymbols[icon.Name], icon.Symbol)
			s.iconList = append(s.iconList, icon)
		}
	}
	set, err := kit.NewIcons(kit.IconsSpec{Icons: s.iconList, Environ: append([]string{}, s.term.Environ...)})
	if err != nil {
		return err
	}
	s.icons = set
	if s.pics.area, err = set.NewImageView(); err != nil {
		return err
	}
	return set.Check(used...)
}

// glyph is the icon name as one character, or "". The tab line of the kit takes no names and no pictures.
func (s *Shell) glyph(name kit.IconName) string {
	i := slices.IndexFunc(s.iconList, func(icon kit.Icon) bool { return icon.Name == name })
	if i < 0 || s.prefs.Icons == uiprefs.IconsNone {
		return ""
	}
	if icon := s.iconList[i]; s.prefs.Icons == uiprefs.IconsNerdFont && icon.NerdFont != "" {
		return icon.NerdFont
	}
	return s.iconList[i].Symbol
}
