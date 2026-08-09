package ai

import (
	"testing"

	"github.com/rcourtman/pulse-go-rewrite/internal/config"
)

func TestBuildModelsCacheKey_changes_with_anthropic_base_url(t *testing.T) {
	// Given
	first := &config.AIConfig{
		AnthropicAPIKey:  "test-key",
		AnthropicBaseURL: "https://api.anthropic.com",
	}
	second := &config.AIConfig{
		AnthropicAPIKey:  "test-key",
		AnthropicBaseURL: "https://api.meta.ai",
	}

	// When
	firstKey := buildModelsCacheKey(first)
	secondKey := buildModelsCacheKey(second)

	// Then
	if firstKey == secondKey {
		t.Fatal("models cache key did not change with Anthropic base URL")
	}
}
