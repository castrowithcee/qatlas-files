package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// measureFile records the values of one Go file that are over their limit. A closure counts to the function
// around it; a generated file has no limits.
func measureFile(out map[string]int, path string, src []byte) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil || ast.IsGenerated(f) {
		return err
	}
	if n, limit := strings.Count(string(src), "\n"), limitOf("file "+path); n > limit {
		out["file "+path] = n
	}
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		key := path + ":" + funcName(fd)
		recordMax(out, "len "+key, fset.Position(fd.End()).Line-fset.Position(fd.Pos()).Line+1, maxFuncLines)
		recordMax(out, "cx "+key, complexity(fd), maxComplexity)
	}
	return nil
}

// recordMax keeps the larger value when a key repeats, as with several init functions in one file.
func recordMax(out map[string]int, key string, n, limit int) {
	if n > limit && n > out[key] {
		out[key] = n
	}
}

// funcName is the function, "Type.Method" for a method.
func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name + "." + fd.Name.Name
		default:
			return "?." + fd.Name.Name
		}
	}
}

// complexity counts like gocyclo: 1 plus branches, non-default cases and short-circuit operators.
func complexity(fd *ast.FuncDecl) int {
	c := 1
	ast.Inspect(fd, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			c++
		case *ast.CaseClause:
			if x.List != nil {
				c++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				c++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				c++
			}
		}
		return true
	})
	return c
}
