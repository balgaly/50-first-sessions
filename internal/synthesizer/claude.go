package synthesizer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/bedrock"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/balgaly/50-first-sessions/internal/collector"
)

type Config struct {
	Provider   string // anthropic | bedrock | openai
	Model      string
	APIKey     string
	AWSProfile string
	AWSRegion  string
}

func DefaultConfig() Config {
	provider := "anthropic"
	model := "claude-haiku-4-5-20251001"

	// auto-detect Bedrock when Claude Code's env is present
	if os.Getenv("CLAUDE_CODE_USE_BEDROCK") == "1" {
		provider = "bedrock"
		model = bedrockModel("claude-haiku-4-5-20251001")
	}

	return Config{
		Provider:   provider,
		Model:      model,
		APIKey:     os.Getenv("ANTHROPIC_API_KEY"),
		AWSProfile: os.Getenv("AWS_PROFILE"),
		AWSRegion:  firstNonEmpty(os.Getenv("AWS_REGION"), "us-east-1"),
	}
}

func Synthesize(ctx *collector.RepoContext, cfg Config) (*Brief, error) {
	prompt := buildPrompt(ctx)

	switch cfg.Provider {
	case "bedrock":
		return synthesizeWithBedrock(prompt, cfg)
	case "anthropic", "":
		if cfg.APIKey == "" {
			return nil, &NoAPIKeyError{Provider: "anthropic"}
		}
		return synthesizeWithAnthropic(prompt, cfg)
	default:
		return nil, fmt.Errorf("unsupported provider %q — supported: anthropic, bedrock", cfg.Provider)
	}
}

func synthesizeWithBedrock(prompt string, cfg Config) (*Brief, error) {
	loadOpts := []func(*awsconfig.LoadOptions) error{}
	if cfg.AWSProfile != "" {
		loadOpts = append(loadOpts, awsconfig.WithSharedConfigProfile(cfg.AWSProfile))
	}
	if cfg.AWSRegion != "" {
		loadOpts = append(loadOpts, awsconfig.WithRegion(cfg.AWSRegion))
	}

	bedrockOpt := bedrock.WithLoadDefaultConfig(context.Background(), loadOpts...)

	client := anthropic.NewClient(bedrockOpt)

	return callMessages(client, prompt, cfg.Model)
}

func synthesizeWithAnthropic(prompt string, cfg Config) (*Brief, error) {
	client := anthropic.NewClient(option.WithAPIKey(cfg.APIKey))
	return callMessages(client, prompt, cfg.Model)
}

func callMessages(client anthropic.Client, prompt, model string) (*Brief, error) {
	msg, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: 1500,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("API error: %w", err)
	}

	if len(msg.Content) == 0 {
		return nil, fmt.Errorf("empty response from API")
	}

	raw := msg.Content[0].Text
	if raw == "" {
		return nil, fmt.Errorf("empty text content from API")
	}

	// strip markdown fences if model wrapped the JSON
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		if len(lines) > 2 {
			raw = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}

	var brief Brief
	if err := json.Unmarshal([]byte(raw), &brief); err != nil {
		return nil, fmt.Errorf("failed to parse response as JSON: %w\nRaw: %s", err, raw)
	}

	return &brief, nil
}

// bedrockModel maps a friendly model name to the Bedrock inference profile ID.
// Claude Code's own env vars tell us the exact IDs in use.
func bedrockModel(model string) string {
	// Use Claude Code's resolved model IDs if available
	envMap := map[string]string{
		"claude-haiku-4-5-20251001": "ANTHROPIC_DEFAULT_HAIKU_MODEL",
		"claude-sonnet-4-6":         "ANTHROPIC_DEFAULT_SONNET_MODEL",
		"claude-opus-4-8":           "ANTHROPIC_DEFAULT_OPUS_MODEL",
	}
	for shortName, envKey := range envMap {
		if strings.Contains(model, shortName) {
			if v := os.Getenv(envKey); v != "" {
				return v
			}
		}
	}
	// fallback: cross-region inference profile prefix
	if strings.HasPrefix(model, "us.") || strings.HasPrefix(model, "eu.") || strings.HasPrefix(model, "ap.") {
		return model
	}
	return "us." + model
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

type NoAPIKeyError struct {
	Provider string
}

func (e *NoAPIKeyError) Error() string {
	return fmt.Sprintf("no API key found for provider %q", e.Provider)
}
