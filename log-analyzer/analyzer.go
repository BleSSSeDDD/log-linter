package analyzer

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

var LogAnalyzer = New(Config{})

func New(config Config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "loglinter",
		Doc:      "проверка лог-сообщений на валидность",
		Run:      config.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

func (config Config) run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	generated := make(map[*token.File]bool)
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			generated[pass.Fset.File(f.Pos())] = true
		}
	}

	// нам нужны только вызовы функций
	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	inspect.Preorder(nodeFilter, func(node ast.Node) {
		call := node.(*ast.CallExpr)

		first, hasMessage := logArguments(pass, call)
		if first < 0 || first >= len(call.Args) {
			return
		}

		for i, arg := range call.Args[first:] {
			if config.sensitiveArgument(pass, arg) {
				pass.Reportf(arg.Pos(), "аргумент лога содержит потенциально чувствительные данные")
				continue
			}

			if config.SensitiveOnly {
				continue
			}
			msg, ok := stringConstant(pass, arg)
			if !ok {
				continue
			}
			if hasMessage && i == 0 {
				if !isValidLogMessage(msg) {
					d := analysis.Diagnostic{
						Pos: arg.Pos(), End: arg.End(),
						Message: fmt.Sprintf("лог-сообщение должно начинаться со строчной буквы, быть на английском и не содержать спецсимволы: %q", msg),
					}
					if !generated[pass.Fset.File(arg.Pos())] && canFix(pass, call) {
						d.SuggestedFixes = lowercaseFix(arg, msg)
					}
					pass.Report(d)
				}
			} else if !isEnglishAndSafe(msg, false) {
				pass.Reportf(arg.Pos(), "дополнительный аргумент лога содержит недопустимые символы или не на английском: %q", msg)
			}
		}
	})

	return nil, nil
}

// Текст паники может использоваться в recover. У zap.Log уровень задаётся аргументом.
func canFix(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || strings.Contains(fn.Name(), "Panic") {
		return false
	}
	return fn.Pkg().Path() != "go.uber.org/zap" || !strings.HasPrefix(fn.Name(), "Log")
}

// Меняем только первую букву самого литерала, сохраняя кавычки и экранирование.
func lowercaseFix(arg ast.Expr, msg string) []analysis.SuggestedFix {
	lit, ok := ast.Unparen(arg).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING || len(msg) == 0 || msg[0] < 'A' || msg[0] > 'Z' ||
		lit.Value[1] != msg[0] || !isEnglishAndSafe(msg, true) {
		return nil
	}
	if len(msg) > 1 && msg[1] >= 'A' && msg[1] <= 'Z' {
		return nil // аббревиатура
	}

	pos := lit.Pos() + 1
	return []analysis.SuggestedFix{{
		Message:   "начать сообщение со строчной буквы",
		TextEdits: []analysis.TextEdit{{Pos: pos, End: pos + 1, NewText: []byte{msg[0] + ('a' - 'A')}}},
	}}
}

// Пропускаем получателя, контекст и уровень. У With все аргументы — поля.
func logArguments(pass *analysis.Pass, call *ast.CallExpr) (first int, hasMessage bool) {
	obj, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || obj.Pkg() == nil || !isLogPackage(obj.Pkg().Path()) {
		return -1, false
	}

	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if selection := pass.TypesInfo.Selections[sel]; selection != nil && selection.Kind() == types.MethodExpr {
		first++ // явный получатель метода
	}
	if obj.Pkg().Path() == "go.uber.org/zap" {
		if pass.TypesInfo.Selections[sel] == nil {
			return -1, false // zap.Error(err) создаёт поле, а не пишет лог
		}
		switch obj.Name() {
		case "With", "WithLazy":
			return first, false
		case "Log", "Logw", "Logf", "Logln":
			return first + 1, true
		}
	}
	if obj.Pkg().Path() == "log" && obj.Name() == "Output" {
		return first + 1, true
	}
	if obj.Pkg().Path() == "log/slog" {
		switch obj.Name() {
		case "With", "WithGroup":
			return first, false
		case "InfoContext", "DebugContext", "WarnContext", "ErrorContext":
			return first + 1, true
		case "Log", "LogAttrs":
			return first + 2, true
		}
	}
	if isLogMethodName(obj.Name()) {
		return first, true
	}
	return -1, false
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

func (config Config) sensitiveArgument(pass *analysis.Pass, arg ast.Expr) bool {
	if text, ok := stringConstant(pass, arg); ok && config.containsSensitiveData(text) {
		return true
	}
	switch x := ast.Unparen(arg).(type) {
	case *ast.Ident:
		return config.containsSensitiveData(x.Name)
	case *ast.SelectorExpr:
		return config.containsSensitiveData(x.Sel.Name)
	case *ast.BinaryExpr:
		return x.Op == token.ADD && pass.TypesInfo.Types[x].Value == nil &&
			(config.sensitiveArgument(pass, x.X) || config.sensitiveArgument(pass, x.Y))
	case *ast.IndexExpr:
		return config.sensitiveArgument(pass, x.X) || config.sensitiveArgument(pass, x.Index)
	case *ast.SliceExpr:
		return config.sensitiveArgument(pass, x.X)
	case *ast.StarExpr:
		return config.sensitiveArgument(pass, x.X)
	case *ast.UnaryExpr:
		return x.Op == token.AND && config.sensitiveArgument(pass, x.X)
	case *ast.CompositeLit:
		t := pass.TypesInfo.TypeOf(x)
		if ptr, ok := t.Underlying().(*types.Pointer); ok {
			t = ptr.Elem()
		}
		for i, element := range x.Elts {
			if config.sensitiveStructField(t, i, element) || config.sensitiveArgument(pass, element) {
				return true
			}
		}
	case *ast.KeyValueExpr:
		// В slog.Attr{Key: "user_id"} проверяем строку, а не имя поля Key.
		key, ok := stringConstant(pass, x.Key)
		return (ok && config.containsSensitiveData(key)) || config.sensitiveArgument(pass, x.Value)
	case *ast.CallExpr:
		// У token.String() проверяем получателя метода.
		if sel, ok := ast.Unparen(x.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "String" && len(x.Args) == 0 {
			method := pass.TypesInfo.Selections[sel]
			if method != nil && method.Kind() == types.MethodVal &&
				method.Obj().Type().(*types.Signature).Params().Len() == 0 &&
				types.Identical(pass.TypesInfo.TypeOf(x), types.Typ[types.String]) {
				return config.sensitiveArgument(pass, sel.X)
			}
		}
		for _, a := range x.Args {
			if config.sensitiveArgument(pass, a) {
				return true
			}
		}
	}
	return false
}

func (config Config) sensitiveStructField(t types.Type, index int, element ast.Expr) bool {
	fields, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	var name string
	if pair, ok := element.(*ast.KeyValueExpr); ok {
		key, ok := pair.Key.(*ast.Ident)
		if !ok {
			return false
		}
		name = key.Name
	} else {
		name = fields.Field(index).Name()
	}
	if name == "Key" {
		// В полях логгера Key хранит имя атрибута, его значение проверяется отдельно.
		switch types.Unalias(t).String() {
		case "log/slog.Attr", "go.uber.org/zap.Field", "go.uber.org/zap/zapcore.Field":
			return false
		}
	}
	return config.containsSensitiveData(name)
}

func (config Config) containsSensitiveData(s string) bool {
	// Границы слов в accessToken и APIKey.
	var text strings.Builder
	text.Grow(len(s))
	chars := []rune(s)
	for i, r := range chars {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(chars[i-1]) ||
			(i+1 < len(chars) && unicode.IsLower(chars[i+1]))) {
			text.WriteByte(' ')
		}
		text.WriteRune(unicode.ToLower(r))
	}

	for word := range strings.FieldsFuncSeq(text.String(), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		for _, extra := range config.ExtraWords {
			if word == extra {
				return true
			}
		}
		switch word {
		case "password", "token", "secret", "key", "auth", "credential":
			return true
		}
	}
	return false
}
