package test

import (
	"context"
	"log"
	"log/slog"

	"go.uber.org/zap"
)

func main() {
	const prefix = "Server"
	log.Print(prefix + " started") // want "лог-сообщение должно начинаться со строчной буквы"
	log.Print("pass" + "word")     // want "аргумент лога содержит потенциально чувствительные данные"
	log.Output(1, "Started")       // want "лог-сообщение должно начинаться со строчной буквы"
	var config struct{ Password, Keyboard, APIKey string }
	slog.Info("config", "name", config.Keyboard)
	slog.Info("config", "value", config.Password)            // want "аргумент лога содержит потенциально чувствительные данные"
	slog.Info("config", slog.String("value", config.APIKey)) // want "аргумент лога содержит потенциально чувствительные данные"

	logger := slog.With("request_id", 1)
	logger.WithGroup("HTTP").With("user_id", 2).Info("request received")
	logger.WithGroup("auth")                            // want "аргумент лога содержит потенциально чувствительные данные"
	slog.With("access_token", "abc")                    // want "аргумент лога содержит потенциально чувствительные данные"
	logger.With(slog.String("value", config.Password))  // want "аргумент лога содержит потенциально чувствительные данные"
	(*slog.Logger).With(logger, "value", config.APIKey) // want "аргумент лога содержит потенциально чувствительные данные"

	slog.Info("config", slog.Attr{Key: "layout", Value: slog.StringValue(config.Keyboard)})
	type account struct{ Name, Password string }
	slog.Info("config", "user", account{Name: "alice"})
	slog.Info("config", "user", account{Password: "abc"}) // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print([]account{{"alice", "abc"}})                // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print([]*account{{Password: "abc"}})              // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print(struct{ Key string }{Key: "abc"})           // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print(struct{ Keyboard string }{Keyboard: "abc"})
	(log.Print)("Started")                                                         // want "лог-сообщение должно начинаться со строчной буквы"
	slog.Info("config", slog.Attr{Key: "api_key", Value: slog.StringValue("abc")}) // want "аргумент лога содержит потенциально чувствительные данные"
	slog.Info("config", slog.Any("data", map[string]string{"token": "abc"}))       // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print(&config.Password)                                                    // want "аргумент лога содержит потенциально чувствительные данные"
	log.Print(config.APIKey[:])                                                    // want "аргумент лога содержит потенциально чувствительные данные"
	accessToken := &config.Keyboard
	log.Print(*accessToken) // want "аргумент лога содержит потенциально чувствительные данные"

	var z zap.Logger
	z.With(zap.Field{Key: "layout"})
	z.With(zap.Field{Key: "api_key"}) // want "аргумент лога содержит потенциально чувствительные данные"
	z.With(zap.String("request_id", config.Keyboard))
	z.WithLazy(zap.String("value", config.APIKey)) // want "аргумент лога содержит потенциально чувствительные данные"
	z.With(zap.String("api_key", "abc"))           // want "аргумент лога содержит потенциально чувствительные данные"
	z.Sugar().With("value", config.Password)       // want "аргумент лога содержит потенциально чувствительные данные"

	log.Println("key" + "board")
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
