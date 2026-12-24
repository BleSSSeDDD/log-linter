package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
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
			if containsSensitiveData(recursiveExtractText(arg)) {
				pass.Reportf(arg.Pos(), "аргумент лога содержит потенциально чувствительные данные")
				continue
			}

			lit, ok := arg.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			msg, err := strconv.Unquote(lit.Value)
			if err != nil {
				continue
			}
			if i == 0 {
				if !isValidLogMessage(msg) {
					pass.Reportf(lit.Pos(), "лог-сообщение должно начинаться со строчной буквы, быть на английском и не содержать спецсимволы: %q", msg)
				}
			} else if !isEnglishAndSafe(msg, false) {
				pass.Reportf(lit.Pos(), "дополнительный аргумент лога содержит недопустимые символы или не на английском: %q", msg)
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
	methods := map[string]bool{
		"Info": true, "Infof": true, "Infoln": true,
		"Error": true, "Errorf": true, "Errorln": true,
		"Warn": true, "Warnf": true, "Warnln": true,
		"Debug": true, "Debugf": true, "Debugln": true,
		"Fatal": true, "Fatalf": true, "Fatalln": true,
		"Print": true, "Printf": true, "Println": true,
		"Panic": true, "Panicf": true, "Panicln": true,
	}
	return methods[name]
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

// достает текст из литералов, конкатенаций и имен переменных
func recursiveExtractText(n ast.Node) string {
	switch x := n.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			text, _ := strconv.Unquote(x.Value)
			return text
		}
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			return recursiveExtractText(x.X) + " " + recursiveExtractText(x.Y)
		}
	case *ast.Ident:
		// проверяем имя переменной
		return x.Name
	case *ast.CallExpr:
		// если внутри вызова лога есть другой вызов по типу Sprintf, проверяем его аргументы
		var res []string
		for _, arg := range x.Args {
			res = append(res, recursiveExtractText(arg))
		}
		return strings.Join(res, " ")
	}
	return ""
}

func containsSensitiveData(s string) bool {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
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
