package analyzer

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

func BenchmarkLogAnalyzer(b *testing.B) {
	const calls = `
	log.Print("server started")
	log.Print("Request complete")
	slog.Info("request received", "user_id", 1)
	slog.Info("config", slog.String("value", accessToken))
`
	src := "package sample\nimport (\"log\"; \"log/slog\")\nfunc f(accessToken string) {" +
		strings.Repeat(calls, 1000) + "\n}"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", src, 0)
	if err != nil {
		b.Fatal(err)
	}
	files := []*ast.File{file}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	config := types.Config{Importer: importer.Default()}
	if _, err := config.Check("sample", fset, files, info); err != nil {
		b.Fatal(err)
	}

	n := 0
	pass := &analysis.Pass{
		Fset: fset, Files: files, TypesInfo: info,
		ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(files)},
		Report:   func(analysis.Diagnostic) { n++ },
	}
	for b.Loop() {
		n = 0
		if _, err := LogAnalyzer.Run(pass); err != nil || n != 2000 {
			b.Fatalf("diagnostics: %d, error: %v", n, err)
		}
	}
}
