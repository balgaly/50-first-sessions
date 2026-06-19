package synthesizer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/bedrock"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/balgaly/50-first-sessions/internal/collector"
)

const apiTimeout = 30 * time.Second

type Config struct {
	Provider   string // anthropic | bedrock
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

func Synthesize(ctx context.Context, repoCtx *collector.RepoContext, cfg Config) (*Brief, error) {
	prompt := buildPrompt(repoCtx)

	// apply a hard timeout on top of any cancellation from caller
	tctx, cancel := context.WithTimeout(ctx, apiTimeout)
	defer cancel()

	switch cfg.Provider {
	case "bedrock":
		return synthesizeWithBedrock(tctx, prompt, cfg)
	case "anthropic", "":
		if cfg.APIKey == "" {
			return nil, ErrNoAPIKey
		}
		return synthesizeWithAnthropic(tctx, prompt, cfg)
	default:
		return nil, fmt.Errorf("unsupported provider %q — supported: anthropic, bedrock", cfg.Provider)
	}
}

func synthesizeWithBedrock(ctx context.Context, prompt string, cfg Config) (*Brief, error) {
	loadOpts := []func(*awsconfig.LoadOptions) error{}
	if cfg.AWSProfile != "" {
		loadOpts = append(loadOpts, awsconfig.WithSharedConfigProfile(cfg.AWSProfile))
	}
	if cfg.AWSRegion != "" {
		loadOpts = append(loadOpts, awsconfig.WithRegion(cfg.AWSRegion))
	}

	bedrockOpt := bedrock.WithLoadDefaultConfig(ctx, loadOpts...)
	client := anthropic.NewClient(bedrockOpt)
	return callMessages(ctx, client, prompt, cfg.Model)
}

func synthesizeWithAnthropic(ctx context.Context, prompt string, cfg Config) (*Brief, error) {
	client := anthropic.NewClient(option.WithAPIKey(cfg.APIKey))
	return callMessages(ctx, client, prompt, cfg.Model)
}

func callMessages(ctx context.Context, client anthropic.Client, prompt, model string) (*Brief, error) {
	msg, err := client.Messages.New(ctx, anthropic.MessageNewParams{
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

	raw = stripFences(raw)

	var brief Brief
	if err := json.Unmarshal([]byte(raw), &brief); err != nil {
		// truncate raw to avoid dumping pages of LLM output in error messages
		preview := raw
		if len(preview) > 200 {
			preview = preview[:200] + "…"
		}
		return nil, fmt.Errorf("failed to parse response as JSON: %w\nGot: %s", err, preview)
	}

	return &brief, nil
}

// stripFences removes markdown code fences (```json, ```, etc.) from LLM output.
// Models often wrap JSON in fences despite being told not to.
func stripFences(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	lines := strings.Split(s, "\n")
	// skip the opening fence line (```json, ```, etc.)
	start := 1
	end := len(lines)
	// trim closing fence if present
	if end > 1 && strings.TrimSpace(lines[end-1]) == "```" {
		end--
	}
	return strings.TrimSpace(strings.Join(lines[start:end], "\n"))
}

// bedrockModel maps a friendly model name to the Bedrock inference profile ID.
func bedrockModel(model string) string {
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

// ErrNoAPIKey is returned when no API key is configured for the selected provider.
var ErrNoAPIKey = &NoAPIKeyError{Provider: "anthropic"}

type NoAPIKeyError struct {
	Provider string
}

func (e *NoAPIKeyError) Error() string {
	return fmt.Sprintf("no API key found for provider %q", e.Provider)
}
