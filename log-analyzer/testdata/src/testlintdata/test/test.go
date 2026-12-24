package test

import (
	"context"
	"log"
	"log/slog"
	// zap убран из тестов, но поддерживается в коде
)

func main() {
	log.Println("server started")
	slog.Info("user logged in", "id", 123)

	ctx := context.Background()
	slog.InfoContext(ctx, "request received", "user_id", 1)
	slog.Default().WarnContext(ctx, "Retry")           // want "лог-сообщение должно начинаться со строчной буквы"
	slog.Log(ctx, slog.LevelInfo, "Request completed") // want "лог-сообщение должно начинаться со строчной буквы"
	slog.LogAttrs(ctx, slog.LevelDebug, "Started")     // want "лог-сообщение должно начинаться со строчной буквы"
	log.Print(`secret`)                                // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print("\x73erver started")
	slog.InfoContext(ctx, "signed in", "access_token", "abc") // want "аргумент лога содержит потенциально чувствительные данные"

	log.Println("Server started")   // want "лог-сообщение должно начинаться со строчной буквы"
	slog.Error("Failed to connect") // want "лог-сообщение должно начинаться со строчной буквы"
	log.Println("сервер запущен")   // want "лог-сообщение должно начинаться со строчной буквы"
	log.Println("server started!")  // want "лог-сообщение должно начинаться со строчной буквы"

	log.Println("user password is 12345") // want "аргумент лога содержит потенциально чувствительные данные"
	slog.Info("token abc123")             // want "аргумент лога содержит потенциально чувствительные данные"
}
