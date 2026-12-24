package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var LogAnalyzer = &analysis.Analyzer{
	Name:     "loglinter",
	Doc:      "проверка лог-сообщений на валидность",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// нам нужны только вызовы функций
	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspect.Preorder(nodeFilter, func(node ast.Node) {
		call := node.(*ast.CallExpr)

		first := logMessageIndex(pass, call)
		if first < 0 || first >= len(call.Args) {
			return
		}

		for i, arg := range call.Args[first:] {
			if sensitiveArgument(pass, arg) {
				pass.Reportf(arg.Pos(), "аргумент лога содержит потенциально чувствительные данные")
				continue
			}

			msg, ok := stringConstant(pass, arg)
			if !ok {
				continue
			}
			if i == 0 {
				if !isValidLogMessage(msg) {
					pass.Reportf(arg.Pos(), "лог-сообщение должно начинаться со строчной буквы, быть на английском и не содержать спецсимволы: %q", msg)
				}
			} else if !isEnglishAndSafe(msg, false) {
				pass.Reportf(arg.Pos(), "дополнительный аргумент лога содержит недопустимые символы или не на английском: %q", msg)
			}
		}
	})

	return nil, nil
}

// У slog перед сообщением могут идти контекст и уровень логирования.
func logMessageIndex(pass *analysis.Pass, call *ast.CallExpr) int {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return -1
	}
	obj := pass.TypesInfo.Uses[sel.Sel]
	if obj == nil || obj.Pkg() == nil || !isLogPackage(obj.Pkg().Path()) {
		return -1
	}

	first := 0
	if selection := pass.TypesInfo.Selections[sel]; selection != nil && selection.Kind() == types.MethodExpr {
		first++ // явный получатель метода
	}
	if obj.Pkg().Path() == "go.uber.org/zap" {
		if pass.TypesInfo.Selections[sel] == nil {
			return -1 // zap.Error(err) создаёт поле, а не пишет лог
		}
		switch obj.Name() {
		case "Log", "Logw", "Logf", "Logln":
			return first + 1
		}
	}
	if obj.Pkg().Path() == "log" && obj.Name() == "Output" {
		return first + 1
	}
	if obj.Pkg().Path() == "log/slog" {
		switch obj.Name() {
		case "InfoContext", "DebugContext", "WarnContext", "ErrorContext":
			return first + 1
		case "Log", "LogAttrs":
			return first + 2
		}
	}
	if isLogMethodName(obj.Name()) {
		return first
	}
	return -1
}

func isLogPackage(path string) bool {
	return path == "log" || path == "log/slog" || path == "go.uber.org/zap"
}

func isLogMethodName(name string) bool {
	switch name {
	case "Print", "Printf", "Println",
		"Info", "Infof", "Infoln", "Infow",
		"Error", "Errorf", "Errorln", "Errorw",
		"Warn", "Warnf", "Warnln", "Warnw",
		"Debug", "Debugf", "Debugln", "Debugw",
		"Fatal", "Fatalf", "Fatalln", "Fatalw",
		"Panic", "Panicf", "Panicln", "Panicw",
		"DPanic", "DPanicf", "DPanicln", "DPanicw":
		return true
	}
	return false
}

// проверяет только алфавит и отсутствие спецсимволов
func isEnglishAndSafe(s string, isItFirstArg bool) bool {
	if isItFirstArg {
		for _, r := range s {
			isEnglish := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
			isDigit := unicode.IsDigit(r)
			isSpace := r == ' '

			if !isEnglish && !isDigit && !isSpace {
				return false
			}
		}
	} else {
		// тут уже может быть подчеркивание
		for _, r := range s {
			isLetter := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
			isDigit := r >= '0' && r <= '9'
			isSpace := r == ' '
			isUnderscore := r == '_'

			if !isLetter && !isDigit && !isSpace && !isUnderscore {
				return false
			}
		}
	}

	return true
}

// проверяет сообщение по полному набору правил
func isValidLogMessage(s string) bool {
	if s == "" {
		return false
	}

	runes := []rune(s)

	if !unicode.IsLower(runes[0]) || runes[0] < 'a' || runes[0] > 'z' {
		return false
	}

	return isEnglishAndSafe(s, true)
}

func stringConstant(pass *analysis.Pass, arg ast.Expr) (string, bool) {
	value := pass.TypesInfo.Types[arg].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(value), true
}

func sensitiveArgument(pass *analysis.Pass, arg ast.Expr) bool {
	if text, ok := stringConstant(pass, arg); ok && containsSensitiveData(text) {
		return true
	}
	switch x := ast.Unparen(arg).(type) {
	case *ast.Ident:
		return containsSensitiveData(x.Name)
	case *ast.SelectorExpr:
		return containsSensitiveData(x.Sel.Name)
	case *ast.BinaryExpr:
		return x.Op == token.ADD && pass.TypesInfo.Types[x].Value == nil &&
			(sensitiveArgument(pass, x.X) || sensitiveArgument(pass, x.Y))
	case *ast.IndexExpr:
		return sensitiveArgument(pass, x.X) || sensitiveArgument(pass, x.Index)
	case *ast.CallExpr:
		for _, a := range x.Args {
			if sensitiveArgument(pass, a) {
				return true
			}
		}
	}
	return false
}

func containsSensitiveData(s string) bool {
	// Границы слов в accessToken и APIKey.
	var text strings.Builder
	chars := []rune(s)
	for i, r := range chars {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(chars[i-1]) ||
			(i+1 < len(chars) && unicode.IsLower(chars[i+1]))) {
			text.WriteByte(' ')
		}
		text.WriteRune(unicode.ToLower(r))
	}

	words := strings.FieldsFunc(text.String(), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for _, word := range words {
		switch word {
		case "password", "token", "secret", "key", "auth", "credential":
			return true
		}
	}
	return false
}
