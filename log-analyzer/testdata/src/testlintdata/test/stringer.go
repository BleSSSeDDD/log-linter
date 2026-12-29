package test

import (
	"log"
	"log/slog"
	"strings"

	"testlintdata/token"
)

type value string

func (v value) Masked() string                 { return "***" }
func (v value) String(format ...string) string { return "ok" }

func stringers() {
	var cfg struct{ Password, Label strings.Builder }
	slog.Info("config", "value", cfg.Label.String())
	slog.Info("config", "value", cfg.Password.String()) // want "чувствительные"
	log.Print((*strings.Builder).String(&cfg.Password)) // want "чувствительные"
	log.Print(token.String())

	var token strings.Builder
	log.Print(token.String())                                   // want "чувствительные"
	slog.Info("config", slog.String("value", (token.String)())) // want "чувствительные"
	var secret value
	log.Print(secret.Masked())
	log.Print(secret.String())
	var auth struct{ String func() string }
	log.Print(auth.String())
}
