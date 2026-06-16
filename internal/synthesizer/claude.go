package synthesizer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/snir-balgaly/fifty/internal/collector"
)

type Config struct {
	Provider string // anthropic | openai | ollama
	Model    string
	APIKey   string
	BaseURL  string
}

func DefaultConfig() Config {
	key := os.Getenv("ANTHROPIC_API_KEY")
	return Config{
		Provider: "anthropic",
		Model:    "claude-haiku-4-5-20251001",
		APIKey:   key,
	}
}

func Synthesize(ctx *collector.RepoContext, cfg Config) (*Brief, error) {
	if cfg.APIKey == "" {
		return nil, &NoAPIKeyError{Provider: cfg.Provider}
	}

	prompt := buildPrompt(ctx)

	switch cfg.Provider {
	case "anthropic", "":
		return synthesizeWithAnthropic(prompt, cfg)
	default:
		return nil, fmt.Errorf("unsupported provider %q — supported: anthropic", cfg.Provider)
	}
}

func synthesizeWithAnthropic(prompt string, cfg Config) (*Brief, error) {
	client := anthropic.NewClient(
		option.WithAPIKey(cfg.APIKey),
	)

	msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.Model(cfg.Model),
		MaxTokens: 1500,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("Claude API error: %w", err)
	}

	if len(msg.Content) == 0 {
		return nil, fmt.Errorf("empty response from Claude")
	}

	raw := msg.Content[0].Text
	if raw == "" {
		return nil, fmt.Errorf("empty text content from Claude")
	}

	var brief Brief
	if err := json.Unmarshal([]byte(raw), &brief); err != nil {
		return nil, fmt.Errorf("failed to parse Claude response as JSON: %w\nRaw response: %s", err, raw)
	}

	return &brief, nil
}

type NoAPIKeyError struct {
	Provider string
}

func (e *NoAPIKeyError) Error() string {
	return fmt.Sprintf("no API key found for provider %q", e.Provider)
}
