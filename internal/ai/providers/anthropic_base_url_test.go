package providers

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/rcourtman/pulse-go-rewrite/internal/config"
)

func TestNewAnthropicClientWithBaseURL_normalizes_messages_endpoint(t *testing.T) {
	// Given
	tests := []struct {
		name    string
		baseURL string
		want    string
	}{
		{name: "provider root", baseURL: "https://api.meta.ai", want: "https://api.meta.ai/v1/messages"},
		{name: "provider v1 root", baseURL: "https://api.meta.ai/v1", want: "https://api.meta.ai/v1/messages"},
		{name: "path based gateway", baseURL: "https://gateway.example/v1/account/gateway/anthropic", want: "https://gateway.example/v1/account/gateway/anthropic/v1/messages"},
		{name: "full messages endpoint", baseURL: "https://api.meta.ai/v1/messages", want: "https://api.meta.ai/v1/messages"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// When
			client := NewAnthropicClientWithBaseURL("test-key", "test-model", tt.baseURL, 0)

			// Then
			if client.baseURL != tt.want {
				t.Fatalf("client base URL = %q, want %q", client.baseURL, tt.want)
			}
		})
	}
}

func TestAnthropicClient_Chat_uses_bearer_auth_for_meta_model_api(t *testing.T) {
	// Given
	client := NewAnthropicClientWithBaseURL("meta-key", "muse-spark-1.2-contributor", "https://api.meta.ai", 0)
	client.client.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if got := req.Header.Get("Authorization"); got != "Bearer meta-key" {
			t.Fatalf("Authorization = %q, want bearer token", got)
		}
		if got := req.Header.Get("x-api-key"); got != "" {
			t.Fatalf("x-api-key = %q, want empty for Meta Model API", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(
				`{"id":"msg_1","type":"message","role":"assistant","model":"muse-spark-1.2-contributor","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":1,"output_tokens":1}}`,
			)),
		}, nil
	})

	// When
	_, err := client.Chat(context.Background(), ChatRequest{
		Messages: []Message{{Role: "user", Content: "hello"}},
	})

	// Then
	if err != nil {
		t.Fatalf("Chat: %v", err)
	}
}

func TestAnthropicClient_modelsEndpoint_preserves_gateway_path(t *testing.T) {
	// Given
	client := NewAnthropicClientWithBaseURL(
		"test-key",
		"test-model",
		"https://gateway.example/v1/account/gateway/anthropic",
		0,
	)

	// When
	got := client.modelsEndpoint()

	// Then
	want := "https://gateway.example/v1/account/gateway/anthropic/v1/models"
	if got != want {
		t.Fatalf("modelsEndpoint() = %q, want %q", got, want)
	}
}

func TestNewForProvider_Anthropic_uses_configured_base_url(t *testing.T) {
	// Given
	cfg := &config.AIConfig{
		AnthropicAPIKey:  "test-key",
		AnthropicBaseURL: "https://api.meta.ai",
	}

	// When
	provider, err := NewForProvider(cfg, config.AIProviderAnthropic, "muse-spark-1.2-contributor")
	if err != nil {
		t.Fatalf("NewForProvider: %v", err)
	}

	// Then
	client, ok := provider.(*AnthropicClient)
	if !ok {
		t.Fatalf("provider type = %T, want *AnthropicClient", provider)
	}
	if client.baseURL != "https://api.meta.ai/v1/messages" {
		t.Fatalf("client base URL = %q, want %q", client.baseURL, "https://api.meta.ai/v1/messages")
	}
}
