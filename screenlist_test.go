package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestScreenList compares the list of screens with the program, so that a new kind of tab, dialog, form or list without
// an entry fails.
func TestScreenList(t *testing.T) {
	emptyWorld(t)
	listed, windows := map[string]bool{}, map[string]bool{}
	for _, s := range screens() {
		if listed[s.id] {
			t.Errorf("%s is listed twice", s.id)
		}
		listed[s.id] = true
		if s.window {
			windows[s.id] = true
		}
	}
	for _, kind := range anyModel(t).Kinds() {
		if !listed[string(kind)] {
			t.Errorf("the kind of tab %q is in no entry", kind)
		}
	}
	named := windowsNamed(t, "internal/tui")
	for _, id := range slices.Sorted(maps.Keys(named)) {
		if !windows[id] {
			t.Errorf("%s: the window %q is in no entry", named[id], id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(windows)) {
		if _, ok := named[id]; !ok {
			t.Errorf("no code names the window %q", id)
		}
	}
}

// windowSource collects the names of the windows in one package.
type windowSource struct {
	t     *testing.T
	files *token.FileSet
	named map[string]string
	// takes are the functions that get the name of a window as the argument screen, by its place.
	takes map[string]int
}

// windowsNamed reads the code below dir: every tui.Prompt, tui.FormPrompt, tui.Pick and tui.Window says in its field Screen which
// window it is, and every other window in its method screen. It returns the places by name.
func windowsNamed(t *testing.T, dir string) map[string]string {
	named := map[string]string{}
	packages := map[string][]*ast.File{}
	files := token.NewFileSet()
	err := fs.WalkDir(os.DirFS("."), dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(files, name, nil, parser.SkipObjectResolution)
		packages[path.Dir(name)] = append(packages[path.Dir(name)], f)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, all := range packages {
		w := &windowSource{t: t, files: files, named: named, takes: map[string]int{}}
		for _, f := range all {
			ast.Inspect(f, w.declared)
		}
		for _, f := range all {
			ast.Inspect(f, w.used)
		}
	}
	return named
}

// declared notes the functions with an argument screen and the windows that name themselves in a method.
func (w *windowSource) declared(n ast.Node) bool {
	f, ok := n.(*ast.FuncDecl)
	if !ok {
		return true
	}
	at := 0
	for _, field := range f.Type.Params.List {
		for _, name := range field.Names {
			if name.Name == "screen" {
				w.takes[f.Name.Name] = at
			}
			at++
		}
	}
	if f.Name.Name == "screen" && f.Body != nil {
		ret, ok := f.Body.List[len(f.Body.List)-1].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			w.t.Errorf("%s: the method screen does not end with its name", w.files.Position(f.Pos()))
			return true
		}
		if _, literal := ret.Results[0].(*ast.BasicLit); literal {
			w.name(ret.Results[0])
		}
	}
	return true
}

func (w *windowSource) used(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.CompositeLit:
		window := isWindow(n.Type)
		if window && !slices.ContainsFunc(n.Elts, isScreen) {
			w.t.Errorf("%s: this window has no Screen", w.files.Position(n.Pos()))
		}
		for _, e := range n.Elts {
			// A struct such as editor.fileQuestion hands the name on.
			if isScreen(e) && (window || lastName(e.(*ast.KeyValueExpr).Key) == "screen") {
				w.name(e.(*ast.KeyValueExpr).Value)
			}
		}
	case *ast.CallExpr:
		if at, ok := w.takes[lastName(n.Fun)]; ok && at < len(n.Args) {
			w.name(n.Args[at])
		}
	}
	return true
}

func isWindow(typ ast.Expr) bool {
	if s, ok := typ.(*ast.SelectorExpr); ok && lastName(s.X) != "tui" {
		return false
	}
	return slices.Contains([]string{"Prompt", "FormPrompt", "Pick", "Window"}, lastName(typ))
}

func isScreen(e ast.Expr) bool {
	kv, ok := e.(*ast.KeyValueExpr)
	return ok && strings.EqualFold(lastName(kv.Key), "screen")
}

func lastName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	}
	return ""
}

// name takes the name of a window, or the argument or field screen that brings one.
func (w *windowSource) name(e ast.Expr) {
	place := w.files.Position(e.Pos()).String()
	if strings.EqualFold(lastName(e), "screen") {
		return
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok {
		w.t.Errorf("%s: the name of a window is no plain text", place)
		return
	}
	name, err := strconv.Unquote(lit.Value)
	if err != nil || name == "" {
		w.t.Errorf("%s: %s is no name of a window", place, lit.Value)
		return
	}
	w.named[name] = place
}
