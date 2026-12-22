package viewer

import (
	"github.com/charmbracelet/x/ansi"

	"github.com/castrowithcee/qatlas-kit/i18n"
	kit "github.com/castrowithcee/qatlas-kit/tui"
)

// DrawPlain draws p in English without colours.
func DrawPlain(p *Preview, width, height int) []string {
	keys, err := kit.NewKeymap(kit.StandardActions(), kit.CharsetUnicode)
	if err != nil {
		panic(err)
	}
	text, err := kit.NewTranslator(i18n.English, Texts(), keys)
	if err != nil {
		panic(err)
	}
	out := p.Draw(nil, kit.Styles{}, text, nil, width, height)
	for i := range out {
		out[i] = ansi.Strip(out[i])
	}
	return out
}
