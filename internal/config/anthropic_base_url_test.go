package config

import "testing"

func TestAIConfig_GetBaseURLForProvider_returns_custom_anthropic_base_url(t *testing.T) {
	// Given
	cfg := AIConfig{AnthropicBaseURL: "https://api.meta.ai"}

	// When
	got := cfg.GetBaseURLForProvider(AIProviderAnthropic)

	// Then
	if got != "https://api.meta.ai" {
		t.Fatalf("GetBaseURLForProvider(%q) = %q, want %q", AIProviderAnthropic, got, "https://api.meta.ai")
	}
}

func TestAIProviderDefinitions_Anthropic_exposes_base_url_field(t *testing.T) {
	// Given
	definition, ok := LookupAIProviderDefinition(AIProviderAnthropic)
	if !ok {
		t.Fatal("Anthropic provider definition is missing")
	}

	// When
	field := definition.BaseURLField

	// Then
	if field != "anthropic_base_url" {
		t.Fatalf("Anthropic BaseURLField = %q, want %q", field, "anthropic_base_url")
	}
}

func TestAIConfig_RemoveProvider_clears_anthropic_base_url(t *testing.T) {
	// Given
	cfg := AIConfig{
		AnthropicAPIKey:  "test-key",
		AnthropicBaseURL: "https://api.meta.ai",
	}

	// When
	if err := cfg.RemoveProvider(AIProviderAnthropic); err != nil {
		t.Fatalf("RemoveProvider(%q): %v", AIProviderAnthropic, err)
	}

	// Then
	if cfg.AnthropicBaseURL != "" {
		t.Fatalf("AnthropicBaseURL = %q, want empty", cfg.AnthropicBaseURL)
	}
}
