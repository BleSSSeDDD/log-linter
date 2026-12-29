# log-linter

Проверяет вызовы `log`, `slog` и `zap`. Ищет чувствительные слова в сообщениях, константах и полях, включая `With` и `token.String()`. Значения переменных не отслеживает.

```sh
go install github.com/BleSSSeDDD/log-linter@latest
log-linter ./...
log-linter -fix ./...
```

Сообщение должно начинаться со строчной буквы. Допускаются латиница, пробелы и цифры. `-fix` исправляет первую букву литерала (`"Server started"` → `"server started"`) и форматирует затронутый файл. Сообщения паники остаются без изменений.

`log-linter -config .log-linter.yml ./...` читает [настройки](.log-linter.yml). `sensitive_only: true` отключает проверку стиля, `extra_words: [pin, otp]` расширяет словарь.

[GitHub Action](action.yml) после checkout и setup-go

```yaml
- uses: BleSSSeDDD/log-linter@v0.1.0
  with:
    fail-on-issues: 'false'
```

[Плагин golangci-lint](.golangci.yml) собирайте под Linux или macOS той же версией Go, что и golangci-lint.

```sh
go build -buildmode=plugin -o loglinter.so ./plugin
golangci-lint run ./...
```

Локальный [замер](log-analyzer/benchmark_test.go) на 4 000 вызовов логгера · 4,8 мс за проход по готовому AST, медиана пяти прогонов.
