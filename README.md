# log-linter

Плагин для golangci-lint. Проверяет сообщения `log`, `slog` и `zap`.

Первая буква должна быть строчной, дальше допустимы латиница, пробелы и цифры.
Ищет `password`, `token` и похожие слова в сообщениях, константах и полях, включая `With`, `WithGroup` и `WithLazy`. Значения переменных не отслеживает.

```sh
go test ./log-analyzer
go build -buildmode=plugin -o loglinter.so ./plugin
golangci-lint run
```

Конфигурация уже есть в [.golangci.yml](.golangci.yml).
Собирайте плагин и golangci-lint одной версией Go под Linux или macOS. В [CI](.github/workflows/test.yml) используются Go 1.26 и golangci-lint v2.11.4.
