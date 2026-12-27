package main

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/helppages"
	"github.com/castrowithcee/qatlas-kit/i18n"
	kittest "github.com/castrowithcee/qatlas-kit/tuitest"
)

// TestHelpCoversTheScreens checks the pages of the frame and of every area, as main connects them, against the one
// list of screens, in English and German. A screen without a page is no exception: write the page.
func TestHelpCoversTheScreens(t *testing.T) {
	emptyWorld(t)
	pages, action := anyModel(t).Help()
	var ids []string
	for _, s := range screens() {
		ids = append(ids, s.id)
	}
	err := helppages.CheckCoverage(helppages.Coverage{
		Pages: pages, Screens: ids, Languages: []i18n.Lang{i18n.English, i18n.German}, Placeholder: action,
	})
	if err != nil {
		t.Error(err)
	}
	// A click only marks, so no page may tell of a second one.
	if err := fs.WalkDir(pages, ".", func(name string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		text, err := fs.ReadFile(pages, name)
		for _, old := range []string{"second click", "zweiter Klick"} {
			if strings.Contains(string(text), old) {
				t.Errorf("%s still says %q", name, old)
			}
		}
		return err
	}); err != nil {
		t.Error(err)
	}
}

// TestEveryScreenOpensItsPage presses f9 on every screen, which has to show the page that names the screen.
func TestEveryScreenOpensItsPage(t *testing.T) {
	emptyWorld(t)
	pages, _ := anyModel(t).Help()
	set, err := helppages.Load(pages, helppages.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range screens() {
		if s.id == "help" {
			continue // f9 closes it
		}
		t.Run(s.id, func(t *testing.T) {
			_, page, ok := set.Screen(s.id)
			if !ok {
				t.Fatal("no page")
			}
			content := page.In(i18n.English)
			heading, _, _ := strings.Cut(strings.TrimPrefix(content.Text, "# "), "\n")
			one := opener{screen: s}
			p := one.open(t, kittest.Env{Width: 120, Height: 40, Language: i18n.English})
			st := p.Model().(actor).stage
			st.do(func() { st.take(press("f9")) })
			if view := ansi.Strip(st.view.Content); st.seen.Screen != "help" || !strings.Contains(view, content.Title) || !strings.Contains(view, heading) {
				t.Errorf("f9 does not show the page %q:\n%s", content.Title, view)
			}
		})
	}
}
