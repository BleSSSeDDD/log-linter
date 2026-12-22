# log-linter

Плагин для golangci-lint. Проверяет сообщения `log`, `slog` и `zap`.

Первая буква должна быть строчной, дальше допустимы латиница, пробелы и цифры.
В аргументах линтер также ищет слова вроде `password` и `token`. Значения переменных не отслеживает.

```sh
go test ./log-analyzer
go build -buildmode=plugin -o loglinter.so ./plugin
golangci-lint run
```

Конфигурация уже есть в [.golangci.yml](.golangci.yml).
Для сборки плагина нужны Linux или macOS и совместимые с golangci-lint версии Go и общих зависимостей.
