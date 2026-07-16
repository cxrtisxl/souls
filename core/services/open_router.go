package services

import (
	"errors"
	"log/slog"
	"os"

	or "github.com/OpenRouterTeam/go-sdk"
)

var OpenRouter *or.OpenRouter

func InitOpenRouter() error {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return errors.New("OPENROUTER_API_KEY is not set")
	}
	OpenRouter = or.New(or.WithSecurity(apiKey))
	slog.Info("OpenRouter initialized")
	return nil
}
